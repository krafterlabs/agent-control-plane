package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigAndRoleWritesKeepSymlinks(t *testing.T) {
	old := editorTTY
	editorTTY = func(io.Reader) bool { return true }
	t.Cleanup(func() { editorTTY = old })
	for name, args := range map[string][]string{
		"config set":  {"config", "set", "dashboard.port", "7001"},
		"config init": {"config", "init", "--force"},
		"config edit": {"config", "edit"},
		"role add":    {"roles", "add", "mine", "--description", "Mine.", "--access", "read", "--body", "New.", "--force"},
		"role edit":   {"roles", "edit", "mine"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			h.env["VISUAL"] = "true"
			path := filepath.Join(h.home, "config.yml")
			seed := testRules
			if args[0] == "roles" {
				path = filepath.Join(h.home, "roles", "mine.md")
				seed = "---\nname: mine\ndescription: Old.\naccess: read\n---\n\nBody.\n"
			}
			dotfile := filepath.Join(t.TempDir(), "dotfile")
			if err := os.WriteFile(dotfile, []byte(seed), 0o640); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(dotfile, 0o640); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			_ = os.Remove(path)
			if err := os.Symlink(dotfile, path); err != nil {
				t.Fatal(err)
			}
			if code, out, errs := h.run(args...); code != ExitOK {
				t.Fatalf("%d %q %q", code, out, errs)
			}
			if fi, err := os.Lstat(path); err != nil || fi.Mode()&os.ModeSymlink == 0 {
				t.Fatalf("the symlink was replaced: %v", err)
			}
			if fi, err := os.Stat(dotfile); err != nil || fi.Mode().Perm() != 0o640 {
				t.Fatalf("mode = %v %v", fi.Mode(), err)
			}
		})
	}
}

func TestWriteThroughFollowsRelativeAndDanglingLinks(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "dot", "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	first := filepath.Join(dir, "first")
	second := filepath.Join(dir, "dot", "second")
	if err := os.Symlink("dot/second", first); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("sub/missing", second); err != nil {
		t.Fatal(err)
	}
	if err := writeThrough(first, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "dot", "sub", "missing")); got != "x" {
		t.Fatalf("content %q", got)
	}
	for _, link := range []string{first, second} {
		if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("%s is no longer a symlink: %v", link, err)
		}
	}
}

func TestWriteThroughRefusesASymlinkLoop(t *testing.T) {
	a := filepath.Join(t.TempDir(), "a")
	if err := os.Symlink(a, a); err != nil {
		t.Fatal(err)
	}
	if err := writeThrough(a, []byte("x"), 0o600); err == nil || !strings.Contains(err.Error(), "symbolic links") {
		t.Fatalf("err = %v", err)
	}
}
