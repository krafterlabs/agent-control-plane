package buildinfo

import (
	"runtime"
	"testing"
)

func TestCurrent(t *testing.T) {
	got := Current("v0.4.0")
	if got.Version != "v0.4.0" {
		t.Fatalf("version = %q, want v0.4.0", got.Version)
	}
	if got.OS != runtime.GOOS || got.Arch != runtime.GOARCH || got.GoVersion != runtime.Version() {
		t.Fatalf("runtime mismatch: %+v", got)
	}
	if def := Current(""); def.Version != "dev" {
		t.Fatalf("empty version = %q, want dev", def.Version)
	}
}
