package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"acp/internal/constants"
	"acp/internal/types"
)

func TestDashboardForegroundWritesAndRemovesState(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(testRules), 0o644); err != nil {
		t.Fatal(err)
	}
	token := []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99, 0xaa}
	port := 49157
	oldGetpid := dashboardGetpid
	dashboardGetpid = func() int { return 4242 }
	t.Cleanup(func() { dashboardGetpid = oldGetpid })
	cleanup, ready := patchDashboard(t, port, &dashTestRunner{}, token)
	statePath := filepath.Join(home, constants.DASHBOARD_STATE_FILE)
	h := &harness{t: t, home: home, pid: 300,
		env:  map[string]string{"ACP_HOME": home, "ACP_BACKEND": "fake"},
		proc: procMap{parent: map[int]int{}, birth: map[int]string{}, cmd: map[int][]string{}}}
	done := make(chan int, 1)
	go func() {
		done <- Run([]string{"dashboard", "--port", strconv.Itoa(port)}, IO{
			Out: io.Discard, Err: io.Discard, In: strings.NewReader(""), Pid: h.pid, Proc: h.proc,
			Getenv: func(k string) string { return h.env[k] },
		})
	}()
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal("listen timeout")
	}
	var (
		b   []byte
		err error
	)
	for i := 0; i < 200; i++ {
		if b, err = os.ReadFile(statePath); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("state missing: %v", err)
	}
	var st types.DashboardState
	if json.Unmarshal(b, &st) != nil || st.PID != 4242 || st.Port != port || st.URL == "" {
		t.Fatalf("state %+v", st)
	}
	cleanup()
	<-done
	if _, err := os.Stat(statePath); !os.IsNotExist(err) {
		t.Fatalf("state still present err=%v", err)
	}
}
