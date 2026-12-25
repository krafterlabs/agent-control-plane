package dashproc

import (
	"path/filepath"
	"testing"

	"acp/internal/types"
)

func TestStopSignalsOnlyTheProcessThatWasRecorded(t *testing.T) {
	for name, tc := range map[string]struct {
		birth string
		want  bool
	}{"same process": {"then", true}, "reused pid": {"earlier", false}} {
		t.Run(name, func(t *testing.T) {
			oldAlive, oldBirth, oldKill := PidAlive, Birth, Kill
			t.Cleanup(func() { PidAlive, Birth, Kill = oldAlive, oldBirth, oldKill })
			killed := false
			PidAlive = func(int) bool { return !killed }
			Birth = func(int) (string, error) { return "then", nil }
			Kill = func(int) error { killed = true; return nil }
			path := filepath.Join(t.TempDir(), "dashboard.json")
			if err := Save(path, types.DashboardState{PID: 42, Port: 6900, Birth: tc.birth}); err != nil {
				t.Fatal(err)
			}
			stopped, err := Stop(path)
			if err != nil || stopped != tc.want || killed != tc.want {
				t.Fatalf("stopped=%v killed=%v err=%v", stopped, killed, err)
			}
		})
	}
}

func TestEnsureStartsOnceAndRestartReplacesAnOlderBuild(t *testing.T) {
	oldStart, oldAlive, oldBirth, oldKill, oldProbe := DetachedStart, PidAlive, Birth, Kill, HTTPProbe
	t.Cleanup(func() {
		DetachedStart, PidAlive, Birth, Kill, HTTPProbe = oldStart, oldAlive, oldBirth, oldKill, oldProbe
	})
	path := filepath.Join(t.TempDir(), "dashboard.json")
	build, live, starts := "v1", map[int]bool{}, 0
	DetachedStart = func(string, []string) error {
		starts++
		live[starts] = true
		return Save(path, types.DashboardState{PID: starts, Port: 6900, URL: "http://127.0.0.1:6900/", Build: build, Birth: "b"})
	}
	PidAlive = func(pid int) bool { return live[pid] }
	Birth = func(int) (string, error) { return "b", nil }
	Kill = func(pid int) error { live[pid] = false; return nil }
	HTTPProbe = func(int) bool { return true }
	exe := func() (string, error) { return "acp", nil }

	for _, want := range []bool{true, false} {
		if _, started, err := Ensure(path, "v1", 6900, false, exe); err != nil || started != want {
			t.Fatalf("started=%v err=%v", started, err)
		}
	}
	if url, err := Restart(path, "v1", "acp", false); err != nil || url != "" {
		t.Fatalf("a current dashboard was restarted: %q %v", url, err)
	}
	build = "v2"
	if url, err := Restart(path, "v2", "acp", false); err != nil || url == "" {
		t.Fatalf("an older build was kept: %q %v", url, err)
	}
	if starts != 2 || live[1] {
		t.Fatalf("starts=%d old alive=%v", starts, live[1])
	}
}
