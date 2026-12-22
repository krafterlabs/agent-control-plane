package dashserver

import (
	"context"
	"io"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"acp/internal/constants"
)

type liveStreamRun struct {
	fakeRun
	calls   atomic.Int32
	closed  atomic.Int32
	writers chan *io.PipeWriter
}

func newLiveStreamRun() *liveStreamRun {
	return &liveStreamRun{writers: make(chan *io.PipeWriter, 4)}
}

func (l *liveStreamRun) Stream(context.Context, ...string) (io.ReadCloser, error) {
	l.calls.Add(1)
	pr, pw := io.Pipe()
	l.writers <- pw
	return &trackCloser{ReadCloser: pr, onClose: func() { l.closed.Add(1) }}, nil
}

func openTab(t *testing.T, h func(*mutexRecorder, context.Context)) (*mutexRecorder, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	rec := newMutexRecorder()
	done := make(chan struct{})
	go func() {
		h(rec, ctx)
		close(done)
	}()
	return rec, func() {
		cancel()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("tab did not close")
		}
	}
}

func waitEvents(t *testing.T, rec *mutexRecorder, want ...string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		got := strings.Join(rec.parseDataEvents(), ",")
		if got == strings.Join(want, ",") {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("events %q want %q", got, want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestEveryTabSharesOneWatch(t *testing.T) {
	run := newLiveStreamRun()
	handler := Handler(testCfg(), run, nil, nil)
	tab := func(rec *mutexRecorder, ctx context.Context) {
		req := httptest.NewRequestWithContext(ctx, constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_EVENTS, nil)
		req.Host = wantHostPort()
		handler.ServeHTTP(rec, req)
	}
	first, closeFirst := openTab(t, tab)
	w := <-run.writers
	_, _ = io.WriteString(w, "one\n")
	waitEvents(t, first, "one")
	second, closeSecond := openTab(t, tab)
	waitEvents(t, second, "one")
	closeFirst()
	_, _ = io.WriteString(w, "two\n")
	waitEvents(t, second, "one", "two")
	if run.calls.Load() != 1 || run.closed.Load() != 0 {
		t.Fatalf("watches started %d closed %d", run.calls.Load(), run.closed.Load())
	}
	closeSecond()
	if run.closed.Load() != 1 {
		t.Fatalf("the last tab left the watch running")
	}
	third, closeThird := openTab(t, tab)
	_, _ = io.WriteString(<-run.writers, "three\n")
	waitEvents(t, third, "three")
	closeThird()
}

func TestWatchHubDropsASlowTabAndBoundsItsBacklog(t *testing.T) {
	run := newLiveStreamRun()
	hub := newWatchHub(run, time.Hour)
	slow, _, err := hub.subscribe()
	if err != nil {
		t.Fatal(err)
	}
	defer hub.unsubscribe(slow)
	w := <-run.writers
	total := constants.DASHBOARD_HUB_TAB_BUFFER + constants.DASHBOARD_HUB_BACKLOG
	for i := 0; i < total; i++ {
		_, _ = io.WriteString(w, strconv.Itoa(i)+"\n")
	}
	got := 0
	deadline := time.After(2 * time.Second)
	for open := true; open; {
		select {
		case _, open = <-slow:
			if open {
				got++
			}
		case <-deadline:
			t.Fatal("the slow tab was never dropped")
		}
	}
	if got != constants.DASHBOARD_HUB_TAB_BUFFER {
		t.Fatalf("frames %d", got)
	}
	late, backlog, err := hub.subscribe()
	if err != nil {
		t.Fatal(err)
	}
	defer hub.unsubscribe(late)
	if len(backlog) != constants.DASHBOARD_HUB_BACKLOG {
		t.Fatalf("backlog %d", len(backlog))
	}
}
