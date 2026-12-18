package dashserver

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"acp/internal/constants"
)

type fakeStreamRun struct {
	fakeRun
	lines      []string
	streamErr  error
	closeCount atomic.Int32
}

func (f *fakeStreamRun) Stream(ctx context.Context, args ...string) (io.ReadCloser, error) {
	f.lastArgs = append([]string(nil), args...)
	if f.streamErr != nil {
		return nil, f.streamErr
	}
	pr, pw := io.Pipe()
	go func() {
		var b strings.Builder
		for _, line := range f.lines {
			b.WriteString(line)
			b.WriteByte('\n')
		}
		_, _ = io.WriteString(pw, b.String())
		_ = pw.Close()
	}()
	return &trackCloser{ReadCloser: pr, onClose: func() { f.closeCount.Add(1) }}, nil
}

type trackCloser struct {
	io.ReadCloser
	onClose func()
	once    sync.Once
}

func (t *trackCloser) Close() error {
	t.once.Do(t.onClose)
	return t.ReadCloser.Close()
}

func TestServeEventsLines(t *testing.T) {
	run := &fakeStreamRun{lines: []string{"a", "b", "c"}}
	req := httptest.NewRequest(constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_EVENTS, nil)
	req.Host = wantHostPort()
	req.Header.Set(constants.DASHBOARD_HEADER_X_ACP_TOKEN, "tok")
	rec := httptest.NewRecorder()
	serveEvents(rec, req, run, time.Hour)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if len(run.lastArgs) != 2 || run.lastArgs[0] != constants.DASHBOARD_CMD_WATCH || run.lastArgs[1] != constants.DASHBOARD_FLAG_JSON {
		t.Fatalf("argv %v", run.lastArgs)
	}
	var events []string
	sc := bufio.NewScanner(rec.Body)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "data: ") {
			events = append(events, strings.TrimPrefix(line, "data: "))
		}
	}
	if len(events) != 3 || events[0] != "a" || events[1] != "b" || events[2] != "c" {
		t.Fatalf("events %v", events)
	}
}

func TestServeEventsPing(t *testing.T) {
	run := &idleStreamRun{}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_EVENTS, nil)
	req.Host = wantHostPort()
	req.Header.Set(constants.DASHBOARD_HEADER_X_ACP_TOKEN, "tok")
	rec := httptest.NewRecorder()
	serveEvents(rec, req, run, 20*time.Millisecond)
	body := rec.Body.String()
	if !strings.Contains(body, ": ping") {
		t.Fatalf("missing ping in %q", body)
	}
}

type idleStreamRun struct {
	fakeRun
	closeCount atomic.Int32
}

func (i *idleStreamRun) Stream(ctx context.Context, args ...string) (io.ReadCloser, error) {
	i.lastArgs = append([]string(nil), args...)
	pr, pw := io.Pipe()
	go func() {
		<-ctx.Done()
		_ = pw.Close()
	}()
	return &trackCloser{ReadCloser: pr, onClose: func() { i.closeCount.Add(1) }}, nil
}

func TestServeEventsCancelClosesReader(t *testing.T) {
	run := &idleStreamRun{}
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequestWithContext(ctx, constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_EVENTS, nil)
	req.Host = wantHostPort()
	req.Header.Set(constants.DASHBOARD_HEADER_X_ACP_TOKEN, "tok")
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		serveEvents(rec, req, run, time.Hour)
		close(done)
	}()
	time.Sleep(30 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("serveEvents did not stop")
	}
	if run.closeCount.Load() < 1 {
		t.Fatal("stream reader not closed")
	}
}

func TestServeEventsStreamStart502(t *testing.T) {
	run := &fakeStreamRun{streamErr: io.ErrUnexpectedEOF}
	req := httptest.NewRequest(constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_EVENTS, nil)
	req.Host = wantHostPort()
	req.Header.Set(constants.DASHBOARD_HEADER_X_ACP_TOKEN, "tok")
	rec := httptest.NewRecorder()
	serveEvents(rec, req, run, time.Hour)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status %d body %q", rec.Code, rec.Body.Bytes())
	}
}

type sseTapWriter struct {
	notify   chan struct{}
	release  chan struct{}
	once     sync.Once
	eventCap int
	events   int
}

func (s *sseTapWriter) Header() http.Header {
	return http.Header{}
}

func (s *sseTapWriter) WriteHeader(int) {}

func (s *sseTapWriter) Write(p []byte) (int, error) {
	n := bytes.Count(p, []byte("data: "))
	if n > 0 {
		s.events += n
		if s.events == s.eventCap {
			s.once.Do(func() { close(s.notify) })
		}
		if s.events > s.eventCap {
			<-s.release
		}
	}
	return len(p), nil
}

func (s *sseTapWriter) Flush() {}

func goroutineBaseline() int {
	var n int
	for i := 0; i < 10; i++ {
		n = runtime.NumGoroutine()
		time.Sleep(5 * time.Millisecond)
	}
	return n
}

func goroutinesSettled(want int, slack int, timeout time.Duration) bool {
	limit := want + slack
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return runtime.NumGoroutine() <= limit
}

func TestServeEventsCancelDoesNotLeakReaderGoroutine(t *testing.T) {
	baseline := goroutineBaseline()
	lines := make([]string, 50)
	for i := range lines {
		lines[i] = strings.Repeat("x", 4) + strconv.Itoa(i)
	}
	run := &fakeStreamRun{lines: lines}
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequestWithContext(ctx, constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_EVENTS, nil)
	req.Host = wantHostPort()
	req.Header.Set(constants.DASHBOARD_HEADER_X_ACP_TOKEN, "tok")
	tap := &sseTapWriter{notify: make(chan struct{}), release: make(chan struct{}), eventCap: 2}
	done := make(chan struct{})
	go func() {
		serveEvents(tap, req, run, time.Hour)
		close(done)
	}()
	select {
	case <-tap.notify:
	case <-time.After(2 * time.Second):
		t.Fatal("did not receive two events")
	}
	cancel()
	close(tap.release)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("serveEvents did not return")
	}
	time.Sleep(20 * time.Millisecond)
	if !goroutinesSettled(baseline, 1, time.Second) {
		t.Fatalf("goroutines %d baseline %d", runtime.NumGoroutine(), baseline)
	}
}
