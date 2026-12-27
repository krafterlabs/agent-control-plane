package proc

import (
	"acp/internal/constants"
	"errors"
	"os"
	"os/exec"
	"slices"
	"syscall"
	"testing"
	"time"
)

func sleeper(t *testing.T) *exec.Cmd {
	t.Helper()
	c := exec.Command("sh", "-c", "sleep 5")
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Process.Kill(); c.Wait() })
	return c
}

func TestParentOfThisProcess(t *testing.T) {
	got, err := Parent(os.Getpid())
	if err != nil || got != os.Getppid() {
		t.Fatalf("Parent = %d, %v; want %d", got, err, os.Getppid())
	}
}

func TestBirthIsStableAndDistinguishesProcesses(t *testing.T) {
	a1, err := Birth(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	a2, _ := Birth(os.Getpid())
	if a1 != a2 {
		t.Fatalf("birth changed between reads: %q vs %q", a1, a2)
	}
	c := sleeper(t)
	b, err := Birth(c.Process.Pid)
	if err != nil || b == a1 {
		t.Fatalf("a different process must have a different birth: %q %q %v", a1, b, err)
	}
}

func TestCmdlineParsesArguments(t *testing.T) {
	c := sleeper(t)
	var argv []string
	var err error
	for i := 0; i < 50; i++ {
		if argv, err = Cmdline(c.Process.Pid); err == nil && slices.Contains(argv, "-c") {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil || !slices.Contains(argv, "-c") || !slices.Contains(argv, "sleep 5") {
		t.Fatalf("argv = %q, %v", argv, err)
	}
}

func TestExitedProcessIsAnErrorNeverAZeroValue(t *testing.T) {
	c := exec.Command("true")
	if err := c.Run(); err != nil {
		t.Fatal(err)
	}
	pid := c.Process.Pid
	if p, err := Parent(pid); err == nil {
		t.Errorf("Parent of an exited pid returned %d, nil", p)
	}
	if b, err := Birth(pid); err == nil {
		t.Errorf("Birth of an exited pid returned %q, nil", b)
	}
	if a, err := Cmdline(pid); err == nil {
		t.Errorf("Cmdline of an exited pid returned %q, nil", a)
	} else if !errors.Is(err, constants.ERR_PROC_GONE) {
		t.Errorf("want constants.ERR_PROC_GONE, got %v", err)
	}
}

func TestGroupRunningIgnoresZombies(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	if !GroupRunning(pid) {
		t.Fatal("a live group reported as gone")
	}
	cmd.Process.Kill()
	for i := 0; i < 500 && GroupRunning(pid); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if GroupRunning(pid) {
		t.Fatal("an unreaped zombie counted as running")
	}
	if err := syscall.Kill(-pid, 0); err != nil {
		t.Fatalf("zombie was already reaped: %v", err)
	}
}
