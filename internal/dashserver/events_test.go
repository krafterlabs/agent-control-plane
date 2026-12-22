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

type mutexRecorder struct {
	httptest.ResponseRecorder
	mu sync.Mutex
}

func (m *mutexRecorder) Write(p []byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ResponseRecorder.Write(p)
}

func newMutexRecorder() *mutexRecorder {
	return &mutexRecorder{ResponseRecorder: *httptest.NewRecorder()}
}

func (m *mutexRecorder) bodyString() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Body == nil {
		return ""
	}
	return m.Body.String()
}

func (m *mutexRecorder) parseDataEvents() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Body == nil {
		return nil
	}
	var events []string
	sc := bufio.NewScanner(bytes.NewReader(m.Body.Bytes()))
	sc.Buffer(make([]byte, 0, 64*1024), constants.DASHBOARD_SSE_SCANNER_MAX)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "data: ") {
			events = append(events, strings.TrimPrefix(line, "data: "))
		}
	}
	return events
}

func (t *trackCloser) Close() error {
	t.once.Do(t.onClose)
	return t.ReadCloser.Close()
}

func TestServeEventsLines(t *testing.T) {
	run := &replayStreamRun{batches: [][]string{{"a", "b", "c"}}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_EVENTS, nil)
	req.Host = wantHostPort()
	rec := newMutexRecorder()
	done := make(chan struct{})
	go func() {
		serveHubEvents(rec, req, newWatchHub(run, time.Hour), time.Hour)
		close(done)
	}()
	deadline := time.Now().Add(2 * time.Second)
	var events []string
	for len(events) < 3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		events = rec.parseDataEvents()
	}
	cancel()
	<-done
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if len(run.lastArgs) != 3 || run.lastArgs[0] != constants.DASHBOARD_CMD_WATCH || run.lastArgs[1] != constants.DASHBOARD_FLAG_JSON || run.lastArgs[2] != "--follow" {
		t.Fatalf("argv %v", run.lastArgs)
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
	rec := httptest.NewRecorder()
	serveHubEvents(rec, req, newWatchHub(run, constants.DASHBOARD_RESTART_DELAY), 20*time.Millisecond)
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
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		serveHubEvents(rec, req, newWatchHub(run, constants.DASHBOARD_RESTART_DELAY), time.Hour)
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
	rec := httptest.NewRecorder()
	serveHubEvents(rec, req, newWatchHub(run, constants.DASHBOARD_RESTART_DELAY), time.Hour)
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
	tap := &sseTapWriter{notify: make(chan struct{}), release: make(chan struct{}), eventCap: 2}
	done := make(chan struct{})
	go func() {
		serveHubEvents(tap, req, newWatchHub(run, constants.DASHBOARD_RESTART_DELAY), time.Hour)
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

type replayStreamRun struct {
	fakeRun
	batches       [][]string
	streamCalls   atomic.Int32
	afterEOFNano  atomic.Int64
	restartAtNano atomic.Int64
	closeCount    atomic.Int32
}

func (r *replayStreamRun) Stream(ctx context.Context, args ...string) (io.ReadCloser, error) {
	r.lastArgs = append([]string(nil), args...)
	n := int(r.streamCalls.Add(1)) - 1
	if n >= len(r.batches) {
		pr, pw := io.Pipe()
		go func() {
			<-ctx.Done()
			_ = pw.Close()
		}()
		return &trackCloser{ReadCloser: pr, onClose: func() { r.closeCount.Add(1) }}, nil
	}
	if n == 1 {
		r.restartAtNano.Store(time.Now().UnixNano())
	}
	pr, pw := io.Pipe()
	go func() {
		var b strings.Builder
		for _, line := range r.batches[n] {
			b.WriteString(line)
			b.WriteByte('\n')
		}
		_, _ = io.WriteString(pw, b.String())
		_ = pw.Close()
		if n == 0 {
			r.afterEOFNano.Store(time.Now().UnixNano())
		}
	}()
	return &trackCloser{ReadCloser: pr, onClose: func() { r.closeCount.Add(1) }}, nil
}

func TestServeEventsReplayStreamOnEOF(t *testing.T) {
	run := &replayStreamRun{batches: [][]string{{"one", "two"}, {"three"}}}
	delay := 40 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_EVENTS, nil)
	req.Host = wantHostPort()
	rec := newMutexRecorder()
	done := make(chan struct{})
	go func() {
		serveHubEvents(rec, req, newWatchHub(run, delay), time.Hour)
		close(done)
	}()
	deadline := time.Now().Add(3 * time.Second)
	var events []string
	for len(events) < 3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		events = rec.parseDataEvents()
	}
	if len(events) != 3 || events[0] != "one" || events[1] != "two" || events[2] != "three" {
		t.Fatalf("events %v", events)
	}
	if run.streamCalls.Load() != 2 {
		t.Fatalf("stream calls %d", run.streamCalls.Load())
	}
	afterEOF := time.Unix(0, run.afterEOFNano.Load())
	restartAt := time.Unix(0, run.restartAtNano.Load())
	if restartAt.Before(afterEOF.Add(delay)) {
		t.Fatalf("second stream too soon after=%v restart=%v", afterEOF, restartAt)
	}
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

func TestServeEventsLongLine(t *testing.T) {
	long := strings.Repeat("z", 100*1024)
	run := &replayStreamRun{batches: [][]string{{long}}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_EVENTS, nil)
	req.Host = wantHostPort()
	rec := newMutexRecorder()
	done := make(chan struct{})
	go func() {
		serveHubEvents(rec, req, newWatchHub(run, time.Hour), time.Hour)
		close(done)
	}()
	deadline := time.Now().Add(2 * time.Second)
	var got string
	for got == "" && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		for _, ev := range rec.parseDataEvents() {
			got = ev
		}
	}
	cancel()
	<-done
	if got != long {
		t.Fatalf("len got %d want %d", len(got), len(long))
	}
}

type seqStreamStep struct {
	lines []string
	err   error
}

type seqStreamRun struct {
	fakeRun
	steps      []seqStreamStep
	calls      atomic.Int32
	closeCount atomic.Int32
}

func (s *seqStreamRun) Stream(ctx context.Context, args ...string) (io.ReadCloser, error) {
	s.lastArgs = append([]string(nil), args...)
	n := int(s.calls.Add(1)) - 1
	if n >= len(s.steps) {
		pr, pw := io.Pipe()
		go func() {
			<-ctx.Done()
			_ = pw.Close()
		}()
		return &trackCloser{ReadCloser: pr, onClose: func() { s.closeCount.Add(1) }}, nil
	}
	step := s.steps[n]
	if step.err != nil {
		return nil, step.err
	}
	pr, pw := io.Pipe()
	go func() {
		var b strings.Builder
		for _, line := range step.lines {
			b.WriteString(line)
			b.WriteByte('\n')
		}
		_, _ = io.WriteString(pw, b.String())
		_ = pw.Close()
	}()
	return &trackCloser{ReadCloser: pr, onClose: func() { s.closeCount.Add(1) }}, nil
}

func TestServeEventsRestartStreamErrorComment(t *testing.T) {
	run := &seqStreamRun{steps: []seqStreamStep{
		{lines: []string{"first"}},
		{err: io.ErrClosedPipe},
		{lines: []string{"second"}},
	}}
	delay := 30 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_EVENTS, nil)
	req.Host = wantHostPort()
	rec := newMutexRecorder()
	done := make(chan struct{})
	go func() {
		serveHubEvents(rec, req, newWatchHub(run, delay), time.Hour)
		close(done)
	}()
	deadline := time.Now().Add(3 * time.Second)
	var events []string
	var body string
	for time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		body = rec.bodyString()
		events = rec.parseDataEvents()
		if len(events) == 2 && strings.Contains(body, ": error") {
			break
		}
	}
	cancel()
	<-done
	if events[0] != "first" || events[1] != "second" {
		t.Fatalf("events %v", events)
	}
	if !strings.Contains(body, ": error") {
		t.Fatalf("missing error comment in %q", body)
	}
	if run.calls.Load() < 3 {
		t.Fatalf("stream calls %d", run.calls.Load())
	}
}

type errAfterLineRun struct {
	fakeRun
	closeCount atomic.Int32
}

func (e *errAfterLineRun) Stream(ctx context.Context, args ...string) (io.ReadCloser, error) {
	e.lastArgs = append([]string(nil), args...)
	pr, pw := io.Pipe()
	go func() {
		_, _ = io.WriteString(pw, "line\n")
		_ = pw.CloseWithError(io.ErrUnexpectedEOF)
	}()
	return &trackCloser{ReadCloser: pr, onClose: func() { e.closeCount.Add(1) }}, nil
}

func TestServeEventsScannerErrorComment(t *testing.T) {
	run := &errAfterLineRun{}
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequestWithContext(ctx, constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_EVENTS, nil)
	req.Host = wantHostPort()
	rec := newMutexRecorder()
	done := make(chan struct{})
	go func() {
		serveHubEvents(rec, req, newWatchHub(run, time.Hour), time.Hour)
		close(done)
	}()
	deadline := time.Now().Add(2 * time.Second)
	var body string
	for time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		body = rec.bodyString()
		if strings.Contains(body, ": error") && strings.Contains(body, "data: line") {
			break
		}
	}
	cancel()
	<-done
	if !strings.Contains(body, "data: line") {
		t.Fatalf("missing event in %q", body)
	}
	if !strings.Contains(body, ": error") {
		t.Fatalf("missing scanner error comment in %q", body)
	}
}

func TestServeEventsSendsHeadersBeforeAnyEvent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serveHubEvents(w, r, newWatchHub(&idleStreamRun{}, constants.DASHBOARD_RESTART_DELAY), time.Hour)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, constants.DASHBOARD_METHOD_GET, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("no response while idle: %v", err)
	}
	cancel()
	_ = resp.Body.Close()
}
