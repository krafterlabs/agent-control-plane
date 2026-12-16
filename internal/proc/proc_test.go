package proc

import (
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"slices"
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
	} else if !errors.Is(err, ErrGone) {
		t.Errorf("want ErrGone, got %v", err)
	}
}

func procArgs(argc int, path string, padding int, args ...string) []byte {
	b := binary.NativeEndian.AppendUint32(nil, uint32(argc))
	b = append(b, path...)
	b = append(b, make([]byte, 1+padding)...)
	for _, a := range args {
		b = append(append(b, a...), 0)
	}
	return append(b, "ENV=1\x00"...)
}

func TestParseProcArgs(t *testing.T) {
	got, err := parseProcArgs(procArgs(3, "/bin/sh", 3, "sh", "-c", "sleep 5"))
	if err != nil || !slices.Equal(got, []string{"sh", "-c", "sleep 5"}) {
		t.Fatalf("%q %v", got, err)
	}
	if got, err := parseProcArgs(procArgs(2, "/bin/x", 0, "x", "")); err != nil || !slices.Equal(got, []string{"x", ""}) {
		t.Fatalf("empty trailing argument: %q %v", got, err)
	}
	for name, b := range map[string][]byte{"short": {1}, "no path end": append(binary.NativeEndian.AppendUint32(nil, 1), "/bin/sh"...), "too few args": procArgs(5, "/bin/sh", 1, "sh")} {
		if _, err := parseProcArgs(b); err == nil {
			t.Errorf("%s: accepted a malformed record", name)
		}
	}
}

func TestCwdIsThisDirectoryOrUnknown(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	want := wd
	if runtime.GOOS != "linux" {
		want = ""
	}
	if got := Cwd(os.Getpid()); got != want {
		t.Fatalf("Cwd = %q, want %q", got, want)
	}
}
