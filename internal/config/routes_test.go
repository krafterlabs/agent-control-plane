package config

import (
	"slices"
	"strings"
	"testing"
)

func TestARouteListCoversEveryBand(t *testing.T) {
	r, err := Parse([]byte("routes:\n  reviewer: [deep, fast]\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, band := range bandOrder {
		if got := r.Routes["reviewer"][band]; !slices.Equal(got, []string{"deep", "fast"}) {
			t.Errorf("%s: %v", band, got)
		}
	}
}

func TestAnEmptyRouteListIsRejected(t *testing.T) {
	_, err := Parse([]byte("routes:\n  reviewer: []\n"))
	if err == nil || !strings.Contains(err.Error(), "routes.reviewer.small has no candidates") {
		t.Fatalf("got %v", err)
	}
}

func TestDefaultRoutesServeOnlyKnownRolesByAccess(t *testing.T) {
	r, err := Parse([]byte("routes:\n  default: [deep]\n  default_read: [review]\n  dba: [fast]\n"))
	if err != nil {
		t.Fatal(err)
	}
	before := r.Generation()
	r.KnowRoles(map[string]bool{"writerish": false, "readerish": true, "dba": false, "default": false})
	want := map[string]string{"writerish": "deep", "readerish": "review", "dba": "fast"}
	for role, profile := range want {
		bands, ok := r.RouteFor(role)
		if !ok || !slices.Equal(bands["normal"], []string{profile}) {
			t.Errorf("%s: %v, want %s", role, bands, profile)
		}
	}
	for _, name := range []string{"default", "default_read", "typo"} {
		if _, ok := r.RouteFor(name); ok {
			t.Errorf("%s must not be launchable", name)
		}
	}
	if got := r.Generation(); got != before {
		t.Errorf("generation moved from %s to %s", before, got)
	}
}

func TestEveryDefaultRouteFallsBackToCodex(t *testing.T) {
	r, err := Defaults()
	if err != nil {
		t.Fatal(err)
	}
	for role, bands := range r.Routes {
		for band, list := range bands {
			first, last := r.Profiles[list[0]], r.Profiles[list[len(list)-1]]
			if first.Provider != "claude" || last.Provider != "codex" {
				t.Errorf("%s %s: %v must start on claude and end on codex", role, band, list)
			}
			if role != "explorer" && first.Access != last.Access {
				t.Errorf("%s %s: fallback changes access from %s to %s", role, band, first.Access, last.Access)
			}
		}
	}
}

func TestOnlyCodexMayLeaveTheModelOpen(t *testing.T) {
	if _, err := Parse([]byte("profiles:\n  x: {provider: codex, access: read_only}\n")); err != nil {
		t.Error(err)
	}
	if _, err := Parse([]byte("profiles:\n  x: {provider: claude, access: read_only}\n")); err == nil {
		t.Error("claude without a model accepted")
	}
}

func TestRouteKeepsToTheNamedProvider(t *testing.T) {
	r, err := Defaults()
	if err != nil {
		t.Fatal(err)
	}
	p := r.Providers["codex"]
	p.OptIn = true
	r.Providers["codex"] = p
	ex, err := r.Route(RouteInput{Role: "implementer", Provider: "codex", Weekly: map[string]int{"codex": 49}, Quota: map[string]int{"codex": 49}})
	if err != nil || ex.Chosen != "codex" || len(ex.Candidates) != 1 {
		t.Fatalf("naming a provider consents to it and drops the others: %v\n%s", err, ex.String())
	}
	if !strings.Contains(ex.Candidates[0].Warning, "weekly quota 49%") || !strings.Contains(ex.String(), "weekly quota 49%") {
		t.Errorf("no warning near the limit:\n%s", ex.String())
	}
	ex, _ = r.Route(RouteInput{Role: "implementer", Provider: "codex", Weekly: map[string]int{"codex": 48}, Quota: map[string]int{"codex": 48}})
	if ex.Candidates[0].Warning != "" {
		t.Errorf("warned below the line: %q", ex.Candidates[0].Warning)
	}
	for _, c := range []struct{ name, want string }{{"nope", `unknown provider "nope"`}, {"gemini", `provider "gemini" is disabled`}} {
		if _, err := r.Route(RouteInput{Role: "implementer", Provider: c.name}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	r.Routes["implementer"] = map[string][]string{"small": {"balanced"}}
	if _, err := r.Route(RouteInput{Role: "implementer", Provider: "codex"}); err == nil || !strings.Contains(err.Error(), "acp config set routes.implementer") {
		t.Errorf("a route without that provider: %v", err)
	}
}
