package cli

import (
	"strings"
	"testing"

	"acp/internal/constants"
	"acp/internal/types"
)

func TestNoColorEmitsNoEscapes(t *testing.T) {
	th := types.Theme{NoColor: true}
	for state := range constants.STATE_LABELS {
		if got := stateWord(th, state, 6); strings.Contains(got, "\x1b") {
			t.Fatalf("%s: %q", state, got)
		}
	}
}

func TestColorCodingDistinguishesMeaning(t *testing.T) {
	for _, dark := range []bool{true, false} {
		th := types.Theme{Dark: dark}
		seen := map[string]string{}
		for _, state := range []string{"running", "closed", "queued", "reported", "blocked", "failed", "dropped", "stale"} {
			word := stateWord(th, state, 0)
			code, label, _ := strings.Cut(strings.TrimSuffix(word, "\x1b[m"), "m")
			if label != constants.STATE_LABELS[state].Word {
				t.Fatalf("%s: word missing from %q", state, word)
			}
			if other, ok := seen[code]; ok {
				t.Fatalf("%s and %s share a color (dark=%v)", state, other, dark)
			}
			seen[code] = state
		}
	}
}

func TestSeverityBands(t *testing.T) {
	cases := []struct {
		percent, ceiling int
		want             string
	}{
		{62, 90, constants.COLOR_RUN},
		{63, 90, constants.COLOR_WAIT},
		{90, 90, constants.COLOR_FAIL},
		{69, 0, constants.COLOR_RUN},
		{100, 0, constants.COLOR_WAIT},
	}
	for _, c := range cases {
		if got := severity(c.percent, c.ceiling); got != c.want {
			t.Errorf("severity(%d, %d) = %s, want %s", c.percent, c.ceiling, got, c.want)
		}
	}
}
