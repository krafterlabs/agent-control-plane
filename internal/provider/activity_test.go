package provider

import (
	"strings"
	"testing"

	"acp/internal/constants"
)

func TestPaneHintDispatchesByAdapterAndCleansText(t *testing.T) {
	dialog := "\x1b[1m ❯ 1.\x1b[0m Yes\x07\n   2. No\n"
	tests := []struct {
		name, adapter, text, want string
	}{
		{"claude dialog behind escapes", "claude", dialog, constants.ACTIVITY_WAITING_INPUT},
		{"osc title does not hide a dialog", "claude", "\x1b]0;title\x07 ↑/↓ to navigate · enter\n", constants.ACTIVITY_WAITING_INPUT},
		{"gemini is unverified", "gemini", dialog, ""},
		{"generic commands are unverified", "generic", dialog, ""},
		{"unknown adapters are unverified", "", dialog, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := PaneHint(tc.adapter, tc.text); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestCleanPaneStripsControlsAndCapsSize(t *testing.T) {
	big := strings.Repeat("x", 3*constants.ACTIVITY_PANE_MAX_BYTES) + "\nend\x1b[31m\x00"
	got := cleanPane(big)
	if len(got) > constants.ACTIVITY_PANE_MAX_BYTES {
		t.Fatalf("kept %d bytes", len(got))
	}
	if !strings.HasSuffix(got, "\nend") || strings.ContainsAny(got, "\x1b\x00") {
		t.Fatalf("tail %q", got[len(got)-8:])
	}
}

func TestOnlyVerifiedAdaptersAskForAPaneRead(t *testing.T) {
	for adapter, want := range map[string]bool{"claude": true, "gemini": false, "generic": false, "codex": false, "": false} {
		if got := HasPaneHint(adapter); got != want {
			t.Errorf("HasPaneHint(%q) = %v", adapter, got)
		}
	}
}
