package tui

import (
	"strings"
	"testing"
)

func TestGraphAndConfigViews(t *testing.T) {
	s := sample()
	s.Routes = []RouteEntry{{Role: "implementer", Band: "normal", Profiles: "balanced"}}
	s.Installed = []InstalledEntry{{Host: "all", Status: "generation 1", Version: "v0.4.0"}}
	s.Usage = []UsageEntry{{Provider: "claude", Percent: 40, Tokens: 2000, Known: true}}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 100, 28)

	drive(m, key("g"))
	gOut := m.Render()
	if !strings.Contains(gOut, "Graph 1/2") || !strings.Contains(gOut, "Verify release") {
		t.Fatalf("graph view mismatch:\n%s", gOut)
	}
	drive(m, key("]"))
	if gOut = m.Render(); !strings.Contains(gOut, "no orchestrator") || !strings.Contains(gOut, "Package build") {
		t.Fatalf("second graph mismatch:\n%s", gOut)
	}
	drive(m, key("c"))
	cOut := m.Render()
	if !strings.Contains(cOut, "Config") || !strings.Contains(cOut, "implementer") || !strings.Contains(cOut, "balanced") {
		t.Fatalf("config view mismatch:\n%s", cOut)
	}
	drive(m, key("esc"))
	if m.view != "" {
		t.Fatalf("esc did not return to main view: %q", m.view)
	}
}
