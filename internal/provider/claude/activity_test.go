package claude

import (
	"os"
	"path/filepath"
	"testing"

	"acp/internal/constants"
)

func TestPaneHintFromCapturedScreens(t *testing.T) {
	tests := []struct {
		file string
		want string
	}{
		{"pane_onboarding_theme.txt", constants.ACTIVITY_WAITING_INPUT},
		{"pane_login_method.txt", constants.ACTIVITY_WAITING_INPUT},
		{"pane_external_imports.txt", constants.ACTIVITY_WAITING_INPUT},
		{"pane_synthetic_prose.txt", ""},
	}
	for _, tc := range tests {
		t.Run(tc.file, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(TESTDATA, tc.file))
			if err != nil {
				t.Fatal(err)
			}
			if got := PaneHint(string(b)); got != tc.want {
				t.Fatalf("PaneHint = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPaneHintNeverClaimsIdleOrWorking(t *testing.T) {
	for _, s := range []string{"", "❯ ", "✻ Thinking…", "> hello", "\n\n\n"} {
		if got := PaneHint(s); got != "" {
			t.Errorf("PaneHint(%q) = %q; idle and working are unverified and must stay unknown", s, got)
		}
	}
}

func TestPaneHintLooksOnlyAtTheBottomOfThePane(t *testing.T) {
	old := " ↑/↓ to navigate · enter to continue\n"
	for i := 0; i < 30; i++ {
		old += "worker output line\n"
	}
	if got := PaneHint(old); got != "" {
		t.Fatalf("a dialog that scrolled away still counted: %q", got)
	}
}

const TESTDATA = "../../../testdata/internal/provider/claude"

func TestPaneHintNeedsTheDialogFooterNotItsWords(t *testing.T) {
	for _, s := range []string{
		"press enter to confirm in the installer docs\nrunning go build ./...",
		"  the footer says enter to confirm · esc to disable\nrunning go test ./...",
		"enter to confirm your address\n",
	} {
		if got := PaneHint(s); got != "" {
			t.Errorf("PaneHint(%q) = %q; a worker printing these words is not waiting", s, got)
		}
	}
}
