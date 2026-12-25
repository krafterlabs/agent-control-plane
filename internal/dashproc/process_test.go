package dashproc

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"acp/internal/constants"
)

func TestProbeGivesUpOnASilentPort(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)
	done := make(chan bool, 1)
	go func() { done <- probe(srv.Listener.Addr().(*net.TCPAddr).Port) }()
	select {
	case ok := <-done:
		if ok {
			t.Fatal("a silent port counted as a running dashboard")
		}
	case <-time.After(constants.DASHBOARD_PROBE_TIMEOUT + 3*time.Second):
		t.Fatal("the probe never gave up")
	}
}
