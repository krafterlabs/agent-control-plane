package dashserver

import (
	"fmt"
	"os"
	"strings"
	"testing"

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
