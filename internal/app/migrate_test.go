package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"acp/internal/store"
	"acp/internal/task"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "acp-app-home-")
	if err != nil {
		panic(err)
	}
	os.Setenv("HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func envOf(m map[string]string) Env { return func(k string) string { return m[k] } }

func legacyHome(t *testing.T) (home, cfg, st string) {
	t.Helper()
	home = t.TempDir()
	cfg = filepath.Join(home, ".config", "acp")
	st = filepath.Join(home, ".local", "state", "acp")
	for _, d := range []string{filepath.Join(cfg, "roles"), filepath.Join(st, "briefs"), filepath.Join(st, "install", "go", "gen-1")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		filepath.Join(cfg, "config.yml"):                            "version: 1\n",
		filepath.Join(cfg, "roles", "mine.md"):                      "role",
		filepath.Join(st, "briefs", "T1.md"):                        "brief",
		filepath.Join(st, "install", "go", "manifest.json"):         `{"version":1,"files":{".claude/agents/acp-x.md":{}}}`,
		filepath.Join(st, "install", "go", "gen-1", "changes.json"): "{}",
		filepath.Join(st, "update-check.json"):                      "{}",
	}
	for p, b := range files {
		if err := os.WriteFile(p, []byte(b), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return
}

func openLedger(t *testing.T, path string, states ...task.State) *store.Store {
	t.Helper()
	ctx := context.Background()
	s, err := store.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	err = s.Tx(ctx, func(tx *store.Tx) error {
		for i, st := range states {
			tk, _, err := tx.Submit(task.Ticket{ID: "T" + string(rune('a'+i)), Receipt: "r" + string(rune('a'+i)), Brief: task.Brief{Role: "implementer"}})
			if err != nil {
				return err
			}
			if st == task.Reserved || st == task.Running || st == task.Reported {
				if err := tx.Reserve(tk.ID, "att", "claude", "p", time.Now()); err != nil {
					return err
				}
			}
			if st == task.Running || st == task.Reported {
				if err := tx.Move(tk.ID, task.Reserved, task.Running, ""); err != nil {
					return err
				}
			}
			if st == task.Reported {
				if err := tx.Move(tk.ID, task.Running, task.Reported, ""); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func treeHash(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		info, _ := d.Info()
		if d.IsDir() {
			out[rel] = "dir " + info.Mode().String()
			return nil
		}
		b, _ := os.ReadFile(p)
		s := sha256.Sum256(b)
		out[rel] = info.Mode().String() + " " + hex.EncodeToString(s[:])
		return nil
	})
	return out
}

func leftovers(t *testing.T, home string) []string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(home, ".acp*"))
	return m
}

func TestMigrateNothingToDo(t *testing.T) {
	home := t.TempDir()
	note, err := Migrate(context.Background(), envOf(map[string]string{"HOME": home}))
	if err != nil || note != "" || len(leftovers(t, home)) != 0 {
		t.Fatalf("no old dirs: %q %v %v", note, err, leftovers(t, home))
	}
}

func TestMigrateNeverRunsUnderACPHomeOrWithoutHome(t *testing.T) {
	home, _, _ := legacyHome(t)
	for _, env := range []map[string]string{{"HOME": home, "ACP_HOME": filepath.Join(home, "x")}, {"HOME": home, "ACP_INSTALL_HOME": filepath.Join(home, "s")}, {}, {"HOME": "rel"}} {
		if note, err := Migrate(context.Background(), envOf(env)); note != "" || err != nil {
			t.Fatalf("%v: %q %v", env, note, err)
		}
	}
	if len(leftovers(t, home)) != 0 {
		t.Fatalf("migrated despite ACP_HOME: %v", leftovers(t, home))
	}
}

func TestMigrateCopiesConfigAndStateAndKeepsOldDirs(t *testing.T) {
	home, cfg, st := legacyHome(t)
	led := openLedger(t, filepath.Join(st, "acp.db"), task.Queued, task.Closed)
	defer led.Close()
	if _, err := os.Stat(filepath.Join(st, "acp.db-wal")); err != nil {
		t.Fatalf("test needs an unchekpointed WAL: %v", err)
	}
	beforeCfg, beforeSt := treeHash(t, cfg), treeHash(t, st)
	note, err := Migrate(context.Background(), envOf(map[string]string{"HOME": home}))
	root := filepath.Join(home, ".acp")
	if err != nil || !strings.Contains(note, root) {
		t.Fatalf("migrate: %q %v", note, err)
	}
	for rel, want := range map[string]string{"config.yml": "version: 1\n", "roles/mine.md": "role", "briefs/T1.md": "brief", "install/go/gen-1/changes.json": "{}", "update-check.json": "{}"} {
		if b, err := os.ReadFile(filepath.Join(root, rel)); err != nil || string(b) != want {
			t.Errorf("%s: %q %v", rel, b, err)
		}
	}
	for rel, mode := range map[string]fs.FileMode{".": 0o700, "briefs": 0o700, "install": 0o700, "acp.db": 0o600, "briefs/T1.md": 0o600} {
		if fi, err := os.Stat(filepath.Join(root, rel)); err != nil || fi.Mode().Perm() != mode {
			t.Errorf("%s mode %v %v, want %v", rel, fi.Mode().Perm(), err, mode)
		}
	}
	s, err := store.Open(context.Background(), filepath.Join(root, "acp.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var n int
	s.View(context.Background(), func(tx *store.Tx) error { l, e := tx.List(); n = len(l); return e })
	if n != 2 {
		t.Fatalf("tickets in migrated ledger %d, want 2 (WAL rows lost?)", n)
	}
	led.Close()
	afterCfg, afterSt := treeHash(t, cfg), treeHash(t, st)
	delete(beforeSt, "acp.db-shm")
	delete(afterSt, "acp.db-shm")
	delete(beforeSt, "acp.db-wal")
	delete(afterSt, "acp.db-wal")
	delete(beforeSt, "acp.db")
	delete(afterSt, "acp.db")
	if !equalMaps(beforeCfg, afterCfg) || !equalMaps(beforeSt, afterSt) {
		t.Fatal("old directories changed")
	}
	if l := leftovers(t, home); len(l) != 1 {
		t.Fatalf("temp dir left behind: %v", l)
	}
	if note, err := Migrate(context.Background(), envOf(map[string]string{"HOME": home})); note != "" || err != nil {
		t.Fatalf("second run %q %v", note, err)
	}
}

func TestMigrateOnlyConfigOrOnlyState(t *testing.T) {
	for _, keep := range []string{"config", "state"} {
		home, cfg, st := legacyHome(t)
		if keep == "config" {
			os.RemoveAll(filepath.Join(home, ".local"))
		} else {
			os.RemoveAll(filepath.Join(home, ".config"))
		}
		if _, err := Migrate(context.Background(), envOf(map[string]string{"HOME": home})); err != nil {
			t.Fatalf("%s only: %v", keep, err)
		}
		want := filepath.Join(home, ".acp", "config.yml")
		if keep == "state" {
			want = filepath.Join(home, ".acp", "briefs", "T1.md")
		}
		if _, err := os.Stat(want); err != nil {
			t.Fatalf("%s only: %v (cfg %s st %s)", keep, err, cfg, st)
		}
	}
}

func TestMigrateFollowsSymlinkedOldDirs(t *testing.T) {
	home, cfg, st := legacyHome(t)
	real := t.TempDir()
	for _, d := range []string{cfg, st} {
		moved := filepath.Join(real, filepath.Base(filepath.Dir(d)))
		if err := os.Rename(d, moved); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(moved, d); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Migrate(context.Background(), envOf(map[string]string{"HOME": home})); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"config.yml", "roles/mine.md", "briefs/T1.md", "install/go/manifest.json"} {
		if _, err := os.Stat(filepath.Join(home, ".acp", rel)); err != nil {
			t.Errorf("%s missing after moving symlinked old dirs: %v", rel, err)
		}
	}
	if fi, err := os.Lstat(cfg); err != nil || fi.Mode()&fs.ModeSymlink == 0 {
		t.Fatal("old symlink changed")
	}
}

func TestMigrateFindsOldDirsUnderAbsoluteXDG(t *testing.T) {
	home := t.TempDir()
	xc := filepath.Join(home, "xc", "acp")
	os.MkdirAll(xc, 0o700)
	os.WriteFile(filepath.Join(xc, "config.yml"), []byte("x"), 0o600)
	if _, err := Migrate(context.Background(), envOf(map[string]string{"HOME": home, "XDG_CONFIG_HOME": filepath.Join(home, "xc")})); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(home, ".acp", "config.yml")); string(b) != "x" {
		t.Fatalf("config under XDG_CONFIG_HOME not moved: %q", b)
	}
}

func TestMigrateRefusesWhileTicketsAreLive(t *testing.T) {
	for _, live := range []task.State{task.Running, task.Reserved, task.Reported} {
		home, cfg, st := legacyHome(t)
		led := openLedger(t, filepath.Join(st, "acp.db"), task.Queued, live)
		led.Close()
		before := treeHash(t, filepath.Join(home, ".local"))
		beforeCfg := treeHash(t, cfg)
		_, err := Migrate(context.Background(), envOf(map[string]string{"HOME": home}))
		if err == nil || !strings.Contains(err.Error(), "Tb") || !strings.Contains(err.Error(), string(live)) {
			t.Fatalf("%s: want refusal naming Tb, got %v", live, err)
		}
		if l := leftovers(t, home); len(l) != 0 {
			t.Fatalf("%s: left %v", live, l)
		}
		after := treeHash(t, filepath.Join(home, ".local"))
		delete(before, filepath.Join("state", "acp", "acp.db-shm"))
		delete(after, filepath.Join("state", "acp", "acp.db-shm"))
		if !equalMaps(before, after) || !equalMaps(beforeCfg, treeHash(t, cfg)) {
			t.Fatalf("%s: old dirs changed", live)
		}
		if p, _ := ResolvePaths(envOf(map[string]string{"HOME": home})); p.State != st {
			t.Fatalf("%s: refused migration must keep the old layout, got %+v", live, p)
		}
	}
}

func TestMigrateFailureLeavesNothing(t *testing.T) {
	home, _, st := legacyHome(t)
	if err := syscall.Mkfifo(filepath.Join(st, "pipe"), 0o600); err != nil {
		t.Skip(err)
	}
	_, err := Migrate(context.Background(), envOf(map[string]string{"HOME": home}))
	if err == nil || !strings.Contains(err.Error(), "pipe") {
		t.Fatalf("want error naming the bad file, got %v", err)
	}
	if l := leftovers(t, home); len(l) != 0 {
		t.Fatalf("failure left %v", l)
	}
}

func TestMigrateRefusesNameClash(t *testing.T) {
	home, cfg, st := legacyHome(t)
	os.WriteFile(filepath.Join(st, "config.yml"), []byte("other"), 0o600)
	_, err := Migrate(context.Background(), envOf(map[string]string{"HOME": home}))
	if err == nil || !strings.Contains(err.Error(), "config.yml") || len(leftovers(t, home)) != 0 {
		t.Fatalf("clash between %s and %s: %v %v", cfg, st, err, leftovers(t, home))
	}
}

func TestMigrateAbortsWhenTheOldLedgerChangesBeforeTheRename(t *testing.T) {
	home, _, st := legacyHome(t)
	led := openLedger(t, filepath.Join(st, "acp.db"), task.Queued)
	defer led.Close()
	env := envOf(map[string]string{"HOME": home})
	m, err := prepareMove(context.Background(), env)
	if err != nil || m == nil {
		t.Fatalf("prepare %v %v", m, err)
	}
	time.Sleep(10 * time.Millisecond)
	if err := led.Tx(context.Background(), func(tx *store.Tx) error {
		_, _, err := tx.Submit(task.Ticket{ID: "Tz", Receipt: "rz", Brief: task.Brief{Role: "implementer"}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.commit(); err == nil || !strings.Contains(err.Error(), "changed during the copy") {
		t.Fatalf("commit after an old-ledger write: %v", err)
	}
	if l := leftovers(t, home); len(l) != 0 {
		t.Fatalf("aborted move left %v", l)
	}
	if p, _ := ResolvePaths(env); p.State != st {
		t.Fatalf("aborted move must keep the old layout: %+v", p)
	}
}

func TestMigrateRejectsACorruptLedger(t *testing.T) {
	home, _, st := legacyHome(t)
	os.WriteFile(filepath.Join(st, "acp.db"), []byte("not a database at all, just text that is long enough"), 0o600)
	if _, err := Migrate(context.Background(), envOf(map[string]string{"HOME": home})); err == nil || len(leftovers(t, home)) != 0 {
		t.Fatalf("corrupt ledger: %v %v", err, leftovers(t, home))
	}
}

func TestMigrateRacingProcessesAgree(t *testing.T) {
	home, _, st := legacyHome(t)
	led := openLedger(t, filepath.Join(st, "acp.db"), task.Queued)
	led.Close()
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = Migrate(context.Background(), envOf(map[string]string{"HOME": home}))
		}(i)
	}
	wg.Wait()
	for _, e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	if l := leftovers(t, home); len(l) != 1 {
		t.Fatalf("racing left %v", l)
	}
	s, err := store.Open(context.Background(), filepath.Join(home, ".acp", "acp.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.View(context.Background(), func(tx *store.Tx) error { _, e := tx.Get("Ta"); return e }); err != nil {
		t.Fatal(err)
	}
}

func equalMaps(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
