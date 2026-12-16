package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveLayoutHonoursInstallHome(t *testing.T) {
	scratch := t.TempDir()
	l, err := resolveLayout(func(k string) string {
		if k == "ACP_INSTALL_HOME" {
			return scratch
		}
		return ""
	}, "/state")
	if err != nil || l.Home != scratch || l.StateDir != filepath.Join(scratch, ".acp", "install", "go") {
		t.Fatalf("scratch layout %+v %v", l, err)
	}
	t.Setenv("HOME", scratch)
	l, err = resolveLayout(func(string) string { return "" }, "/state")
	if err != nil || l.Home != scratch || l.StateDir != filepath.Join("/state", "install", "go") {
		t.Fatalf("live layout %+v %v", l, err)
	}
}

func TestScratchLayoutFindsAnOldLayoutInstall(t *testing.T) {
	scratch := t.TempDir()
	old := filepath.Join(scratch, ".local", "state", "acp", "install", "go")
	os.MkdirAll(old, 0o700)
	if l := scratchLayout(scratch); l.StateDir != old {
		t.Fatalf("old install not found: %+v", l)
	}
	os.MkdirAll(filepath.Join(scratch, ".acp", "install", "go"), 0o700)
	if l := scratchLayout(scratch); l.StateDir != filepath.Join(scratch, ".acp", "install", "go") {
		t.Fatalf("new layout must win once it exists: %+v", l)
	}
}
