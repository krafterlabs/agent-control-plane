package cli

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

type tickRunner struct{ calls chan string }

func (r tickRunner) Run(_ context.Context, args ...string) ([]byte, string, int, error) {
	r.calls <- strings.Join(args, " ")
	return nil, "", 0, nil
}

func (r tickRunner) Stream(context.Context, ...string) (io.ReadCloser, error) { return nil, nil }

func TestDashboardTicksUntilItStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	r := tickRunner{calls: make(chan string, 8)}
	done := make(chan struct{})
	go func() {
		tickWhile(ctx, r, time.Millisecond)
		close(done)
	}()
	if got := <-r.calls; got != "tick --json" {
		t.Fatalf("%q", got)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("did not stop")
	}
}
