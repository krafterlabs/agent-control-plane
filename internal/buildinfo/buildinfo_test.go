package buildinfo

import (
	"runtime"
	"runtime/debug"
	"testing"

	"acp/internal/types"
)

func TestWithSettings(t *testing.T) {
	kv := func(k, v string) debug.BuildSetting { return debug.BuildSetting{Key: k, Value: v} }
	for _, c := range []struct {
		name string
		in   []debug.BuildSetting
		want types.BuildInfo
	}{
		{"none", nil, types.BuildInfo{Version: "v1"}},
		{"clean", []debug.BuildSetting{kv("vcs.revision", "abc"), kv("vcs.time", "2026-12-16"), kv("vcs.modified", "false")}, types.BuildInfo{Version: "v1", Commit: "abc", Date: "2026-12-16"}},
		{"dirty", []debug.BuildSetting{kv("vcs.modified", "true")}, types.BuildInfo{Version: "v1", Dirty: true}},
		{"unrelated key", []debug.BuildSetting{kv("GOOS", "plan9")}, types.BuildInfo{Version: "v1"}},
	} {
		if got := withSettings(types.BuildInfo{Version: "v1"}, c.in); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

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
