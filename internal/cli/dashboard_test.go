package cli

import (
	"acp/internal/dashproc"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/fstest"
	"time"

	"acp/internal/constants"
	"acp/internal/dashserver"
	"acp/internal/types"
	"acp/web"
)

type dashTestRunner struct {
	stdout []byte
}

func (d *dashTestRunner) Run(ctx context.Context, args ...string) ([]byte, string, int, error) {
	return d.stdout, "", 0, nil
}

func (d *dashTestRunner) Stream(ctx context.Context, args ...string) (io.ReadCloser, error) {
	return nil, io.EOF
}

type dashOpenerSpy struct {
	mu      sync.Mutex
	started []string
}

func (s *dashOpenerSpy) start(url string) error {
	s.mu.Lock()
	s.started = append(s.started, url)
	s.mu.Unlock()
	return nil
}

func (s *dashOpenerSpy) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.started)
}

func patchDashboard(t *testing.T, port int, runner types.Runner) (func(), chan struct{}) {
	t.Helper()
	ready := make(chan struct{}, 1)
	oldServe := dashboardServe
	oldRunner := dashboardNewRunner
	oldCtx := dashboardContext
	ctx, cancel := context.WithCancel(context.Background())
	dashboardServe = func(c context.Context, addr string, h http.Handler, onListen func(net.Addr)) error {
		return dashserver.Serve(c, addr, h, func(a net.Addr) {
			select {
			case ready <- struct{}{}:
			default:
			}
			if onListen != nil {
				onListen(a)
			}
		})
	}
	dashboardNewRunner = func(string) types.Runner { return runner }
	dashboardContext = func() (context.Context, context.CancelFunc) { return ctx, cancel }
	return func() {
		cancel()
		dashboardServe = oldServe
		dashboardNewRunner = oldRunner
		dashboardContext = oldCtx
	}, ready
}

func TestDashboardInjectedAssets(t *testing.T) {
	oldAssets := dashboardAssets
	dashboardAssets = func() fs.FS {
		return fstest.MapFS{"assets/injected.js": &fstest.MapFile{Data: []byte("injected")}}
	}
	t.Cleanup(func() { dashboardAssets = oldAssets })
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	cleanup, ready := patchDashboard(t, port, &dashTestRunner{})
	defer cleanup()
	done := make(chan waitResult, 1)
	go func() {
		code, out, errs := newHarness(t).run("dashboard", "--port", strconv.Itoa(port))
		done <- waitResult{code, out, errs}
	}()
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal("server did not listen")
	}
	resp, err := http.Get(fmt.Sprintf("http://%s:%d/assets/injected.js", constants.DASHBOARD_WANT_HOST_PREFIX, port))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(body) != "injected" {
		t.Fatalf("asset %d %q", resp.StatusCode, body)
	}
	cleanup()
	<-done
}

func TestDashboardServesPageAndState(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	runner := &dashTestRunner{stdout: []byte(`{"ok":true}`)}
	cleanup, ready := patchDashboard(t, port, runner)
	h := newHarness(t)
	done := make(chan waitResult, 1)
	go func() {
		code, out, errs := h.run("dashboard", "--port", strconv.Itoa(port))
		done <- waitResult{code, out, errs}
	}()
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal("server did not listen")
	}
	url := fmt.Sprintf("http://%s:%d/\n", constants.DASHBOARD_WANT_HOST_PREFIX, port)
	resp, err := http.Get(fmt.Sprintf("http://%s:%d%s", constants.DASHBOARD_WANT_HOST_PREFIX, port, constants.DASHBOARD_ROUTE_INDEX))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !bytes.Equal(body, web.Index()) {
		t.Fatalf("index bytes differ len %d vs %d", len(body), len(web.Index()))
	}
	req, _ := http.NewRequest(constants.DASHBOARD_METHOD_GET, fmt.Sprintf("http://%s:%d%s", constants.DASHBOARD_WANT_HOST_PREFIX, port, constants.DASHBOARD_ROUTE_API_STATE), nil)
	req.Host = fmt.Sprintf("%s:%d", constants.DASHBOARD_WANT_HOST_PREFIX, port)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	stateBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(stateBody) != `{"ok":true}` {
		t.Fatalf("state %d %q", resp.StatusCode, stateBody)
	}
	cleanup()
	r := <-done
	if r.code != ExitOK || !strings.Contains(r.out, url) {
		t.Fatalf("run %d out %q err %q", r.code, r.out, r.errs)
	}
}

func TestDashboardListenFlagUsageError(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("dashboard", "--listen", "0.0.0.0")
	if code != ExitUsage || out != "" || !strings.Contains(errs, "flag provided but not defined") {
		t.Fatalf("%d out %q err %q", code, out, errs)
	}
}

func TestDashboardBadPortUsage(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("dashboard", "--port", "0")
	if code != ExitUsage || out != "" {
		t.Fatalf("%d out %q err %q", code, out, errs)
	}
	code, out, errs = h.run("dashboard", "--port", "-5")
	if code != ExitUsage || out != "" {
		t.Fatalf("negative port %d out %q err %q", code, out, errs)
	}
}

func TestDashboardStartsWithoutLedger(t *testing.T) {
	port := 49156
	oldServe := dashboardServe
	oldCtx := dashboardContext
	ctx, cancel := context.WithCancel(context.Background())
	listened := make(chan struct{})
	dashboardServe = func(c context.Context, addr string, h http.Handler, onListen func(net.Addr)) error {
		if onListen != nil {
			onListen(&net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: port})
		}
		close(listened)
		<-c.Done()
		return nil
	}
	dashboardContext = func() (context.Context, context.CancelFunc) { return ctx, cancel }
	t.Cleanup(func() {
		cancel()
		dashboardServe = oldServe
		dashboardContext = oldCtx
	})
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(testRules), 0o644); err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, home: home, pid: 300,
		env:  map[string]string{"ACP_HOME": home, "ACP_BACKEND": "fake", "TERM": "xterm"},
		proc: procMap{parent: map[int]int{300: 200}, birth: map[int]string{}, cmd: map[int][]string{}}}
	done := make(chan int, 1)
	go func() {
		done <- Run([]string{"dashboard", "--port", strconv.Itoa(port)}, IO{
			Out: io.Discard, Err: io.Discard, In: strings.NewReader(""), Pid: h.pid, Proc: h.proc,
			Getenv: func(k string) string { return h.env[k] },
		})
	}()
	select {
	case <-listened:
	case <-time.After(3 * time.Second):
		t.Fatal("listen timeout")
	}
	cancel()
	if code := <-done; code != ExitOK {
		t.Fatalf("code %d", code)
	}
}

func TestDashboardHelpPortFlag(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("dashboard", "-h")
	if code != ExitOK || errs != "" {
		t.Fatalf("%d %q", code, errs)
	}
	want := "TCP port (default: dashboard.port, 6900)"
	if !strings.Contains(out, want) {
		t.Fatalf("missing %q in:\n%s", want, out)
	}
	if strings.Contains(out, "default -1") || strings.Contains(out, "(default 6900)") {
		t.Fatalf("duplicate or sentinel default in:\n%s", out)
	}
}

func TestDashboardPortInUse(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	defer ln.Close()
	h := newHarness(t)
	code, out, errs := h.run("dashboard", "--port", strconv.Itoa(port))
	if code != ExitError || out != "" || !strings.Contains(errs, fmt.Sprintf("port %d is in use", port)) {
		t.Fatalf("%d out %q err %q", code, out, errs)
	}
}

func TestDashboardServeFailsBeforeListenEmptyStdout(t *testing.T) {
	port := 49152
	oldServe := dashboardServe
	t.Cleanup(func() { dashboardServe = oldServe })
	dashboardServe = func(context.Context, string, http.Handler, func(net.Addr)) error {
		return &net.OpError{Err: syscall.EADDRINUSE}
	}
	h := newHarness(t)
	code, out, errs := h.run("dashboard", "--port", strconv.Itoa(port))
	if code != ExitError || out != "" || !strings.Contains(errs, fmt.Sprintf("port %d is in use", port)) {
		t.Fatalf("%d out %q err %q", code, out, errs)
	}
}

type dashSyncWriter struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (w *dashSyncWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.Write(p)
}

func (w *dashSyncWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.String()
}

func TestDashboardURLPrintedOnListen(t *testing.T) {
	port := 49153
	oldServe := dashboardServe
	oldCtx := dashboardContext
	ctx, cancel := context.WithCancel(context.Background())
	listened := make(chan struct{})
	dashboardServe = func(c context.Context, addr string, h http.Handler, onListen func(net.Addr)) error {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return err
		}
		if onListen == nil {
			ln.Close()
			t.Fatal("onListen nil")
			return nil
		}
		onListen(ln.Addr())
		close(listened)
		<-c.Done()
		ln.Close()
		return nil
	}
	dashboardContext = func() (context.Context, context.CancelFunc) { return ctx, cancel }
	t.Cleanup(func() {
		cancel()
		dashboardServe = oldServe
		dashboardContext = oldCtx
	})
	h := newHarness(t)
	var out dashSyncWriter
	var errb bytes.Buffer
	io := IO{Out: &out, Err: &errb, In: strings.NewReader(""), Pid: h.pid, Proc: h.proc,
		Getenv: func(k string) string { return h.env[k] }}
	done := make(chan int, 1)
	go func() { done <- Run([]string{"dashboard", "--port", strconv.Itoa(port)}, io) }()
	select {
	case <-listened:
	case <-time.After(3 * time.Second):
		t.Fatal("listen timeout")
	}
	got := strings.TrimSpace(out.String())
	wantURL := fmt.Sprintf("http://%s:%d/", constants.DASHBOARD_WANT_HOST_PREFIX, port)
	if got != wantURL {
		t.Fatalf("before serve return out %q want %q", got, wantURL)
	}
	cancel()
	if code := <-done; code != ExitOK {
		t.Fatalf("code %d err %q", code, errb.String())
	}
	if strings.TrimSpace(out.String()) != wantURL {
		t.Fatalf("final out %q", out.String())
	}
}

func TestDashboardJSONPrintedOnListen(t *testing.T) {
	port := 49154
	oldServe := dashboardServe
	oldCtx := dashboardContext
	ctx, cancel := context.WithCancel(context.Background())
	listened := make(chan struct{})
	dashboardServe = func(c context.Context, addr string, h http.Handler, onListen func(net.Addr)) error {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return err
		}
		if onListen != nil {
			onListen(ln.Addr())
		}
		close(listened)
		<-c.Done()
		ln.Close()
		return nil
	}
	dashboardContext = func() (context.Context, context.CancelFunc) { return ctx, cancel }
	t.Cleanup(func() {
		cancel()
		dashboardServe = oldServe
		dashboardContext = oldCtx
	})
	h := newHarness(t)
	var out dashSyncWriter
	io := IO{Out: &out, Err: io.Discard, In: strings.NewReader(""), Pid: h.pid, Proc: h.proc,
		Getenv: func(k string) string { return h.env[k] }}
	done := make(chan int, 1)
	go func() { done <- Run([]string{"dashboard", "--json", "--port", strconv.Itoa(port)}, io) }()
	<-listened
	var got map[string]any
	if json.Unmarshal([]byte(strings.TrimSpace(out.String())), &got) != nil {
		t.Fatalf("out %q", out.String())
	}
	wantURL := fmt.Sprintf("http://%s:%d/", constants.DASHBOARD_WANT_HOST_PREFIX, port)
	if got["url"] != wantURL || int(got["port"].(float64)) != port {
		t.Fatalf("got %v", got)
	}
	cancel()
	<-done
}

func TestDashboardOpenAfterURLOnListen(t *testing.T) {
	spy := &dashOpenerSpy{}
	oldOpen := dashboardOpen
	dashboardOpen = func(url string, io IO) { _ = spy.start(url) }
	t.Cleanup(func() { dashboardOpen = oldOpen })
	port := 49155
	oldServe := dashboardServe
	oldRunner := dashboardNewRunner
	oldCtx := dashboardContext
	ctx, cancel := context.WithCancel(context.Background())
	mayListen := make(chan struct{})
	listened := make(chan struct{})
	dashboardServe = func(c context.Context, addr string, h http.Handler, onListen func(net.Addr)) error {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return err
		}
		<-mayListen
		if onListen != nil {
			onListen(ln.Addr())
		}
		close(listened)
		<-c.Done()
		ln.Close()
		return nil
	}
	dashboardNewRunner = func(string) types.Runner { return &dashTestRunner{} }
	dashboardContext = func() (context.Context, context.CancelFunc) { return ctx, cancel }
	t.Cleanup(func() {
		cancel()
		dashboardServe = oldServe
		dashboardNewRunner = oldRunner
		dashboardContext = oldCtx
	})
	h := newHarness(t)
	done := make(chan int, 1)
	go func() {
		done <- Run([]string{"dashboard", "--port", strconv.Itoa(port), "--open"}, IO{
			Out: io.Discard, Err: io.Discard, In: strings.NewReader(""), Pid: h.pid, Proc: h.proc,
			Getenv: func(k string) string { return h.env[k] },
		})
	}()
	time.Sleep(20 * time.Millisecond)
	if spy.count() != 0 {
		t.Fatalf("open before listen count %d", spy.count())
	}
	close(mayListen)
	select {
	case <-listened:
	case <-time.After(3 * time.Second):
		t.Fatal("listen timeout")
	}
	if spy.count() != 1 {
		t.Fatalf("openers %d", spy.count())
	}
	cancel()
	<-done
}

func TestDashboardJSONOutput(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	cleanup, ready := patchDashboard(t, port, &dashTestRunner{})
	h := newHarness(t)
	done := make(chan waitResult, 1)
	go func() {
		code, out, errs := h.run("dashboard", "--json", "--port", strconv.Itoa(port))
		done <- waitResult{code, out, errs}
	}()
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal("listen timeout")
	}
	cleanup()
	r := <-done
	var got map[string]any
	if r.code != ExitOK || json.Unmarshal([]byte(strings.TrimSpace(r.out)), &got) != nil {
		t.Fatalf("%d %q %q", r.code, r.out, r.errs)
	}
	wantURL := fmt.Sprintf("http://%s:%d/", constants.DASHBOARD_WANT_HOST_PREFIX, port)
	if got["url"] != wantURL {
		t.Fatalf("got %v", got)
	}
	if _, ok := got["listen"]; ok {
		t.Fatalf("listen field present %v", got)
	}
	if int(got["port"].(float64)) != port {
		t.Fatalf("port %v", got["port"])
	}
}

func TestDashboardOpenOnlyWithFlag(t *testing.T) {
	spy := &dashOpenerSpy{}
	old := dashboardOpen
	dashboardOpen = func(url string, io IO) { _ = spy.start(url) }
	t.Cleanup(func() { dashboardOpen = old })
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	cleanup, ready := patchDashboard(t, port, &dashTestRunner{})
	h := newHarness(t)
	done := make(chan waitResult, 1)
	go func() {
		code, out, errs := h.run("dashboard", "--port", strconv.Itoa(port), "--open")
		done <- waitResult{code, out, errs}
	}()
	<-ready
	cleanup()
	<-done
	if spy.count() != 1 {
		t.Fatalf("openers %d", spy.count())
	}
	spy.mu.Lock()
	spy.started = nil
	spy.mu.Unlock()
	cleanup2, ready2 := patchDashboard(t, port, &dashTestRunner{})
	done2 := make(chan waitResult, 1)
	go func() {
		code, out, errs := h.run("dashboard", "--port", strconv.Itoa(port))
		done2 <- waitResult{code, out, errs}
	}()
	<-ready2
	cleanup2()
	<-done2
	if spy.count() != 0 {
		t.Fatal("opener without --open")
	}
}

func TestDashboardAddrInUseDetect(t *testing.T) {
	if !dashAddrInUse(&net.OpError{Err: syscall.EADDRINUSE}) {
		t.Fatal("eaddrinuse")
	}
}

func TestActionsReplacesTheBackgroundDashboard(t *testing.T) {
	h := newHarness(t)
	old := exec.Command("sleep", "30")
	if err := old.Start(); err != nil {
		t.Fatal(err)
	}
	gone := make(chan struct{})
	go func() { _ = old.Wait(); close(gone) }()
	t.Cleanup(func() { _ = old.Process.Kill() })
	birth, err := dashproc.Birth(old.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	statePath, err := dashStateFilePath(func(k string) string { return h.env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if err := dashproc.Save(statePath, types.DashboardState{PID: old.Process.Pid, Port: 6911, Birth: birth}); err != nil {
		t.Fatal(err)
	}
	prev := operatorTerminal
	operatorTerminal = func(io.Reader) bool { return true }
	t.Cleanup(func() { operatorTerminal = prev })
	restore, _ := patchDashboard(t, 6911, &dashTestRunner{})
	defer restore()
	dashboardServe = func(context.Context, string, http.Handler, func(net.Addr)) error { return nil }
	if code, _, errs := h.run("dashboard", "--actions", "--port", "6911"); code != ExitOK {
		t.Fatalf("%d %s", code, errs)
	}
	select {
	case <-gone:
	case <-time.After(5 * time.Second):
		t.Fatal("the read-only dashboard still holds the port")
	}
}

func TestASecondForegroundDashboardKeepsTheLiveRecord(t *testing.T) {
	h := newHarness(t)
	old := exec.Command("sleep", "30")
	if err := old.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = old.Process.Kill(); _ = old.Wait() })
	birth, err := dashproc.Birth(old.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	statePath, err := dashStateFilePath(func(k string) string { return h.env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if err := dashproc.Save(statePath, types.DashboardState{PID: old.Process.Pid, Port: 6911, Birth: birth}); err != nil {
		t.Fatal(err)
	}
	restore, _ := patchDashboard(t, 6912, &dashTestRunner{})
	defer restore()
	dashboardServe = func(_ context.Context, _ string, _ http.Handler, onListen func(net.Addr)) error {
		onListen(&net.TCPAddr{Port: 6912})
		return nil
	}
	if code, _, errs := h.run("dashboard", "--port", "6912"); code != ExitOK {
		t.Fatalf("%d %s", code, errs)
	}
	st, ok, err := dashproc.Load(statePath)
	if err != nil || !ok || st.PID != old.Process.Pid {
		t.Fatalf("background record lost: %+v %v %v", st, ok, err)
	}
}
