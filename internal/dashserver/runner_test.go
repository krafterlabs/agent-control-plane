package dashserver

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"acp/internal/constants"
)

func TestMain(m *testing.M) {
	if os.Getenv("DASHBOARD_TEST_HELPER") == "child" {
		runDashChildHelper()
		return
	}
	os.Exit(m.Run())
}

func runDashChildHelper() {
	if len(os.Args) < 2 {
		os.Exit(2)
	}
	switch os.Args[1] {
	case "echo_ticket":
		fmt.Print(os.Getenv(constants.ENV_ACP_TICKET))
	case "echo_args":
		fmt.Print(strings.Join(os.Args[2:], "\x1e"))
	default:
		os.Exit(2)
	}
}

func TestExecRunnerRunStdoutAndExit(t *testing.T) {
	run := NewExecRunner("/bin/echo")
	out, stderr, code, err := run.Run(t.Context(), "hello", "world")
	if err != nil || code != 0 || stderr != "" || string(out) != "hello world\n" {
		t.Fatalf("echo: out=%q stderr=%q code=%d err=%v", out, stderr, code, err)
	}
}

func TestExecRunnerRunExitCode(t *testing.T) {
	run := NewExecRunner("/bin/sh")
	_, stderr, code, err := run.Run(t.Context(), "-c", "exit 3")
	if err != nil || code != 3 {
		t.Fatalf("exit 3: stderr=%q code=%d err=%v", stderr, code, err)
	}
}

func TestExecRunnerArgvNotShell(t *testing.T) {
	t.Setenv("DASHBOARD_TEST_HELPER", "child")
	run := NewExecRunner(os.Args[0])
	out, _, code, err := run.Run(t.Context(), "echo_args", "one", "; rm -rf x", "three")
	if err != nil || code != 0 {
		t.Fatalf("helper: code=%d err=%v", code, err)
	}
	parts := strings.Split(string(out), "\x1e")
	if len(parts) != 3 || parts[1] != "; rm -rf x" {
		t.Fatalf("args not preserved: %#v", parts)
	}
}

func TestExecRunnerStripsWorkerEnv(t *testing.T) {
	t.Setenv("DASHBOARD_TEST_HELPER", "child")
	t.Setenv(constants.ENV_ACP_TICKET, "must-not-leak")
	run := NewExecRunner(os.Args[0])
	out, _, code, err := run.Run(t.Context(), "echo_ticket")
	if err != nil || code != 0 {
		t.Fatalf("helper: code=%d err=%v", code, err)
	}
	if strings.TrimSpace(string(out)) != "" {
		t.Fatalf("ACP_TICKET leaked: %q", out)
	}
}

func TestExecRunnerCannotStart(t *testing.T) {
	run := NewExecRunner("/no/such/binary/acp")
	_, _, _, err := run.Run(t.Context(), "x")
	if err == nil {
		t.Fatal("expected start error")
	}
}

func TestExecRunnerStderrCap(t *testing.T) {
	run := NewExecRunner("/bin/sh")
	big := strings.Repeat("x", constants.DASHBOARD_RUNNER_STDERR_LIMIT+500)
	_, stderr, code, err := run.Run(t.Context(), "-c", "echo "+big+" 1>&2")
	if err != nil || code != 0 {
		t.Fatalf("stderr cap run: code=%d err=%v", code, err)
	}
	if len(stderr) > constants.DASHBOARD_RUNNER_STDERR_LIMIT {
		t.Fatalf("stderr len %d > cap", len(stderr))
	}
}

func TestExecRunnerCancelKillsTheGrandchild(t *testing.T) {
	for name, start := range map[string]func(context.Context, string) <-chan struct{}{
		"run": func(ctx context.Context, script string) <-chan struct{} {
			done := make(chan struct{})
			go func() {
				_, _, _, _ = NewExecRunner("/bin/sh").Run(ctx, "-c", script)
				close(done)
			}()
			return done
		},
		"stream": func(ctx context.Context, script string) <-chan struct{} {
			done := make(chan struct{})
			reader, err := NewExecRunner("/bin/sh").Stream(ctx, "-c", script)
			if err != nil {
				t.Fatal(err)
			}
			go func() {
				<-ctx.Done()
				_ = reader.Close()
				close(done)
			}()
			return done
		},
	} {
		t.Run(name, func(t *testing.T) {
			pidFile := filepath.Join(t.TempDir(), "pid")
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := start(ctx, "sleep 20 & echo $! > "+pidFile+"; wait")
			var pid int
			for deadline := time.Now().Add(5 * time.Second); pid == 0 && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
				b, _ := os.ReadFile(pidFile)
				pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
			}
			if pid == 0 {
				t.Fatal("the grandchild never started")
			}
			defer func() { _ = syscall.Kill(pid, syscall.SIGKILL) }()
			cancel()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("cancel did not return")
			}
			for deadline := time.Now().Add(2 * time.Second); processRuns(pid); time.Sleep(10 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatalf("grandchild %d still runs", pid)
				}
			}
		})
	}
}

func processRuns(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	return err != nil || !strings.Contains(string(stat), ") Z ")
}
