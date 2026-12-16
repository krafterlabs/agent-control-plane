package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCopyTreeKeepsRelativeLinksWorkingAfterTheMove(t *testing.T) {
	base := t.TempDir()
	src, dst, outside := filepath.Join(base, "old", "acp"), filepath.Join(base, "new"), filepath.Join(base, "shared")
	os.MkdirAll(filepath.Join(src, "roles"), 0o700)
	os.MkdirAll(outside, 0o700)
	os.MkdirAll(dst, 0o700)
	os.WriteFile(filepath.Join(outside, "team.md"), []byte("team"), 0o600)
	os.WriteFile(filepath.Join(src, "roles", "mine.md"), []byte("mine"), 0o600)
	os.Symlink("../../../shared/team.md", filepath.Join(src, "roles", "team.md"))
	os.Symlink("mine.md", filepath.Join(src, "roles", "alias.md"))
	if err := copyTree(src, dst, nil); err != nil {
		t.Fatal(err)
	}
	if err := verifyTree(src, dst, nil); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"team.md": "team", "alias.md": "mine"} {
		if b, err := os.ReadFile(filepath.Join(dst, "roles", name)); err != nil || string(b) != want {
			t.Fatalf("%s after the move: %q %v", name, b, err)
		}
	}
	if l, _ := os.Readlink(filepath.Join(dst, "roles", "alias.md")); l != "mine.md" {
		t.Fatalf("a link inside the tree must stay relative to the copy, got %q", l)
	}
}

func TestVerifyTreeCatchesABrokenLink(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(src, "f"), []byte("x"), 0o600)
	os.Symlink("f", filepath.Join(src, "l"))
	os.WriteFile(filepath.Join(dst, "f"), []byte("x"), 0o600)
	os.Symlink("missing", filepath.Join(dst, "l"))
	if err := verifyTree(src, dst, nil); err == nil {
		t.Fatal("verify accepted a link that no longer resolves")
	}
}

func TestCopyTreeKeepsModesAndLinksAndSkips(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(src, "d"), 0o700)
	os.WriteFile(filepath.Join(src, "d", "f"), []byte("x"), 0o640)
	os.WriteFile(filepath.Join(src, "skip"), []byte("y"), 0o600)
	os.Symlink("d/f", filepath.Join(src, "link"))
	skip := map[string]bool{filepath.Join(src, "skip"): true}
	if err := copyTree(src, dst, skip); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(dst, "d", "f")); err != nil || fi.Mode().Perm() != 0o640 {
		t.Fatalf("file mode %v %v", fi, err)
	}
	if fi, _ := os.Stat(filepath.Join(dst, "d")); fi.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode %v", fi.Mode())
	}
	if l, err := os.Readlink(filepath.Join(dst, "link")); err != nil || l != "d/f" {
		t.Fatalf("link %q %v", l, err)
	}
	if exists(filepath.Join(dst, "skip")) {
		t.Fatal("skipped file copied")
	}
	if err := verifyTree(src, dst, skip); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dst, "d", "f"), []byte("changed"), 0o640)
	if err := verifyTree(src, dst, skip); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("verify missed a difference: %v", err)
	}
	if err := copyTree(src, dst, skip); err == nil || !strings.Contains(err.Error(), "clashes") {
		t.Fatalf("second copy over existing files: %v", err)
	}
}
