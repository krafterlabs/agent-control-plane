package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"acp/internal/types"
)

func TestDefaultIOWiresTheProcess(t *testing.T) {
	io := DefaultIO()
	if io.Out != os.Stdout || io.Err != os.Stderr || io.In != os.Stdin {
		t.Fatal("streams are not the process streams")
	}
	if io.Getenv == nil || io.Proc == nil || io.Pid != os.Getpid() {
		t.Fatalf("pid %d getenv %v proc %v", io.Pid, io.Getenv != nil, io.Proc != nil)
	}
	t.Setenv("ACP_DEFAULT_IO_PROBE", "yes")
	if io.Getenv("ACP_DEFAULT_IO_PROBE") != "yes" {
		t.Fatal("Getenv is not os.Getenv")
	}
}

func TestTUIRefusesWithoutATerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	old := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = old }()
	h := newHarness(t)
	code, _, errs := h.run("tui")
	if code != ExitError || !strings.Contains(errs, "interactive terminal") {
		t.Fatalf("%d %q", code, errs)
	}
	if code, _, _ := h.run("tui", "--nope"); code != ExitUsage {
		t.Fatalf("bad flag %d", code)
	}
}

func TestSetupApplyIsIdempotentAndRollsBack(t *testing.T) {
	h := newHarness(t)
	scratch := t.TempDir()
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, errs := h.run("setup", "--apply", "--home", scratch, "--binary", bin)
	if code != ExitOK || out == "" {
		t.Fatalf("apply %d %q %q", code, out, errs)
	}
	installed := filepath.Join(scratch, ".local", "bin", "acp")
	if _, err := os.Stat(installed); err != nil {
		t.Fatalf("binary not installed: %v", err)
	}
	code, out, errs = h.run("setup", "--apply", "--home", scratch, "--binary", bin)
	if code != ExitOK || out != "" {
		t.Fatalf("second apply %d %q %q", code, out, errs)
	}
	code, out, errs = h.run("setup", "--rollback", "--home", scratch, "--generation", "0")
	if code != ExitOK || out == "" {
		t.Fatalf("rollback %d %q %q", code, out, errs)
	}
	if _, err := os.Stat(installed); !os.IsNotExist(err) {
		t.Fatalf("binary survived rollback: %v", err)
	}
}

func TestSetupRefusesLiveHomeWithoutGlobalFlag(t *testing.T) {
	h := newHarness(t)
	h.env["ACP_INSTALL_HOME"] = t.TempDir()
	code, _, errs := h.run("setup", "--apply")
	if code != ExitError || !strings.Contains(errs, "acp setup -g") || !strings.Contains(errs, "--home DIR") {
		t.Fatalf("%d %q", code, errs)
	}
}

func TestSetupGlobalWritesOnlyTheResolvedHome(t *testing.T) {
	h := newHarness(t)
	scratch := t.TempDir()
	h.env["ACP_INSTALL_HOME"] = scratch
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := h.run("setup", "--plan", "-g", "--binary", bin); code != ExitOK || out == "" {
		t.Fatalf("plan %d %q %q", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(scratch, ".claude")); !os.IsNotExist(err) {
		t.Fatal("plan wrote files")
	}
	if code, _, errs := h.run("setup", "--global", "--binary", bin); code != ExitOK {
		t.Fatalf("apply %d %q", code, errs)
	}
	for _, rel := range []string{".claude/agents", ".codex/agents", ".cursor/agents", ".local/bin/acp"} {
		if _, err := os.Stat(filepath.Join(scratch, rel)); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
	}
	if code, _, errs := h.run("setup", "--rollback", "-g", "--generation", "0"); code != ExitOK {
		t.Fatalf("rollback %d %q", code, errs)
	}
}

func TestSetupGlobalAndHomeTogetherIsUsageError(t *testing.T) {
	h := newHarness(t)
	code, _, errs := h.run("setup", "--plan", "-g", "--home", t.TempDir())
	if code != ExitUsage || !strings.Contains(errs, "-g") {
		t.Fatalf("%d %q", code, errs)
	}
}

func TestSetupGlobalRestartsADashboardThatIsNotCurrent(t *testing.T) {
	h := newHarness(t)
	scratch := t.TempDir()
	h.env["ACP_INSTALL_HOME"] = scratch
	writeDashState(t, h.home, types.DashboardState{PID: 42, Port: 6930, URL: "http://127.0.0.1:6930/old", Build: "old", Birth: "42:test"})
	k := &dashKillSpy{alive: map[int]bool{42: true}}
	var bins []string
	var argvs [][]string
	start := func(bin string, argv []string) error {
		bins = append(bins, bin)
		argvs = append(argvs, argv)
		writeDashState(t, h.home, types.DashboardState{PID: 43, Port: 6930, URL: "http://127.0.0.1:6930/new", Build: dashCurrentBuild()})
		k.alive[43] = true
		return nil
	}
	stubDashboard(t, start, k.isAlive, func(p int) bool { return p == 6930 }, k.kill, func(time.Duration) {})
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := h.run("setup", "-g", "--binary", bin); code != ExitOK {
		t.Fatalf("apply %d %q", code, errs)
	}
	want := filepath.Join(scratch, ".local", "bin", "acp")
	if len(k.killed) != 1 || k.killed[0] != 42 || len(bins) != 1 || bins[0] != want {
		t.Fatalf("killed %v started %v, want 42 stopped and %s started", k.killed, bins, want)
	}
	if got := strings.Join(argvs[0], " "); got != "dashboard --port 6930" {
		t.Fatalf("argv %q", got)
	}
	if code, _, errs := h.run("setup", "-g", "--binary", bin); code != ExitOK {
		t.Fatalf("second apply %d %q", code, errs)
	}
	if len(k.killed) != 1 || len(bins) != 1 {
		t.Fatalf("a current dashboard was restarted: killed %v started %v", k.killed, bins)
	}
	writeDashState(t, h.home, types.DashboardState{PID: 44, Port: 6930, URL: "http://127.0.0.1:6930/older", Build: "older", Birth: "44:test"})
	k.alive[44] = true
	if code, _, errs := h.run("setup", "-g", "--binary", bin); code != ExitOK {
		t.Fatalf("third apply %d %q", code, errs)
	}
	if len(k.killed) != 2 || k.killed[1] != 44 || len(bins) != 2 {
		t.Fatalf("a dashboard from another build kept running after setup with an unchanged binary: killed %v started %v", k.killed, bins)
	}
}
