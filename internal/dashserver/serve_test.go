package dashserver

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"acp/internal/constants"
	"acp/internal/types"
)

func TestServeLifecycle(t *testing.T) {
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	tcp := probe.Addr().(*net.TCPAddr)
	port := tcp.Port
	_ = probe.Close()
	page := []byte("ok")
	cfg := types.DashConfig{Port: port, Token: "t"}
	h := Handler(cfg, &fakeRun{}, page, nil)
	ctx, cancel := context.WithCancel(context.Background())
	addrCh := make(chan string, 1)
	errc := make(chan error, 1)
	go func() {
		errc <- Serve(ctx, fmt.Sprintf("127.0.0.1:%d", port), h, func(a net.Addr) {
			addrCh <- a.String()
		})
	}()
	var addr string
	select {
	case addr = <-addrCh:
	case <-time.After(3 * time.Second):
		t.Fatal("listen callback never fired")
	}
	resp, err := http.Get("http://" + addr + constants.DASHBOARD_ROUTE_INDEX)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "ok" {
		t.Fatalf("body %q", body)
	}
	cancel()
	select {
	case err := <-errc:
		if err != nil {
			t.Fatalf("Serve returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not stop")
	}
}

type sseIdleRun struct {
	fakeRun
	closeCount atomic.Int32
}

func (s *sseIdleRun) Stream(ctx context.Context, args ...string) (io.ReadCloser, error) {
	s.lastArgs = append([]string(nil), args...)
	pr, pw := io.Pipe()
	go func() {
		<-ctx.Done()
		_ = pw.Close()
	}()
	return &trackCloser{ReadCloser: pr, onClose: func() { s.closeCount.Add(1) }}, nil
}

func TestServeShutdownCancelsSSE(t *testing.T) {
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	_ = probe.Close()
	run := &sseIdleRun{}
	h := Handler(types.DashConfig{Port: port, Token: "tok"}, run, []byte("x"), nil)
	ctx, cancel := context.WithCancel(context.Background())
	addrCh := make(chan string, 1)
	errc := make(chan error, 1)
	go func() {
		errc <- Serve(ctx, fmt.Sprintf("127.0.0.1:%d", port), h, func(a net.Addr) {
			addrCh <- a.String()
		})
	}()
	var addr string
	select {
	case addr = <-addrCh:
	case <-time.After(3 * time.Second):
		t.Fatal("listen callback never fired")
	}
	req, err := http.NewRequestWithContext(context.Background(), constants.DASHBOARD_METHOD_GET, "http://"+addr+constants.DASHBOARD_ROUTE_API_EVENTS, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(constants.DASHBOARD_HEADER_X_ACP_TOKEN, "tok")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	cancel()
	select {
	case err := <-errc:
		if err != nil {
			t.Fatalf("Serve returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Serve did not stop within 1s")
	}
	deadline := time.Now().Add(time.Second)
	for run.closeCount.Load() < 1 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if run.closeCount.Load() < 1 {
		t.Fatal("stream reader not closed")
	}
}
