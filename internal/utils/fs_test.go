package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileAtomicReplacesWithModeAndLeavesNoTemp(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sub")
	p := filepath.Join(dir, "f.json")
	if err := WriteFileAtomic(p, []byte("one"), 0o600, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(p, []byte("two"), 0o600, 0o700); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	fi, _ := os.Stat(p)
	di, _ := os.Stat(dir)
	if err != nil || string(b) != "two" || fi.Mode().Perm() != 0o600 || di.Mode().Perm() != 0o700 {
		t.Fatalf("content %q mode %v dir %v err %v", b, fi.Mode().Perm(), di.Mode().Perm(), err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("temp files left behind: %v", entries)
	}
}

func TestWriteFileAtomicCleansUpWhenRenameFails(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "occupied")
	if err := os.MkdirAll(filepath.Join(target, "child"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(target, []byte("x"), 0o600, 0o700); err == nil {
		t.Fatal("writing over a non-empty directory succeeded")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("temp files left behind: %v", entries)
	}
}

func TestLockFileExcludesASecondHolderUntilUnlocked(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "f.lock")
	unlock, err := LockFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LockFile(p); err == nil {
		t.Fatal("a held lock was taken twice")
	}
	unlock()
	again, err := LockFile(p)
	if err != nil {
		t.Fatal(err)
	}
	again()
}
