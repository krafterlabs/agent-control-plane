package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"acp/internal/config"
	"acp/internal/marketplace"
	"acp/internal/types"
)

func TestMain(m *testing.M) {
	marketplace.Exec = stubSetupExecRunner
	dir, err := os.MkdirTemp("", "acp-cli-home-")
	if err != nil {
		panic(err)
	}
	os.Setenv("HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestRunMovesOldDirsIntoDotACP(t *testing.T) {
	home := t.TempDir()
	old := filepath.Join(home, ".config", "acp")
	os.MkdirAll(old, 0o700)
	os.WriteFile(filepath.Join(old, "config.yml"), []byte(testRules), 0o600)
	env := map[string]string{"HOME": home, "ACP_BACKEND": "fake"}
	run := func(args ...string) (int, string, string) {
		var out, errb bytes.Buffer
		code := Run(args, IO{Out: &out, Err: &errb, In: strings.NewReader(""), Pid: 1, Proc: procMap{}, Getenv: func(k string) string { return env[k] }})
		return code, out.String(), errb.String()
	}
	run("status")
	run("hook", "claude", "stop")
	if _, err := os.Stat(filepath.Join(home, ".acp")); !os.IsNotExist(err) {
		t.Fatal("status or hook moved the data")
	}
	if code, _, errs := run("tick"); code != ExitOK || !strings.Contains(errs, "moved ACP data") {
		t.Fatalf("tick %d %q", code, errs)
	}
	want := filepath.Join(home, ".acp", "config.yml")
	if code, out, errs := run("config", "path"); code != ExitOK || strings.TrimSpace(out) != want {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(old, "config.yml")); err != nil {
		t.Fatal("old config removed")
	}
}

func TestRunKeepsOldLayoutWhenMoveIsRefused(t *testing.T) {
	home := t.TempDir()
	st := filepath.Join(home, ".local", "state", "acp")
	os.MkdirAll(st, 0o700)
	os.WriteFile(filepath.Join(st, "acp.db"), []byte("not a database"), 0o600)
	env := map[string]string{"HOME": home, "ACP_BACKEND": "fake"}
	var out, errb bytes.Buffer
	io := IO{Out: &out, Err: &errb, In: strings.NewReader(""), Pid: 1, Proc: procMap{}, Getenv: func(k string) string { return env[k] }}
	Run([]string{"tick"}, io)
	if !strings.Contains(errb.String(), "nothing changed") {
		t.Fatalf("refusal not reported: %q", errb.String())
	}
	out.Reset()
	if code := Run([]string{"config", "path"}, io); code != ExitOK || strings.TrimSpace(out.String()) != filepath.Join(home, ".config", "acp", "config.yml") {
		t.Fatalf("%d %q %q", code, out.String(), errb.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".acp")); !os.IsNotExist(err) {
		t.Fatal("refused move left ~/.acp")
	}
}

func TestScratchAndPlanSetupNeverMigrate(t *testing.T) {
	cases := []struct {
		cmd  string
		args []string
		want bool
	}{
		{"tick", nil, true},
		{"role", []string{"orchestrator"}, true},
		{"launch", []string{"implementer", "--text", "x"}, true},
		{"report", []string{"--evidence", "x"}, true},
		{"config", []string{"init"}, true},
		{"config", []string{"--force", "init"}, true},
		{"roles", []string{"add", "x"}, true},
		{"hook", []string{"claude", "stop"}, false},
		{"status", nil, false},
		{"state", []string{"--json"}, false},
		{"doctor", nil, false},
		{"graph", nil, false},
		{"version", nil, false},
		{"completion", []string{"bash"}, false},
		{"update", []string{"--check"}, false},
		{"launch", []string{"--preview", "implementer"}, false},
		{"config", nil, false},
		{"config", []string{"path"}, false},
		{"config", []string{"--effective", "show"}, false},
		{"config", []string{"validate"}, false},
		{"roles", nil, false},
		{"roles", []string{"list"}, false},
		{"roles", []string{"path"}, false},
		{"quota", []string{"status"}, false},
		{"quota", nil, false},
		{"setup", []string{"-g"}, true},
		{"setup", []string{"-g", "--rollback"}, true},
		{"setup", []string{"--home", "/s", "--apply"}, false},
		{"setup", []string{"--home=/s", "--apply"}, false},
		{"setup", []string{"-g", "--plan"}, false},
		{"setup", []string{"-g", "--rollback", "--dry-run"}, false},
	}
	for _, c := range cases {
		if got := migrates(c.cmd, c.args); got != c.want {
			t.Errorf("%s %v: %v", c.cmd, c.args, got)
		}
	}
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, ".config", "acp"), 0o700)
	bin := filepath.Join(t.TempDir(), "acp-fake")
	os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755)
	for _, run := range []struct {
		env  map[string]string
		args []string
	}{
		{map[string]string{"HOME": home, "ACP_INSTALL_HOME": t.TempDir()}, []string{"setup", "-g", "--apply", "--binary", bin}},
		{map[string]string{"HOME": home}, []string{"setup", "--home", t.TempDir(), "--apply", "--binary", bin}},
		{map[string]string{"HOME": home}, []string{"setup", "-g", "--plan", "--binary", bin}},
	} {
		var out, errb bytes.Buffer
		Run(run.args, IO{Out: &out, Err: &errb, In: strings.NewReader(""), Getenv: func(k string) string { return run.env[k] }})
		if m, _ := filepath.Glob(filepath.Join(home, ".acp*")); len(m) != 0 {
			t.Fatalf("%v migrated the home: %v %q", run.args, m, errb.String())
		}
	}
}

func TestRollbackFindsAnOldLayoutInstall(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	bin := filepath.Join(t.TempDir(), "acp-fake")
	os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755)
	env := map[string]string{"HOME": home}
	run := func(args ...string) (int, string) {
		var out, errb bytes.Buffer
		code := Run(args, IO{Out: &out, Err: &errb, In: strings.NewReader(""), Getenv: func(k string) string { return env[k] }})
		return code, out.String() + errb.String()
	}
	if code, out := run("setup", "-g", "--binary", bin); code != ExitOK {
		t.Fatalf("setup %d %s", code, out)
	}
	agent := filepath.Join(home, ".claude", "agents", "acp-orchestrator.md")
	if _, err := os.Stat(filepath.Join(home, ".acp", "install", "go", "manifest.json")); err != nil {
		t.Fatalf("manifest not under ~/.acp: %v", err)
	}
	os.MkdirAll(filepath.Join(home, ".local", "state"), 0o700)
	if err := os.Rename(filepath.Join(home, ".acp"), filepath.Join(home, ".local", "state", "acp")); err != nil {
		t.Fatal(err)
	}
	if code, out := run("setup", "-g", "--rollback", "--generation", "0"); code != ExitOK {
		t.Fatalf("rollback %d %s", code, out)
	}
	if _, err := os.Stat(agent); !os.IsNotExist(err) {
		t.Fatalf("old-layout install not rolled back: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".local", "state", "acp", "install", "go", "manifest.json")); err != nil {
		t.Fatalf("old layout changed: %v", err)
	}
}

func FuzzParseScores(f *testing.F) {
	f.Add("scope=2:two files")
	f.Add("impact=x")
	f.Add("=:")
	f.Fuzz(func(t *testing.T, in string) {
		sc, err := parseScores([]string{in})
		if err == nil && sc.Reasons == nil {
			t.Fatal("nil reasons")
		}
	})
}

func TestColorOnlyOnTerminals(t *testing.T) {
	var buf bytes.Buffer
	io := IO{Out: &buf, Getenv: func(string) string { return "" }}
	if th := io.theme(); !th.NoColor {
		t.Fatal("a buffer must never be colored")
	}
	if got := stateWord(io.theme(), "failed", 5); got != "FAIL " {
		t.Fatalf("plain state word %q", got)
	}

	on := types.Theme{Dark: true}
	if stateWord(on, "failed", 5) == stateWord(on, "running", 5) || !strings.Contains(stateWord(on, "failed", 5), "\x1b[") {
		t.Fatal("colored state words must differ by state")
	}
	null, _ := os.Open(os.DevNull)
	defer null.Close()
	if isTerminal(null) {
		t.Fatal("/dev/null is not a terminal")
	}
}

func TestSeverityAgreesWithTheRouterAtTheCeiling(t *testing.T) {
	p := config.Provider{QuotaCeilingPct: 80}
	for used := 78; used <= 82; used++ {
		if got := severity(used, p.QuotaCeilingPct) == "FAIL"; got != p.AtCeiling(used) {
			t.Errorf("used %d: dashboard red=%v, router skips=%v", used, got, p.AtCeiling(used))
		}
	}
}

func TestNoColorOnLimitedTerminals(t *testing.T) {
	for _, term := range []string{"dumb", "linux"} {
		var buf bytes.Buffer
		i := IO{Out: &buf, Getenv: func(k string) string {
			if k == "TERM" {
				return term
			}
			return ""
		}}
		if !i.theme().NoColor {
			t.Errorf("TERM=%s must disable color", term)
		}
	}
}

func TestVersionCommand(t *testing.T) {
	var out, errb bytes.Buffer
	for _, arg := range []string{"version", "--version"} {
		out.Reset()
		if code := Run([]string{arg}, IO{Out: &out, Err: &errb, Getenv: func(string) string { return "" }}); code != ExitOK || !strings.HasPrefix(out.String(), "acp ") {
			t.Fatalf("%s: code %d output %q", arg, code, out.String())
		}
	}
}

func stubSetupExecRunner(context.Context, []string) (int, string, string, error) {
	return 0, "", "", nil
}

func TestParseKeepsDashedTextAsAnArgument(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want []string
		json bool
	}{
		{"list item", []string{"parser", "- rerun the tests"}, []string{"parser", "- rerun the tests"}, false},
		{"flag after it", []string{"parser", "--no-verify is wrong", "--json"}, []string{"parser", "--no-verify is wrong"}, true},
		{"text first", []string{"- a b"}, []string{"- a b"}, false},
		{"equals in prose", []string{"parser", "-x y=1"}, []string{"parser", "-x y=1"}, false},
	}
	for _, c := range cases {
		fs := newFlags("send", IO{Err: io.Discard})
		asJSON := fs.Bool("json", false, "")
		if err := parse(fs, IO{Out: io.Discard}, c.args); err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if !reflect.DeepEqual(fs.Args(), c.want) || *asJSON != c.json {
			t.Errorf("%s: args %q json %v", c.name, fs.Args(), *asJSON)
		}
	}
}

func TestASymlinkedDirectorySharesItsWriteScope(t *testing.T) {
	h := newHarness(t)
	if code, _, errs := h.run("role", "orchestrator"); code != ExitOK {
		t.Fatalf("orchestrator: %d %q", code, errs)
	}
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := h.run("launch", "implementer", "--cwd", real, "--paths", "a", "--text", "x"); code != ExitOK {
		t.Fatalf("first: %d %s %s", code, out, errs)
	}
	code, out, errs := h.run("launch", "implementer", "--cwd", link, "--paths", "a", "--text", "y")
	if code != ExitQueued || !strings.Contains(out, "write scope overlaps") {
		t.Fatalf("second writer must wait: %d %s %s", code, out, errs)
	}
}

func TestBriefAndTextAreExclusive(t *testing.T) {
	h := newHarness(t)
	code, _, errs := h.run("launch", "--preview", "implementer", "--brief", "b.md", "--text", "x")
	if code != ExitUsage || !strings.Contains(errs, "exclusive") {
		t.Fatalf("%d %q", code, errs)
	}
}
