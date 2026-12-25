package utils

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	if err := WriteThrough(first, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "dot", "sub", "missing")); string(got) != "x" {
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
	if err := WriteThrough(a, []byte("x"), 0o600); err == nil || !strings.Contains(err.Error(), "symbolic links") {
		t.Fatalf("err = %v", err)
	}
}
