package app

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"acp/internal/task"
	"acp/internal/terminal/fake"
	"acp/internal/terminal/tmux"
)

func TestProvideHost(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		kind    string
		wantErr bool
	}{
		{"default is tmux", nil, "tmux", false},
		{"explicit tmux with socket", map[string]string{"ACP_BACKEND": "tmux", "ACP_TMUX_SOCKET": "acp-unit"}, "tmux", false},
		{"fake", map[string]string{"ACP_BACKEND": "fake"}, "fake", false},
		{"unknown", map[string]string{"ACP_BACKEND": "screen"}, "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h, err := ProvideHost(envOf(c.env))
			if c.wantErr {
				if err == nil || !strings.Contains(err.Error(), `"screen"`) {
					t.Fatalf("error does not name the backend: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			_, isTmux := h.(*tmux.Host)
			_, isFake := h.(*fake.Host)
			if isTmux != (c.kind == "tmux") || isFake != (c.kind == "fake") {
				t.Fatalf("got %T, want %s", h, c.kind)
			}
		})
	}
}

func TestProvideStore(t *testing.T) {
	ctx := context.Background()
	p := rootPaths(filepath.Join(t.TempDir(), "root"))

	st, cleanup, err := ProvideStore(ctx, p, Options{NoCreate: true})
	if err != nil || st != nil || cleanup == nil {
		t.Fatalf("NoCreate without a ledger: store %v, cleanup nil %v, err %v", st, cleanup == nil, err)
	}
	cleanup()
	if exists(p.State) {
		t.Fatal("NoCreate created the state directory")
	}

	st, cleanup, err = ProvideStore(ctx, p, Options{})
	if err != nil || st == nil {
		t.Fatalf("create: %v %v", st, err)
	}
	cleanup()
	if !exists(p.DBPath()) {
		t.Fatal("ledger was not created")
	}

	st, cleanup, err = ProvideStore(ctx, p, Options{NoCreate: true})
	if err != nil || st == nil {
		t.Fatalf("NoCreate with a ledger: %v %v", st, err)
	}
	cleanup()
}

func TestProvideStoreFailures(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	garbage := rootPaths(t.TempDir())
	if err := os.WriteFile(garbage.DBPath(), []byte(strings.Repeat("not sqlite ", 500)), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name  string
		paths Paths
		opt   Options
	}{
		{"state is below a file", rootPaths(filepath.Join(file, "root")), Options{}},
		{"stat fails under NoCreate", rootPaths(filepath.Join(file, "root")), Options{NoCreate: true}},
		{"ledger is not a database", garbage, Options{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st, cleanup, err := ProvideStore(context.Background(), c.paths, c.opt)
			if err == nil {
				cleanup()
				t.Fatalf("no error, store %v", st)
			}
		})
	}
}

func TestProvideRulesNamesTheBadFile(t *testing.T) {
	p := rootPaths(t.TempDir())
	if err := os.WriteFile(p.Config, []byte("no_such_key: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ProvideRules(p); err == nil || !strings.Contains(err.Error(), p.Config) {
		t.Fatalf("error does not name %s: %v", p.Config, err)
	}
}

func TestProvideSchedulerWiresItsParts(t *testing.T) {
	p := rootPaths(t.TempDir())
	rules, err := ProvideRules(p)
	if err != nil {
		t.Fatal(err)
	}
	st, cleanup, err := ProvideStore(context.Background(), p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	host := fake.New()
	s := ProvideScheduler(st, host, rules, p)
	if s.Store != st || s.Host != host || s.Rules != rules || s.BriefDir != filepath.Join(p.State, "briefs") {
		t.Fatalf("scheduler not wired to its inputs: %+v", s)
	}
	if s.Argv == nil || s.Launchable == nil {
		t.Fatal("scheduler is missing a provider function")
	}
	mgr := ProvideSessions(st, host)
	if mgr.Store != st || mgr.Host != host {
		t.Fatalf("sessions not wired to their inputs: %+v", mgr)
	}
}

func TestOpenBuildsTheAppAndCloseReleasesIt(t *testing.T) {
	home := t.TempDir()
	env := envOf(map[string]string{"HOME": home, "ACP_HOME": filepath.Join(home, "acp"), "ACP_BACKEND": "fake"})
	a, err := Open(context.Background(), env, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if a.Store == nil || a.Rules == nil || a.Sched == nil || a.Sess == nil || a.Host == nil || a.Paths.State != filepath.Join(home, "acp") {
		t.Fatalf("incomplete app: %+v", a)
	}
	st := a.Store
	a.Close()
	if err := st.View(context.Background(), nil); err == nil {
		t.Fatal("store is still usable after Close")
	}
}

func TestOpenReportsAProviderError(t *testing.T) {
	home := t.TempDir()
	env := envOf(map[string]string{"HOME": home, "ACP_HOME": filepath.Join(home, "acp"), "ACP_BACKEND": "screen"})
	if a, err := Open(context.Background(), env, Options{}); err == nil {
		a.Close()
		t.Fatal("an unsupported backend opened")
	}
}

func TestCloseWithoutCleanup(t *testing.T) {
	a := NewApp(Paths{}, nil, nil, nil, nil, nil)
	a.Close()
}

func TestKeepAwakeWrapsOnlyARealWorkerCommand(t *testing.T) {
	agent := func(task.Ticket) []string { return []string{"claude", "--", "pointer"} }
	none := func(task.Ticket) []string { return nil }
	if got := keepAwake("no", agent)(task.Ticket{}); !slices.Equal(got, []string{"claude", "--", "pointer"}) {
		t.Fatalf("keep_awake no changed the command: %q", got)
	}
	got := keepAwake("yes", agent)(task.Ticket{})
	if len(got) < 3 || !slices.Equal(got[len(got)-3:], []string{"claude", "--", "pointer"}) {
		t.Fatalf("keep_awake yes must end with the worker command: %q", got)
	}
	if got := keepAwake("yes", none)(task.Ticket{}); got != nil {
		t.Fatalf("a missing command must stay missing so the ticket fails with its reason: %q", got)
	}
}

func TestEveryKnownRoleCanBeRouted(t *testing.T) {
	dir := t.TempDir()
	p, err := ResolvePaths(func(k string) string {
		return map[string]string{"HOME": dir, "ACP_HOME": filepath.Join(dir, ".acp")}[k]
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(p.RolesDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	custom := "---\nname: dba\ndescription: Database work.\naccess: read\n---\nCheck the schema.\n"
	if err := os.WriteFile(filepath.Join(p.RolesDir(), "dba.md"), []byte(custom), 0o600); err != nil {
		t.Fatal(err)
	}
	rules, err := ProvideRules(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"implementer", "researcher", "code-reviewer", "arc-reviewer", "ui-designer", "general", "dba"} {
		if bands, _ := rules.RouteFor(role); len(bands["normal"]) == 0 {
			t.Errorf("%s has no route", role)
		}
	}
	dba, _ := rules.RouteFor("dba")
	if got := rules.Profiles[dba["normal"][0]].Access; got != "read_only" {
		t.Errorf("a read role got %s access", got)
	}
}
