package scheduler

import (
	"os"
	"path/filepath"
	"testing"

	"acp/internal/task"
)

func TestLeaseConflictSeesThroughSymlinks(t *testing.T) {
	real, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	os.Mkdir(filepath.Join(real, "docs"), 0o755)
	os.Symlink(real, link)
	os.Symlink(filepath.Join(real, "docs"), filepath.Join(real, "alias"))
	brief := func(cwd string, paths ...string) task.Brief {
		return task.Brief{CWD: cwd, Scope: task.Scope{Paths: paths}}
	}
	for name, c := range map[string]struct {
		held, next task.Brief
		want       bool
	}{
		"full path through the link":   {brief(real, "a"), brief(link, filepath.Join(link, "a")), true},
		"ticket saved with the link":   {brief(link, "a"), brief(real, "a"), true},
		"tree saved with the link":     {brief(link, "**"), brief(real, "new/file"), true},
		"folder alias inside the tree": {brief(real, "docs/**"), brief(real, "alias/new"), true},
		"different files":              {brief(link, "a"), brief(real, "b"), false},
		"read only stays free":         {task.Brief{CWD: link, Scope: task.Scope{Paths: []string{}}}, brief(real, "a"), false},
	} {
		got := leaseConflict(task.Ticket{Brief: c.next}, []task.Ticket{{ID: "held", Brief: c.held}}) != ""
		if got != c.want {
			t.Errorf("%s: conflict = %v, want %v", name, got, c.want)
		}
	}
}
