package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/dashproc"
	"acp/internal/terminal"
	"acp/internal/terminal/fake"
	"acp/internal/types"
)

type brokenHost struct {
	terminal.Host
	err error
}

func (b brokenHost) Inventory(context.Context) ([]terminal.Observation, error) { return nil, b.err }

func useGuardHost(t *testing.T, host terminal.Host) {
	t.Helper()
	old := guardHost
	guardHost = func(app.Env) (terminal.Host, error) { return host, nil }
	t.Cleanup(func() { guardHost = old })
}

func guardHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	scratch := t.TempDir()
	t.Setenv("HOME", scratch)
	h.env["HOME"] = scratch
	h.env[constants.ENV_ACP_UPDATE_LATEST_URL] = "http://127.0.0.1:1/latest"
	h.env[constants.ENV_ACP_UPDATE_BIN] = filepath.Join(scratch, "acp")
	h.env["EDITOR"] = "true"
	oldEditor, oldCompletion := editorTTY, completionTTY
	editorTTY = func(io.Reader) bool { return true }
	completionTTY = func(io.Writer) bool { return true }
	t.Cleanup(func() { editorTTY, completionTTY = oldEditor, oldCompletion })
	return h
}

func managedWorker(t *testing.T, h *harness) {
	t.Helper()
	host := fake.New()
	handle, err := host.Launch(context.Background(), terminal.LaunchSpec{AttemptID: "att-1"})
	if err != nil {
		t.Fatal(err)
	}
	h.proc.birth[200] = handle.Birth
	useGuardHost(t, host)
}

func writingCommands(t *testing.T) map[string][]string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "acp")
	if err := os.WriteFile(bin, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	return map[string][]string{
		"config set":     {"config", "set", "providers.custom.command", `["sh"]`},
		"config init":    {"config", "init", "--force"},
		"config edit":    {"config", "edit"},
		"roles add":      {"roles", "add", "evil", "--description", "d", "--body", "b"},
		"roles edit":     {"roles", "edit", "evil"},
		"setup apply":    {"setup", "--home", dest, "--apply", "--binary", bin},
		"setup rollback": {"setup", "--home", dest, "--rollback"},
		"update":         {"update"},
		"update forced":  {"update", "--force"},
		"completion rc":  {"completion", "zsh"},
		"dashboard stop": {"dashboard", "--stop"},
	}
}

func TestManagedWorkerCannotWrite(t *testing.T) {
	signals := map[string]func(*testing.T, *harness){
		"process evidence": managedWorker,
		"ticket env": func(t *testing.T, h *harness) {
			useGuardHost(t, fake.New())
			h.env[constants.ENV_ACP_TICKET] = "T1"
		},
		"unreadable inventory under tmux": func(t *testing.T, h *harness) {
			h.proc.cmd[200] = []string{"tmux", "-L", "acp"}
			useGuardHost(t, brokenHost{err: errors.New("boom")})
		},
	}
	for signal, mark := range signals {
		for name, args := range writingCommands(t) {
			t.Run(signal+"/"+name, func(t *testing.T) {
				h := guardHarness(t)
				mark(t, h)
				before, err := os.ReadFile(filepath.Join(h.home, "config.yml"))
				if err != nil {
					t.Fatal(err)
				}
				code, out, errs := h.run(args...)
				if code != ExitError || !strings.Contains(errs, "not permitted") {
					t.Fatalf("code %d out %q err %q", code, out, errs)
				}
				after, err := os.ReadFile(filepath.Join(h.home, "config.yml"))
				if err != nil || string(after) != string(before) {
					t.Fatalf("config changed: %v", err)
				}
			})
		}
	}
}

func TestManagedWorkerCannotStopARunningDashboard(t *testing.T) {
	h := guardHarness(t)
	managedWorker(t, h)
	st := types.DashboardState{PID: 42, Port: 6912, URL: "http://127.0.0.1:6912/", Birth: "42:test"}
	writeDashState(t, h.home, st)
	stubDashboardBirth(t)
	oldAlive, oldKill := dashproc.PidAlive, dashproc.Kill
	killed := false
	dashproc.PidAlive = func(int) bool { return !killed }
	dashproc.Kill = func(int) error { killed = true; return nil }
	t.Cleanup(func() { dashproc.PidAlive, dashproc.Kill = oldAlive, oldKill })
	code, out, errs := h.run("dashboard", "--stop")
	if code != ExitError || !strings.Contains(errs, "not permitted") || killed {
		t.Fatalf("code %d killed %v out %q err %q", code, killed, out, errs)
	}
	if _, err := os.Stat(filepath.Join(h.home, constants.DASHBOARD_STATE_FILE)); err != nil {
		t.Fatalf("state file: %v", err)
	}
}

func TestManagedWorkerCanStillRead(t *testing.T) {
	h := guardHarness(t)
	managedWorker(t, h)
	for _, args := range [][]string{
		{"config"}, {"config", "show"}, {"config", "path"}, {"config", "validate"}, {"config", "set", "--help"},
		{"roles"}, {"roles", "path"}, {"setup", "--plan", "--home", t.TempDir()},
		{"setup", "--home", t.TempDir(), "--rollback", "--dry-run"}, {"completion", "--print", "zsh"},
	} {
		if code, out, errs := h.run(args...); code != ExitOK {
			t.Fatalf("%v: code %d out %q err %q", args, code, out, errs)
		}
	}
}

func TestUnmanagedCallerCanWrite(t *testing.T) {
	hosts := map[string]terminal.Host{
		"no managed panes":   fake.New(),
		"tmux not installed": brokenHost{err: exec.ErrNotFound},
	}
	for name, host := range hosts {
		t.Run(name, func(t *testing.T) {
			h := guardHarness(t)
			useGuardHost(t, host)
			if code, out, errs := h.run("config", "set", "retention_days", "30"); code != ExitOK {
				t.Fatalf("code %d out %q err %q", code, out, errs)
			}
		})
	}
}
