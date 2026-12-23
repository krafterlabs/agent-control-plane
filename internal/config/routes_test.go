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
