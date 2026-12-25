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
	"acp/internal/dashproc"
	"acp/internal/types"
	"acp/internal/utils"
)

type dashEnsureStarterSpy struct {
	mu    sync.Mutex
	calls [][]string
}

func (s *dashEnsureStarterSpy) record(_ string, argv []string) error {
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

func TestDashboardEnsureReusesHealthyState(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(testRules), 0o644); err != nil {
		t.Fatal(err)
	}
	wantURL := "http://127.0.0.1:6910/"
	writeDashState(t, home, types.DashboardState{PID: 42, Port: 6910, URL: wantURL, Build: dashCurrentBuild(), Birth: "42:test"})
	stubDashboardBirth(t)
	spy := &dashEnsureStarterSpy{}
	oldStart := dashproc.DetachedStart
	oldAlive := dashproc.PidAlive
	oldProbe := dashproc.HTTPProbe
	oldNow := dashproc.Now
	oldSleep := dashproc.Sleep
	dashproc.DetachedStart = spy.record
	dashproc.PidAlive = func(pid int) bool { return pid == 42 }
	dashproc.HTTPProbe = func(port int) bool { return port == 6910 }
	dashproc.Now = func() time.Time { return time.Unix(0, 0) }
	dashproc.Sleep = func(time.Duration) {}
	t.Cleanup(func() {
		dashproc.DetachedStart = oldStart
		dashproc.PidAlive = oldAlive
		dashproc.HTTPProbe = oldProbe
		dashproc.Now = oldNow
		dashproc.Sleep = oldSleep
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
	wantURL := "http://127.0.0.1:6911/"
	writeDashState(t, home, types.DashboardState{PID: 7, Port: 6911, URL: wantURL, Build: dashCurrentBuild(), Birth: "7:test"})
	stubDashboardBirth(t)
	oldStart := dashproc.DetachedStart
	oldAlive := dashproc.PidAlive
	oldProbe := dashproc.HTTPProbe
	oldSleep := dashproc.Sleep
	dashproc.DetachedStart = func(string, []string) error { return nil }
	dashproc.PidAlive = func(int) bool { return true }
	dashproc.HTTPProbe = func(int) bool { return true }
	dashproc.Sleep = func(time.Duration) {}
	t.Cleanup(func() {
		dashproc.DetachedStart = oldStart
		dashproc.PidAlive = oldAlive
		dashproc.HTTPProbe = oldProbe
		dashproc.Sleep = oldSleep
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
	wantURL := fmt.Sprintf("http://127.0.0.1:%d/", port)
	oldStart := dashproc.DetachedStart
	oldAlive := dashproc.PidAlive
	oldProbe := dashproc.HTTPProbe
	oldExec := dashboardExecutable
	oldNow := dashproc.Now
	oldSleep := dashproc.Sleep
	tick := 0
	dashproc.DetachedStart = spy.record
	dashproc.PidAlive = func(int) bool { return false }
	dashproc.HTTPProbe = func(int) bool { return false }
	dashboardExecutable = func() (string, error) { return "/bin/acp-test", nil }
	dashproc.Now = func() time.Time { return time.Unix(int64(tick), 0) }
	dashproc.Sleep = func(time.Duration) {
		tick++
		if tick == 2 {
			writeDashState(t, home, types.DashboardState{PID: 88, Port: port, URL: wantURL})
		}
	}
	t.Cleanup(func() {
		dashproc.DetachedStart = oldStart
		dashproc.PidAlive = oldAlive
		dashproc.HTTPProbe = oldProbe
		dashboardExecutable = oldExec
		dashproc.Now = oldNow
		dashproc.Sleep = oldSleep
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
	writeDashState(t, home, types.DashboardState{PID: 1, Port: 6913, URL: "http://127.0.0.1:6913/old"})
	spy := &dashEnsureStarterSpy{}
	wantURL := "http://127.0.0.1:6913/"
	oldStart := dashproc.DetachedStart
	oldAlive := dashproc.PidAlive
	oldProbe := dashproc.HTTPProbe
	oldSleep := dashproc.Sleep
	n := 0
	dashproc.DetachedStart = spy.record
	dashproc.PidAlive = func(int) bool { return false }
	dashproc.HTTPProbe = func(int) bool { return false }
	dashproc.Sleep = func(time.Duration) {
		n++
		if n == 1 {
			writeDashState(t, home, types.DashboardState{PID: 2, Port: 6913, URL: wantURL})
		}
	}
	t.Cleanup(func() {
		dashproc.DetachedStart = oldStart
		dashproc.PidAlive = oldAlive
		dashproc.HTTPProbe = oldProbe
		dashproc.Sleep = oldSleep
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
	oldStart := dashproc.DetachedStart
	oldSleep := dashproc.Sleep
	oldNow := dashproc.Now
	tick := 0
	t0 := time.Unix(0, 0)
	dashproc.DetachedStart = func(string, []string) error { return nil }
	dashproc.Now = func() time.Time {
		return t0.Add(time.Duration(tick) * constants.DASHBOARD_ENSURE_POLL_INTERVAL)
	}
	dashproc.Sleep = func(time.Duration) { tick++ }
	t.Cleanup(func() {
		dashproc.DetachedStart = oldStart
		dashproc.Sleep = oldSleep
		dashproc.Now = oldNow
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
	wantURL := "http://127.0.0.1:6915/"
	oldStart := dashproc.DetachedStart
	oldSleep := dashproc.Sleep
	dashproc.DetachedStart = func(string, []string) error { return nil }
	n := 0
	dashproc.Sleep = func(time.Duration) {
		n++
		if n == 1 {
			writeDashState(t, home, types.DashboardState{PID: 3, Port: 6915, URL: wantURL})
		}
	}
	t.Cleanup(func() {
		dashproc.DetachedStart = oldStart
		dashproc.Sleep = oldSleep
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

type dashKillSpy struct {
	mu     sync.Mutex
	killed []int
	alive  map[int]bool
}

func (k *dashKillSpy) kill(pid int) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.killed = append(k.killed, pid)
	k.alive[pid] = false
	return nil
}

func (k *dashKillSpy) isAlive(pid int) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.alive[pid]
}

func stubDashboard(t *testing.T, start func(string, []string) error, alive func(int) bool, probe func(int) bool, kill func(int) error, sleep func(time.Duration)) {
	t.Helper()
	oldStart, oldAlive, oldProbe, oldKill, oldSleep, oldNow := dashproc.DetachedStart, dashproc.PidAlive, dashproc.HTTPProbe, dashproc.Kill, dashproc.Sleep, dashproc.Now
	stubDashboardBirth(t)
	tick := 0
	dashproc.DetachedStart, dashproc.PidAlive, dashproc.HTTPProbe, dashproc.Kill = start, alive, probe, kill
	dashproc.Sleep = func(d time.Duration) {
		tick++
		sleep(d)
	}
	dashproc.Now = func() time.Time {
		return time.Unix(0, 0).Add(time.Duration(tick) * constants.DASHBOARD_ENSURE_POLL_INTERVAL)
	}
	t.Cleanup(func() {
		dashproc.DetachedStart, dashproc.PidAlive, dashproc.HTTPProbe, dashproc.Kill, dashproc.Sleep, dashproc.Now = oldStart, oldAlive, oldProbe, oldKill, oldSleep, oldNow
	})
}

func TestDashboardEnsureRestartsADashboardFromAnotherBuild(t *testing.T) {
	h := newHarness(t)
	home := h.home
	writeDashState(t, home, types.DashboardState{PID: 42, Port: 6920, URL: "http://127.0.0.1:6920/old", Build: "v0.0.1-oldpage", Birth: "42:test"})
	spy := &dashEnsureStarterSpy{}
	k := &dashKillSpy{alive: map[int]bool{42: true}}
	wantURL := "http://127.0.0.1:6920/"
	stubDashboard(t, spy.record, k.isAlive, func(p int) bool { return p == 6920 }, k.kill, func(time.Duration) {
		if spy.lastArgv() != nil {
			writeDashState(t, home, types.DashboardState{PID: 43, Port: 6920, URL: wantURL, Build: dashCurrentBuild()})
		}
	})
	code, out, errs := h.run("dashboard", "--ensure", "--port", "6920")
	if code != ExitOK || strings.TrimSpace(out) != wantURL {
		t.Fatalf("%d out %q err %q", code, out, errs)
	}
	if len(k.killed) != 1 || k.killed[0] != 42 {
		t.Fatalf("killed %v, want the old dashboard 42", k.killed)
	}
	if spy.lastArgv() == nil {
		t.Fatal("no new dashboard was started")
	}
}

func stubDashboardBirth(t *testing.T) {
	t.Helper()
	old := dashproc.Birth
	dashproc.Birth = testBirth
	t.Cleanup(func() { dashproc.Birth = old })
}

func testBirth(pid int) (string, error) { return strconv.Itoa(pid) + ":test", nil }

func TestDashboardEnsureNeverSignalsAProcessItCannotProveIsTheDashboard(t *testing.T) {
	for name, birth := range map[string]string{"pid reused": "42:earlier", "state without birth": ""} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			writeDashState(t, h.home, types.DashboardState{PID: 42, Port: 6923, URL: "http://127.0.0.1:6923/", Build: "v0.0.1-oldpage", Birth: birth})
			k := &dashKillSpy{alive: map[int]bool{42: true}}
			stubDashboard(t, func(string, []string) error { return nil }, k.isAlive, func(int) bool { return true }, k.kill, func(time.Duration) {})
			code, _, errs := h.run("dashboard", "--ensure", "--port", "6923")
			want := fmt.Sprintf(constants.DASHBOARD_ERR_PORT_HELD_FMT, 6923, 6923)
			if len(k.killed) != 0 {
				t.Fatalf("signalled %v", k.killed)
			}
			assertPortHeldAdvice(t, errs)
			if code != ExitError || !strings.Contains(errs, want) {
				t.Fatalf("%d err %q", code, errs)
			}
			_, kept, err := dashproc.Load(filepath.Join(h.home, constants.DASHBOARD_STATE_FILE))
			if err != nil || (birth == "" && !kept) {
				t.Fatalf("the state file of a dashboard that may be live is gone: %v", err)
			}
		})
	}
}

func TestDashboardEnsureNeverPrintsTheURLOfADeadDashboard(t *testing.T) {
	h := newHarness(t)
	home := h.home
	writeDashState(t, home, types.DashboardState{PID: 1, Port: 6921, URL: "http://127.0.0.1:6921/", Build: dashCurrentBuild()})
	stubDashboard(t, func(string, []string) error { return nil }, func(int) bool { return false }, func(int) bool { return false }, func(int) error { return nil }, func(time.Duration) {})
	code, out, errs := h.run("dashboard", "--ensure", "--port", "6921")
	if code != ExitError || strings.Contains(out, "t=dead") {
		t.Fatalf("%d out %q err %q", code, out, errs)
	}
}

func TestDashboardEnsureNamesAPortHeldByAnUnknownProcess(t *testing.T) {
	h := newHarness(t)
	stubDashboard(t, func(string, []string) error { return nil }, func(int) bool { return false }, func(p int) bool { return p == 6922 }, func(int) error { return nil }, func(time.Duration) {})
	code, _, errs := h.run("dashboard", "--ensure", "--port", "6922")
	want := fmt.Sprintf(constants.DASHBOARD_ERR_PORT_HELD_FMT, 6922, 6922)
	assertPortHeldAdvice(t, errs)
	if code != ExitError || !strings.Contains(errs, want) {
		t.Fatalf("%d err %q want %q", code, errs, want)
	}
}

func assertPortHeldAdvice(t *testing.T, errs string) {
	t.Helper()
	if !strings.Contains(errs, "-sTCP:LISTEN") || strings.Contains(errs, "did not record") || strings.Contains(errs, "run again") {
		t.Fatalf("misleading advice: %q", errs)
	}
}

func TestSetupRestartWarningSaysHowToStartTheDashboard(t *testing.T) {
	h := newHarness(t)
	writeDashState(t, h.home, types.DashboardState{PID: 42, Port: 6924, URL: "http://127.0.0.1:6924/", Build: "v0.0.1-oldpage"})
	k := &dashKillSpy{alive: map[int]bool{42: true}}
	stubDashboard(t, func(string, []string) error { return nil }, k.isAlive, func(int) bool { return true }, k.kill, func(time.Duration) {})
	var out, errs strings.Builder
	dashRestartAfterSetup("acp", true, false, IO{Out: &out, Err: &errs, Getenv: func(k string) string { return h.env[k] }})
	assertPortHeldAdvice(t, errs.String())
	if len(k.killed) != 0 || !strings.Contains(errs.String(), "acp dashboard --ensure") {
		t.Fatalf("killed %v err %q", k.killed, errs.String())
	}
}

func TestDashboardEnsureReportsADashboardThatWillNotStop(t *testing.T) {
	h := newHarness(t)
	home := h.home
	writeDashState(t, home, types.DashboardState{PID: 42, Port: 6923, URL: "http://127.0.0.1:6923/old", Build: "old", Birth: "42:test"})
	stubDashboard(t, func(string, []string) error { return nil }, func(int) bool { return true }, func(int) bool { return true }, func(int) error { return nil }, func(time.Duration) {})
	code, _, errs := h.run("dashboard", "--ensure", "--port", "6923")
	want := fmt.Sprintf(constants.DASHBOARD_ERR_DID_NOT_STOP_FMT, 42, 42)
	if code != ExitError || !strings.Contains(errs, want) {
		t.Fatalf("%d err %q want %q", code, errs, want)
	}
}

func TestDashboardEnsureKeepsTheStateOfASlowDashboard(t *testing.T) {
	h := newHarness(t)
	writeDashState(t, h.home, types.DashboardState{PID: 42, Port: 6930, URL: "http://127.0.0.1:6930/", Build: dashCurrentBuild(), Birth: "42:test"})
	spy := &dashEnsureStarterSpy{}
	stubDashboard(t, spy.record, func(int) bool { return true }, func(int) bool { return false }, func(int) error { return nil }, func(time.Duration) {})
	code, _, errs := h.run("dashboard", "--ensure", "--port", "6930")
	want := fmt.Sprintf(constants.DASHBOARD_ERR_NOT_ANSWERING_FMT, 42, 6930, 42)
	if code != ExitError || !strings.Contains(errs, want) {
		t.Fatalf("%d err %q want %q", code, errs, want)
	}
	if spy.lastArgv() != nil {
		t.Fatalf("started a second dashboard: %v", spy.lastArgv())
	}
	if _, ok, err := dashproc.Load(filepath.Join(h.home, constants.DASHBOARD_STATE_FILE)); !ok || err != nil {
		t.Fatalf("the state file is gone: %v", err)
	}
}

func TestDashboardEnsureWaitsForASlowDashboardToAnswer(t *testing.T) {
	h := newHarness(t)
	const URL = "http://127.0.0.1:6931/"
	writeDashState(t, h.home, types.DashboardState{PID: 42, Port: 6931, URL: URL, Build: dashCurrentBuild(), Birth: "42:test"})
	spy := &dashEnsureStarterSpy{}
	probes := 0
	stubDashboard(t, spy.record, func(int) bool { return true }, func(int) bool { probes++; return probes > 2 }, func(int) error { return nil }, func(time.Duration) {})
	code, out, errs := h.run("dashboard", "--ensure", "--port", "6931")
	if code != ExitOK || strings.TrimSpace(out) != URL || spy.lastArgv() != nil {
		t.Fatalf("%d out %q err %q started %v", code, out, errs, spy.lastArgv())
	}
}

func TestDashboardEnsureDoesNotReuseAReusedPID(t *testing.T) {
	h := newHarness(t)
	const URL = "http://127.0.0.1:6932/new"
	writeDashState(t, h.home, types.DashboardState{PID: 42, Port: 6932, URL: "http://127.0.0.1:6932/old", Build: dashCurrentBuild(), Birth: "42:earlier"})
	spy := &dashEnsureStarterSpy{}
	k := &dashKillSpy{alive: map[int]bool{42: true}}
	stubDashboard(t, spy.record, k.isAlive, func(int) bool { return true }, k.kill, func(time.Duration) {
		writeDashState(t, h.home, types.DashboardState{PID: 43, Port: 6932, URL: URL, Build: dashCurrentBuild(), Birth: "43:test"})
	})
	code, out, errs := h.run("dashboard", "--ensure", "--port", "6932")
	if code != ExitOK || strings.TrimSpace(out) != URL || spy.lastArgv() == nil || len(k.killed) != 0 {
		t.Fatalf("%d out %q err %q started %v killed %v", code, out, errs, spy.lastArgv(), k.killed)
	}
}

func TestDashboardEnsureWaitsForAnotherEnsure(t *testing.T) {
	h := newHarness(t)
	const URL = "http://127.0.0.1:6933/"
	statePath := filepath.Join(h.home, constants.DASHBOARD_STATE_FILE)
	spy := &dashEnsureStarterSpy{}
	stubDashboard(t, spy.record, func(int) bool { return true }, func(int) bool { return true }, func(int) error { return nil }, func(time.Duration) { time.Sleep(5 * time.Millisecond) })
	unlock, err := utils.LockFile(statePath + constants.LOCK_FILE_SUFFIX)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan string, 1)
	go func() {
		_, out, _ := h.run("dashboard", "--ensure", "--port", "6933")
		done <- out
	}()
	select {
	case out := <-done:
		unlock()
		t.Fatalf("did not wait for the lock: %q", out)
	case <-time.After(200 * time.Millisecond):
	}
	writeDashState(t, h.home, types.DashboardState{PID: 42, Port: 6933, URL: URL, Build: dashCurrentBuild(), Birth: "42:test"})
	unlock()
	if out := <-done; strings.TrimSpace(out) != URL || spy.lastArgv() != nil {
		t.Fatalf("out %q started %v", out, spy.lastArgv())
	}
}

func TestDashboardEnsureReplacesAHungDashboardFromAnotherBuild(t *testing.T) {
	h := newHarness(t)
	const URL = "http://127.0.0.1:6934/"
	writeDashState(t, h.home, types.DashboardState{PID: 42, Port: 6934, URL: "http://127.0.0.1:6934/old", Build: "old", Birth: "42:test"})
	spy := &dashEnsureStarterSpy{}
	k := &dashKillSpy{alive: map[int]bool{42: true}}
	stubDashboard(t, spy.record, k.isAlive, func(int) bool { return spy.lastArgv() != nil }, k.kill, func(time.Duration) {
		if spy.lastArgv() != nil {
			writeDashState(t, h.home, types.DashboardState{PID: 43, Port: 6934, URL: URL, Build: dashCurrentBuild(), Birth: "43:test"})
		}
	})
	code, out, errs := h.run("dashboard", "--ensure", "--port", "6934")
	if code != ExitOK || strings.TrimSpace(out) != URL || len(k.killed) != 1 || k.killed[0] != 42 || len(spy.calls) != 1 {
		t.Fatalf("%d out %q err %q killed %v started %v", code, out, errs, k.killed, spy.calls)
	}
}

func TestDashboardStopStopsOnlyTheRecordedDashboard(t *testing.T) {
	for name, c := range map[string]struct {
		birth  string
		killed int
		code   int
	}{"recorded dashboard": {"42:test", 1, ExitOK}, "reused pid": {"42:earlier", 0, ExitOK}, "birth unknown": {"", 0, ExitError}} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			writeDashState(t, h.home, types.DashboardState{PID: 42, Port: 6924, URL: "http://127.0.0.1:6924/", Birth: c.birth})
			k := &dashKillSpy{alive: map[int]bool{42: true}}
			stubDashboard(t, func(string, []string) error { return nil }, k.isAlive, func(int) bool { return true }, k.kill, func(time.Duration) {})
			code, _, errs := h.run("dashboard", "--stop")
			if code != c.code || len(k.killed) != c.killed {
				t.Fatalf("code %d killed %v err %q", code, k.killed, errs)
			}
		})
	}
}
