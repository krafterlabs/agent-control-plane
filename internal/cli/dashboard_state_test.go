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
	"acp/internal/dashproc"
	"acp/internal/types"
)

func TestDashboardForegroundWritesAndRemovesState(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(testRules), 0o644); err != nil {
		t.Fatal(err)
	}
	port := 49157
	oldGetpid := dashboardGetpid
	dashboardGetpid = func() int { return 4242 }
	t.Cleanup(func() { dashboardGetpid = oldGetpid })
	oldBirth := dashproc.Birth
	dashproc.Birth = testBirth
	t.Cleanup(func() { dashproc.Birth = oldBirth })
	cleanup, ready := patchDashboard(t, port, &dashTestRunner{})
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
	if json.Unmarshal(b, &st) != nil || st.PID != 4242 || st.Port != port || st.URL == "" || st.Birth != "4242:test" {
		t.Fatalf("state %+v", st)
	}
	cleanup()
	<-done
	if _, err := os.Stat(statePath); !os.IsNotExist(err) {
		t.Fatalf("state still present err=%v", err)
	}
}
