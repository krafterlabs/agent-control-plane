package tui

import (
	"strings"
	"testing"
	"time"

	"acp/internal/types"
)

func withActivity() Snapshot {
	s := sample()
	s.Tickets[0].Activity = types.Activity{State: "waiting_input", Source: "pane", Heuristic: true}
	s.Tickets[1].Activity = types.Activity{State: "idle", Source: "hook", Since: t0.Add(-90 * time.Second)}
	return s
}

func TestAgentsRowsShowActivityAndMarkHeuristics(t *testing.T) {
	m, _, _ := newModel(t, withActivity(), Theme{NoColor: true}, 140, 40)
	out := m.Render()
	for _, want := range []string{"~input", "idle"} {
		if !strings.Contains(out, want) {
			t.Fatalf("agents pane lacks %q:\n%s", want, out)
		}
	}
	if strings.ContainsRune(out, '\x1b') {
		t.Fatal("NO_COLOR frame with activity has escapes")
	}
}

func TestActivityWordsAreColoredByMeaning(t *testing.T) {
	m, _, _ := newModel(t, withActivity(), Theme{Dark: true}, 140, 40)
	out := m.Render()
	if c := sgr(out, "~input"); c == "" || c != sgr(out, "HOLD") {
		t.Errorf("waiting for input must share the hold color: %q vs %q", c, sgr(out, "HOLD"))
	}
}

func TestDetailNamesTheActivitySource(t *testing.T) {
	m, _, _ := newModel(t, withActivity(), Theme{NoColor: true}, 140, 40)
	text := m.tabText(m.snap.Tickets[0])
	if !strings.Contains(text, "Activity") || !strings.Contains(text, "waiting_input") || !strings.Contains(text, "heuristic") {
		t.Fatalf("detail:\n%s", text)
	}
	text = m.tabText(m.snap.Tickets[1])
	if !strings.Contains(text, "idle") || !strings.Contains(text, "provider hook") || strings.Contains(text, "heuristic") {
		t.Fatalf("detail:\n%s", text)
	}
}

func TestActivityTextIsSanitized(t *testing.T) {
	s := sample()
	s.Tickets[1].Activity = types.Activity{State: "idle\x1b[2J", Source: "hook\x07"}
	got := cleanSnapshot(s).Tickets[1].Activity
	if strings.ContainsAny(got.State+got.Source, "\x1b\x07") {
		t.Fatalf("%q %q", got.State, got.Source)
	}
}

func TestFramesWithoutActivityAreUnchanged(t *testing.T) {
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 140, 40)
	if strings.Contains(m.Render(), "~") {
		t.Fatal("a frame without activity readings shows a heuristic mark")
	}
}

func TestNarrowAgentsPaneKeepsNamesOverActivity(t *testing.T) {
	m, _, _ := newModel(t, withActivity(), Theme{NoColor: true}, 100, 28)
	out := m.Render()
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "Update do") && strings.Contains(l, "idle") {
			t.Fatalf("a 36 column agents pane must keep the task name:\n%s", out)
		}
	}
}
