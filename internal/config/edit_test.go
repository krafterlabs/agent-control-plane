package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"acp/internal/utils"
)

func TestSetKeyAndAtomicWrite(t *testing.T) {
	out, err := SetKey(nil, "retention_days", "30")
	if err != nil {
		t.Fatal(err)
	}
	r, err := Parse(out)
	if err != nil || r.RetentionDays != 30 {
		t.Fatalf("parsed %+v err=%v", r, err)
	}
	out, err = SetKey(out, "providers.claude.max_sessions", "5")
	if err != nil {
		t.Fatal(err)
	}
	r, err = Parse(out)
	if err != nil || r.Providers["claude"].MaxSessions != 5 {
		t.Fatalf("nested parsed %+v err=%v", r, err)
	}
	if _, err := SetKey(out, "bogus", "1"); err == nil || !strings.Contains(err.Error(), "invalid keys") {
		t.Fatalf("expected invalid key error, got %v", err)
	}
	if _, err := SetKey(out, "Retention", "1"); err == nil {
		t.Fatal("expected mixed-case rejection")
	}
	p := filepath.Join(t.TempDir(), "sub", "config.yml")
	if err := utils.WriteFileAtomic(p, out, 0o600, 0o700); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(p)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v err=%v", fi.Mode().Perm(), err)
	}
	if b, ok, err := ReadOrEmpty(p); err != nil || !ok || len(b) == 0 {
		t.Fatalf("read back ok=%v err=%v", ok, err)
	}
	if _, ok, err := ReadOrEmpty(p + ".missing"); err != nil || ok {
		t.Fatalf("missing ok=%v err=%v", ok, err)
	}
	if len(DefaultYAML()) == 0 {
		t.Fatal("empty DefaultYAML")
	}
}

func TestSetKeyDoubleColonKeepsDottedNames(t *testing.T) {
	out, err := SetKey(nil, "models::gpt-5.1", "gpt-5.1-codex")
	if err != nil {
		t.Fatal(err)
	}
	r, err := Parse(out)
	if err != nil || r.Models["gpt-5.1"] != "gpt-5.1-codex" {
		t.Fatalf("models=%v err=%v", r.Models, err)
	}
}

func TestEffectiveYAMLRoundTrips(t *testing.T) {
	r, err := Defaults()
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.EffectiveYAML()
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(b)
	if err != nil {
		t.Fatalf("effective output is not valid config: %v\n%s", err, b)
	}
	if back.Generation() != r.Generation() {
		t.Fatalf("generation changed: %s vs %s", back.Generation(), r.Generation())
	}
}

func TestSetKeyCanEditOneBandOfAListRoute(t *testing.T) {
	out, err := SetKey(DefaultYAML(), "routes::researcher::small", `["balanced"]`)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Routes["researcher"]; got["small"][0] != "balanced" || got["normal"][0] != "deep" || got["complex"][0] != "deep" {
		t.Fatalf("%v", got)
	}
}
