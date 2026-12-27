package tmux

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"acp/internal/proc"
	"acp/internal/terminal"
	"acp/internal/terminal/terminaltest"
)

func newHost(t *testing.T) *Host {
	t.Helper()
	bin, err := exec.LookPath("tmux")
	if err != nil {
		t.Skip("tmux not installed")
	}

	t.Setenv("PATH", "/usr/bin:/bin")
	if _, err := exec.LookPath("herdr"); err == nil {
		t.Fatal("herdr unexpectedly on PATH")
	}
	t.Setenv("TMUX", "/nonexistent/outer,1,0")
	h := New(fmt.Sprintf("acp-test-%d-%d", os.Getpid(), time.Now().UnixNano()))
	h.Bin = bin
	t.Cleanup(func() {
		stop := New(h.Socket)
		stop.Bin = bin
		stop.run(context.Background(), "kill-server")
	})
	return h
}

func TestLaunchInventoryReadSendKill(t *testing.T) {
	h := newHost(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if obs, err := h.Inventory(ctx); err != nil || len(obs) != 0 {
		t.Fatalf("empty inventory: %v %v", obs, err)
	}
	hd, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "att1", CWD: t.TempDir(), Argv: []string{"cat"}})
	if err != nil {
		t.Fatal(err)
	}
	obs, err := h.Inventory(ctx)
	if err != nil || len(obs) != 1 || !obs[0].Alive || obs[0].AttemptID != "att1" || obs[0].Birth != hd.Birth {
		t.Fatalf("inventory %+v %v (handle %+v)", obs, err, hd)
	}
	if err := h.Send(ctx, hd, "hello-acp"); err != nil {
		t.Fatal(err)
	}
	var out string
	for i := 0; i < 20; i++ {
		out, _ = h.Read(ctx, hd, 20)
		if strings.Contains(out, "hello-acp") {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !strings.Contains(out, "hello-acp") {
		t.Fatalf("output %q", out)
	}
	if err := h.Kill(ctx, hd); err != nil {
		t.Fatal(err)
	}
	if err := h.Send(ctx, hd, "x"); !errors.Is(err, terminal.ErrGone) {
		t.Fatalf("after kill: %v", err)
	}
}

func TestIdentityMismatchRefused(t *testing.T) {
	h := newHost(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	hd, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "att1", Argv: []string{"cat"}})
	if err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]terminal.Handle{
		"birth":   {Locator: hd.Locator, Birth: "1:999", AttemptID: hd.AttemptID},
		"attempt": {Locator: hd.Locator, Birth: hd.Birth, AttemptID: "other"},
	} {
		if err := h.Send(ctx, bad, "x"); !errors.Is(err, terminal.ErrIdentity) {
			t.Errorf("%s: %v", name, err)
		}
		if err := h.Kill(ctx, bad); !errors.Is(err, terminal.ErrIdentity) {
			t.Errorf("%s kill: %v", name, err)
		}
	}
	if obs, _ := h.Inventory(ctx); len(obs) != 1 || !obs[0].Alive {
		t.Error("pane was killed by a mismatched handle")
	}
}

func TestSelfExitIsGone(t *testing.T) {
	h := newHost(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	hd, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "att1", Argv: []string{"sh", "-c", "exit 0"}})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	if err := h.verify(ctx, hd); !errors.Is(err, terminal.ErrGone) {
		t.Fatalf("got %v", err)
	}
}

func TestOnlyACPSessionsListed(t *testing.T) {
	h := newHost(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := h.run(ctx, "new-session", "-d", "-s", "foreign", "cat"); err != nil {
		t.Fatal(err)
	}
	if obs, _ := h.Inventory(ctx); len(obs) != 0 {
		t.Fatalf("foreign session listed: %+v", obs)
	}
}

func TestSendTextStartingWithDashIsLiteral(t *testing.T) {
	h := newHost(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	hd, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "att-dash", CWD: t.TempDir(), Argv: []string{"cat"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Send(ctx, hd, "-xyzzy-acp"); err != nil {
		t.Fatal(err)
	}
	var out string
	for i := 0; i < 20; i++ {
		out, _ = h.Read(ctx, hd, 20)
		if strings.Contains(out, "-xyzzy-acp") {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("output %q", out)
}

func TestSplitPaneIsOneObservation(t *testing.T) {
	h := newHost(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	hd, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "att-split", CWD: t.TempDir(), Argv: []string{"cat"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.run(ctx, "split-window", "-d", "-t", hd.Locator, "cat"); err != nil {
		t.Fatal(err)
	}
	obs, err := h.Inventory(ctx)
	if err != nil || len(obs) != 1 || obs[0].Handle != hd {
		t.Fatalf("inventory %+v %v (handle %+v)", obs, err, hd)
	}
}

func TestKillOutlivesPaneThatIgnoresHangup(t *testing.T) {
	h := newHost(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out := t.TempDir() + "/out"
	script := `trap "" HUP; while :; do echo x >>"$1"; sleep 0.05; done`
	hd, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "att-hup", CWD: t.TempDir(), Argv: []string{"sh", "-c", script, "sh", out}})
	if err != nil {
		t.Fatal(err)
	}
	pid, _ := strconv.Atoi(strings.Split(hd.Birth, ":")[0])
	if pid <= 1 {
		t.Fatalf("pane pid from %q", hd.Birth)
	}
	t.Cleanup(func() { syscall.Kill(-pid, syscall.SIGKILL) })
	for i := 0; i < 100; i++ {
		if _, err := os.Stat(out); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := h.Kill(ctx, hd); err != nil {
		t.Fatal(err)
	}
	if proc.GroupRunning(pid) {
		t.Fatal("pane process group survived Kill")
	}
}

func TestReapNeverSignalsSystemOrOwnGroups(t *testing.T) {
	if err := reap([]int{-1, 0, 1, syscall.Getpgrp()}); err != nil {
		t.Fatal(err)
	}
}

func TestLaunchRefusesUnusableCWD(t *testing.T) {
	h := newHost(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	file := t.TempDir() + "/file"
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cwd := range []string{file, t.TempDir() + "/missing"} {
		if _, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "att-cwd", CWD: cwd, Argv: []string{"cat"}}); err == nil {
			t.Errorf("%s: launched", cwd)
		}
	}
	if obs, _ := h.Inventory(ctx); len(obs) != 0 {
		t.Errorf("panes left behind: %+v", obs)
	}
}

func TestWorkerGetsTheCallersHomeAndSocket(t *testing.T) {
	for name, want := range map[string][2]string{"set": {"/tmp/acp-home-b", "sock-b"}, "unset": {"", ""}} {
		t.Run(name, func(t *testing.T) {
			h := newHost(t)
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			t.Setenv("ACP_HOME", "/tmp/acp-home-a")
			t.Setenv("ACP_TMUX_SOCKET", "sock-a")
			if _, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "first", Argv: []string{"cat"}}); err != nil {
				t.Fatal(err)
			}
			t.Setenv("ACP_HOME", want[0])
			t.Setenv("ACP_TMUX_SOCKET", want[1])
			out := t.TempDir() + "/env"
			script := `printf '%s|%s\n' "$ACP_HOME" "$ACP_TMUX_SOCKET" >"$1"`
			if _, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "second", Argv: []string{"sh", "-c", script, "sh", out}}); err != nil {
				t.Fatal(err)
			}
			var got []byte
			for i := 0; i < 100 && !strings.HasSuffix(string(got), "\n"); i++ {
				time.Sleep(20 * time.Millisecond)
				got, _ = os.ReadFile(out)
			}
			if string(got) != want[0]+"|"+want[1]+"\n" {
				t.Fatalf("worker saw %q", got)
			}
		})
	}
}

func TestPaneSplitBeforeIsStillKillable(t *testing.T) {
	h := newHost(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	hd, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "att-before", CWD: t.TempDir(), Argv: []string{"cat"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.run(ctx, "split-window", "-b", "-d", "-t", hd.Locator, "cat"); err != nil {
		t.Fatal(err)
	}
	obs, err := h.Inventory(ctx)
	if err != nil || len(obs) != 1 || obs[0].Handle != hd {
		t.Fatalf("inventory %+v %v (handle %+v)", obs, err, hd)
	}
	if err := h.Kill(ctx, hd); err != nil {
		t.Fatal(err)
	}
}

func TestServerWithNoSessionsIsEmptyInventory(t *testing.T) {
	h := newHost(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := h.run(ctx, "new-session", "-d", "-s", "tmp", "cat"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.run(ctx, "set", "-s", "exit-empty", "off"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.run(ctx, "kill-session", "-t", "tmp"); err != nil {
		t.Fatal(err)
	}
	if obs, err := h.Inventory(ctx); err != nil || len(obs) != 0 {
		t.Fatalf("inventory %+v %v", obs, err)
	}
}

func TestFindsTmuxOutsideMinimalPath(t *testing.T) {
	dir := t.TempDir()
	fake := dir + "/tmux"
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho found\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	old := fallbackDirs
	fallbackDirs = []string{"/nonexistent", dir}
	t.Cleanup(func() { fallbackDirs = old })
	t.Setenv("PATH", t.TempDir())
	h := New("s")
	out, err := h.run(context.Background(), "-V")
	if err != nil || !strings.Contains(out, "found") {
		t.Fatalf("out %q err %v", out, err)
	}
}

func TestSendTextTravelsOnStdinAsABracketedPaste(t *testing.T) {
	h := newHost(t)
	dir := t.TempDir()
	log := dir + "/argv.log"
	wrapper := dir + "/tmux"
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >>" + log + "\nexec " + h.Bin + " \"$@\"\n"
	if err := os.WriteFile(wrapper, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	h.Bin = wrapper
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	hd, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "att-paste", CWD: t.TempDir(), Argv: []string{"cat"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Send(ctx, hd, "secret-plan-7731"); err != nil {
		t.Fatal(err)
	}
	var out string
	for i := 0; i < 20; i++ {
		out, _ = h.Read(ctx, hd, 20)
		if strings.Contains(out, "secret-plan-7731") {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !strings.Contains(out, "secret-plan-7731") {
		t.Fatalf("message never reached the pane: %q", out)
	}
	argv, _ := os.ReadFile(log)
	if strings.Contains(string(argv), "secret-plan-7731") {
		t.Fatalf("message text reached tmux argv:\n%s", argv)
	}
	if !strings.Contains(string(argv), "paste-buffer -p") {
		t.Fatalf("message was not pasted with bracketed paste:\n%s", argv)
	}
	if strings.Contains(string(argv), "load-buffer -b acp-") && !strings.Contains(string(argv), "-d") {
		t.Fatalf("paste buffer is not deleted after use:\n%s", argv)
	}
}

func TestTmuxHostMeetsTheContract(t *testing.T) {
	terminaltest.Contract(t, newHost(t), []string{"cat"})
}

func TestFailedPasteLeavesNoBufferBehind(t *testing.T) {
	h := newHost(t)
	dir := t.TempDir()
	wrapper := dir + "/tmux"
	script := "#!/bin/sh\nfor a in \"$@\"; do [ \"$a\" = paste-buffer ] && exit 1; done\nexec " + h.Bin + " \"$@\"\n"
	if err := os.WriteFile(wrapper, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	real := h.Bin
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	hd, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "att-nopaste", CWD: t.TempDir(), Argv: []string{"cat"}})
	if err != nil {
		t.Fatal(err)
	}
	h.Bin = wrapper
	if err := h.Send(ctx, hd, "secret-plan-7731"); err == nil {
		t.Fatal("a failed paste reported success")
	}
	h.Bin = real
	bufs, _ := h.run(ctx, "list-buffers", "-F", "#{buffer_name}")
	if strings.Contains(bufs, pasteBufferPrefix) {
		t.Fatalf("message text left in a tmux buffer: %q", bufs)
	}
}

func TestKillSparesASessionThatLinksTheWorkerWindow(t *testing.T) {
	h := newHost(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	hd, err := h.Launch(ctx, terminal.LaunchSpec{AttemptID: "att-link", CWD: t.TempDir(), Argv: []string{"cat"}})
	if err != nil {
		t.Fatal(err)
	}
	out, err := h.run(ctx, "new-session", "-d", "-P", "-F", "#{pane_pid}", "-s", "mine", "sh", "-c", `trap "" HUP; exec sleep 60`)
	if err != nil {
		t.Fatal(err)
	}
	mine, _ := strconv.Atoi(strings.TrimSpace(out))
	if mine <= 1 {
		t.Fatalf("pid from %q", out)
	}
	t.Cleanup(func() { syscall.Kill(-mine, syscall.SIGKILL) })
	if _, err := h.run(ctx, "link-window", "-s", "acp-att-link:", "-t", "mine:9"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if err := h.Kill(ctx, hd); err != nil {
		t.Fatal(err)
	}
	if !proc.GroupRunning(mine) {
		t.Fatal("Kill took down a process of another session")
	}
}
