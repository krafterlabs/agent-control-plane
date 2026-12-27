package dashproc

import (
	"os"
	"path/filepath"
	"testing"

	"acp/internal/constants"
	"acp/internal/types"
)

func TestDashboardStateFileModes(t *testing.T) {
	home := filepath.Join(t.TempDir(), "acp")
	st := types.DashboardState{PID: 999, Port: 6901, URL: "http://127.0.0.1:6901/"}
	p := filepath.Join(home, constants.DASHBOARD_STATE_FILE)
	if err := Save(p, st); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode %o want 0600", info.Mode().Perm())
	}
	dirInfo, err := os.Stat(home)
	if err != nil {
		t.Fatal(err)
	}
	if dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode %o want 0700", dirInfo.Mode().Perm())
	}
}

func TestBuildIDChangesWithThePage(t *testing.T) {
	a := BuildID("v1", []byte("<html>a</html>"))
	if a != BuildID("v1", []byte("<html>a</html>")) {
		t.Fatal("build id is not stable")
	}
	if a == BuildID("v1", []byte("<html>b</html>")) || a == BuildID("v2", []byte("<html>a</html>")) {
		t.Fatal("build id must change with the version and the page")
	}
}

func TestSaveNeverOverwritesAnotherLiveDashboard(t *testing.T) {
	p := filepath.Join(t.TempDir(), "dashboard.json")
	me := os.Getpid()
	birth, err := Birth(me)
	if err != nil {
		t.Fatal(err)
	}
	live := types.DashboardState{PID: me, Port: 1, Birth: birth}
	if err := SaveUnlessLive(p, live); err != nil {
		t.Fatal(err)
	}
	if err := SaveUnlessLive(p, types.DashboardState{PID: me + 1, Port: 2}); err != nil {
		t.Fatal(err)
	}
	if st, _, _ := Load(p); st.PID != me {
		t.Fatalf("live record overwritten: %+v", st)
	}
	live.Birth = "recycled"
	if err := Save(p, live); err != nil {
		t.Fatal(err)
	}
	if err := SaveUnlessLive(p, types.DashboardState{PID: me + 1, Port: 2}); err != nil {
		t.Fatal(err)
	}
	if st, _, _ := Load(p); st.PID != me+1 {
		t.Fatalf("dead record kept: %+v", st)
	}
}
