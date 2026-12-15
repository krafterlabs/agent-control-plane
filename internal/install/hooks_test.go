package install

import (
	"testing"

	"acp/internal/constants"
)

func TestClaudeTurnHooksAreInstalledFromDocumentedEvents(t *testing.T) {
	got := AssetHookSet("claude")
	want := map[string]string{
		"UserPromptSubmit":  constants.HOOK_TURN_START,
		"Stop":              constants.HOOK_TURN_END,
		"PermissionRequest": constants.HOOK_NEEDS_INPUT,
		"SubagentStart":     "subagent-start",
		"SubagentStop":      "subagent-stop",
	}
	if len(got) != len(want) {
		t.Fatalf("claude hooks %v", got)
	}
	for ev, kind := range want {
		if got[ev] != installedHookPrefix+"claude "+kind {
			t.Errorf("%s -> %q", ev, got[ev])
		}
	}
	for _, p := range []string{"cursor", "codex"} {
		if n := len(AssetHookSet(p)); n != 2 {
			t.Errorf("%s has %d hooks; turn hooks for it are unverified and must not be installed", p, n)
		}
	}
}
