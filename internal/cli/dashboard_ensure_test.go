package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"acp/internal/constants"
	"acp/internal/types"
	"acp/internal/utils"
)

type dashEnsureStarterSpy struct {
	mu    sync.Mutex
	calls [][]string
}

func (s *dashEnsureStarterSpy) record(argv []string) error {
	s.mu.Lock()
	cp := append([]string(nil), argv...)
	s.calls = append(s.calls, cp)
	s.mu.Unlock()
	return nil
}

func (s *dashEnsureStarterSpy) lastArgv() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.calls) == 0 {
		return nil
	}
	return s.calls[len(s.calls)-1]
}

func writeDashState(t *testing.T, home string, st types.DashboardState) {
	t.Helper()
	p := filepath.Join(home, constants.DASHBOARD_STATE_FILE)
	b, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := utils.WriteFileAtomic(p, b, 0o600, 0o700); err != nil {
		t.Fatal(err)
	}
}

func TestDashboardStateFileModes(t *testing.T) {
	home := filepath.Join(t.TempDir(), "acp")
	st := types.DashboardState{PID: 999, Port: 6901, URL: "http://127.0.0.1:6901/?t=abc"}
	p := filepath.Join(home, constants.DASHBOARD_STATE_FILE)
	if err := dashSaveState(p, st); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode %o want 0600", info.Mode().Perm())
	}
	dirInfo, err := os.Stat(home)
	if err != nil {
		t.Fatal(err)
	}
	if dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode %o want 0700", dirInfo.Mode().Perm())
	}
}

func TestDashboardEnsureReusesHealthyState(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(testRules), 0o644); err != nil {
		t.Fatal(err)
	}
	wantURL := "http://127.0.0.1:6910/?t=deadbeef"
	writeDashState(t, home, types.DashboardState{PID: 42, Port: 6910, URL: wantURL})
	spy := &dashEnsureStarterSpy{}
	oldStart := dashboardDetachedStart
	oldAlive := dashboardPidAlive
	oldProbe := dashboardHTTPProbe
	oldNow := dashboardNow
	oldSleep := dashboardSleep
	dashboardDetachedStart = spy.record
	dashboardPidAlive = func(pid int) bool { return pid == 42 }
	dashboardHTTPProbe = func(port int) bool { return port == 6910 }
	dashboardNow = func() time.Time { return time.Unix(0, 0) }
	dashboardSleep = func(time.Duration) {}
	t.Cleanup(func() {
		dashboardDetachedStart = oldStart
		dashboardPidAlive = oldAlive
		dashboardHTTPProbe = oldProbe
		dashboardNow = oldNow
		dashboardSleep = oldSleep
	})
	h := &harness{t: t, home: home, pid: 300,
		env:  map[string]string{"ACP_HOME": home, "ACP_BACKEND": "fake", "TERM": "xterm"},
		proc: procMap{parent: map[int]int{300: 200}, birth: map[int]string{}, cmd: map[int][]string{}}}
	code, out, errs := h.run("dashboard", "--ensure", "--port", "6910")
	if code != ExitOK || errs != "" || strings.TrimSpace(out) != wantURL {
		t.Fatalf("%d out %q err %q", code, out, errs)
	}
	if spy.lastArgv() != nil {
		t.Fatalf("started child %v", spy.lastArgv())
	}
}

func TestDashboardEnsureReuseJSON(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(testRules), 0o644); err != nil {
		t.Fatal(err)
	}
	wantURL := "http://127.0.0.1:6911/?t=cafe"
	writeDashState(t, home, types.DashboardState{PID: 7, Port: 6911, URL: wantURL})
	oldStart := dashboardDetachedStart
	oldAlive := dashboardPidAlive
	oldProbe := dashboardHTTPProbe
	oldSleep := dashboardSleep
	dashboardDetachedStart = func([]string) error { return nil }
	dashboardPidAlive = func(int) bool { return true }
	dashboardHTTPProbe = func(int) bool { return true }
	dashboardSleep = func(time.Duration) {}
	t.Cleanup(func() {
		dashboardDetachedStart = oldStart
		dashboardPidAlive = oldAlive
		dashboardHTTPProbe = oldProbe
		dashboardSleep = oldSleep
	})
	h := &harness{t: t, home: home, pid: 300,
		env:  map[string]string{"ACP_HOME": home, "ACP_BACKEND": "fake"},
		proc: procMap{parent: map[int]int{}, birth: map[int]string{}, cmd: map[int][]string{}}}
	code, out, errs := h.run("dashboard", "--ensure", "--json")
	if code != ExitOK || errs != "" {
		t.Fatalf("%d err %q", code, errs)
	}
	var got map[string]any
	if json.Unmarshal([]byte(strings.TrimSpace(out)), &got) != nil {
		t.Fatalf("out %q", out)
	}
	if got["url"] != wantURL || int(got["port"].(float64)) != 6911 || got["started"] != false {
		t.Fatalf("got %v", got)
	}
}

func TestDashboardEnsureStartsDetachedWithPortArgv(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(testRules), 0o644); err != nil {
		t.Fatal(err)
	}
	spy := &dashEnsureStarterSpy{}
	port := 6912
	wantURL := fmt.Sprintf("http://127.0.0.1:%d/?t=new", port)
	oldStart := dashboardDetachedStart
	oldAlive := dashboardPidAlive
	oldProbe := dashboardHTTPProbe
	oldExec := dashboardExecutable
	oldNow := dashboardNow
	oldSleep := dashboardSleep
	tick := 0
	dashboardDetachedStart = spy.record
	dashboardPidAlive = func(int) bool { return false }
	dashboardHTTPProbe = func(int) bool { return false }
	dashboardExecutable = func() (string, error) { return "/bin/acp-test", nil }
	dashboardNow = func() time.Time { return time.Unix(int64(tick), 0) }
	dashboardSleep = func(time.Duration) {
		tick++
		if tick == 2 {
			writeDashState(t, home, types.DashboardState{PID: 88, Port: port, URL: wantURL})
		}
	}
	t.Cleanup(func() {
		dashboardDetachedStart = oldStart
		dashboardPidAlive = oldAlive
		dashboardHTTPProbe = oldProbe
		dashboardExecutable = oldExec
		dashboardNow = oldNow
		dashboardSleep = oldSleep
	})
	h := &harness{t: t, home: home, pid: 300,
		env:  map[string]string{"ACP_HOME": home, "ACP_BACKEND": "fake"},
		proc: procMap{parent: map[int]int{}, birth: map[int]string{}, cmd: map[int][]string{}}}
	code, out, errs := h.run("dashboard", "--ensure", "--port", strconv.Itoa(port))
	if code != ExitOK || errs != "" || strings.TrimSpace(out) != wantURL {
		t.Fatalf("%d out %q err %q", code, out, errs)
	}
	argv := spy.lastArgv()
	if len(argv) != 3 || argv[0] != "dashboard" || argv[1] != "--port" || argv[2] != strconv.Itoa(port) {
		t.Fatalf("argv %v", argv)
	}
}

func TestDashboardEnsureStaleStateStartsChild(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(testRules), 0o644); err != nil {
		t.Fatal(err)
	}
	writeDashState(t, home, types.DashboardState{PID: 1, Port: 6913, URL: "http://127.0.0.1:6913/?t=old"})
	spy := &dashEnsureStarterSpy{}
	wantURL := "http://127.0.0.1:6913/?t=fresh"
	oldStart := dashboardDetachedStart
	oldAlive := dashboardPidAlive
	oldProbe := dashboardHTTPProbe
	oldSleep := dashboardSleep
	n := 0
	dashboardDetachedStart = spy.record
	dashboardPidAlive = func(int) bool { return false }
	dashboardHTTPProbe = func(int) bool { return false }
	dashboardSleep = func(time.Duration) {
		n++
		if n == 1 {
			writeDashState(t, home, types.DashboardState{PID: 2, Port: 6913, URL: wantURL})
		}
	}
	t.Cleanup(func() {
		dashboardDetachedStart = oldStart
		dashboardPidAlive = oldAlive
		dashboardHTTPProbe = oldProbe
		dashboardSleep = oldSleep
	})
	h := &harness{t: t, home: home, pid: 300,
		env:  map[string]string{"ACP_HOME": home, "ACP_BACKEND": "fake"},
		proc: procMap{parent: map[int]int{}, birth: map[int]string{}, cmd: map[int][]string{}}}
	code, out, errs := h.run("dashboard", "--ensure", "--port", "6913")
	if code != ExitOK || errs != "" || strings.TrimSpace(out) != wantURL {
		t.Fatalf("%d out %q err %q", code, out, errs)
	}
	if spy.lastArgv() == nil {
		t.Fatal("no child")
	}
}

func TestDashboardEnsurePollTimeout(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(testRules), 0o644); err != nil {
		t.Fatal(err)
	}
	port := 6914
	oldStart := dashboardDetachedStart
	oldSleep := dashboardSleep
	oldNow := dashboardNow
	tick := 0
	t0 := time.Unix(0, 0)
	dashboardDetachedStart = func([]string) error { return nil }
	dashboardNow = func() time.Time {
		return t0.Add(time.Duration(tick) * constants.DASHBOARD_ENSURE_POLL_INTERVAL)
	}
	dashboardSleep = func(time.Duration) { tick++ }
	t.Cleanup(func() {
		dashboardDetachedStart = oldStart
		dashboardSleep = oldSleep
		dashboardNow = oldNow
	})
	h := &harness{t: t, home: home, pid: 300,
		env:  map[string]string{"ACP_HOME": home, "ACP_BACKEND": "fake"},
		proc: procMap{parent: map[int]int{}, birth: map[int]string{}, cmd: map[int][]string{}}}
	code, out, errs := h.run("dashboard", "--ensure", "--port", strconv.Itoa(port))
	msg := fmt.Sprintf(constants.DASHBOARD_ERR_DID_NOT_START_FMT, port)
	if code != ExitError || out != "" || !strings.Contains(errs, msg) {
		t.Fatalf("%d out %q err %q want %q", code, out, errs, msg)
	}
}

func TestDashboardEnsureStartedJSON(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(testRules), 0o644); err != nil {
		t.Fatal(err)
	}
	wantURL := "http://127.0.0.1:6915/?t=x"
	oldStart := dashboardDetachedStart
	oldSleep := dashboardSleep
	dashboardDetachedStart = func([]string) error { return nil }
	n := 0
	dashboardSleep = func(time.Duration) {
		n++
		if n == 1 {
			writeDashState(t, home, types.DashboardState{PID: 3, Port: 6915, URL: wantURL})
		}
	}
	t.Cleanup(func() {
		dashboardDetachedStart = oldStart
		dashboardSleep = oldSleep
	})
	h := &harness{t: t, home: home, pid: 300,
		env:  map[string]string{"ACP_HOME": home, "ACP_BACKEND": "fake"},
		proc: procMap{parent: map[int]int{}, birth: map[int]string{}, cmd: map[int][]string{}}}
	code, out, errs := h.run("dashboard", "--ensure", "--json", "--port", "6915")
	if code != ExitOK || errs != "" {
		t.Fatalf("%d err %q", code, errs)
	}
	var got map[string]any
	if json.Unmarshal([]byte(strings.TrimSpace(out)), &got) != nil {
		t.Fatal(out)
	}
	if got["started"] != true {
		t.Fatalf("got %v", got)
	}
}

func TestDashboardEnsureTokenNotOnStderr(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(testRules), 0o644); err != nil {
		t.Fatal(err)
	}
	tok := "secrettokenabc"
	wantURL := "http://127.0.0.1:6916/?t=" + tok
	writeDashState(t, home, types.DashboardState{PID: 9, Port: 6916, URL: wantURL})
	oldAlive := dashboardPidAlive
	oldProbe := dashboardHTTPProbe
	dashboardPidAlive = func(int) bool { return true }
	dashboardHTTPProbe = func(int) bool { return true }
	t.Cleanup(func() {
		dashboardPidAlive = oldAlive
		dashboardHTTPProbe = oldProbe
	})
	h := &harness{t: t, home: home, pid: 300,
		env:  map[string]string{"ACP_HOME": home, "ACP_BACKEND": "fake"},
		proc: procMap{parent: map[int]int{}, birth: map[int]string{}, cmd: map[int][]string{}}}
	_, _, errs := h.run("dashboard", "--ensure")
	if strings.Contains(errs, tok) {
		t.Fatalf("token on stderr: %q", errs)
	}
}
