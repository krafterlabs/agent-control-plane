package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"acp/internal/task"
)

func gitRepo(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(k, "t")
	}
	for _, k := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "t@example.invalid")
	}
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "sub", "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-qm", "i"}} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	return repo
}

func TestWorktreeTicketsRunSideBySide(t *testing.T) {
	h := newHarness(t)
	repo := gitRepo(t)
	underDashboard(t, h)
	for _, name := range []string{"one", "two"} {
		code, _, errs := h.run("launch", "implementer", "--operator", "--worktree", "--cwd", filepath.Join(repo, "sub"), "--paths", "a.txt", "--name", name, "--text", "x")
		if code != ExitOK {
			t.Fatalf("%s: %d %q", name, code, errs)
		}
		if !strings.Contains(errs, "worktree ") {
			t.Fatalf("the folder and branch are not reported: %q", errs)
		}
	}
	all := listTickets(t, h)
	if len(all) != 2 || all[1].State != task.Running {
		t.Fatalf("%+v", all)
	}
	for _, tk := range all {
		if !strings.HasPrefix(tk.Brief.CWD, filepath.Join(h.home, "worktrees")) || filepath.Base(tk.Brief.CWD) != "sub" {
			t.Fatalf("cwd %s", tk.Brief.CWD)
		}
		if _, err := os.Stat(filepath.Join(tk.Brief.CWD, "a.txt")); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSameFolderTicketsStillWait(t *testing.T) {
	h := newHarness(t)
	repo := gitRepo(t)
	underDashboard(t, h)
	var last int
	for _, name := range []string{"one", "two"} {
		last, _, _ = h.run("launch", "implementer", "--operator", "--cwd", repo, "--paths", "sub/a.txt", "--name", name, "--text", "x")
	}
	if last != ExitQueued {
		t.Fatalf("without --worktree the second ticket must queue: %d", last)
	}
}

func TestWorktreeRefusals(t *testing.T) {
	h := newHarness(t)
	repo := gitRepo(t)
	underDashboard(t, h)
	for name, args := range map[string][]string{
		"absolute path":  {"--cwd", repo, "--paths", filepath.Join(repo, "sub")},
		"not a git repo": {"--cwd", t.TempDir()},
		"receipt":        {"--cwd", repo, "--receipt", "r"},
	} {
		code, _, _ := h.run(append([]string{"launch", "implementer", "--operator", "--worktree", "--text", "x"}, args...)...)
		if code == ExitOK {
			t.Fatalf("%s was accepted", name)
		}
	}
	if left, _ := os.ReadDir(filepath.Join(h.home, "worktrees")); len(left) != 0 {
		t.Fatalf("worktrees left behind: %v", left)
	}
}
