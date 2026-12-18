package dashserver

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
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
	h := Handler(cfg, &fakeRun{}, page)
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
