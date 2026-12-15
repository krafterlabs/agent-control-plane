package install

import (
	"os"
	"os/exec"
	"path/filepath"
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
		cmd := installedHookPrefix + "claude " + kind
		if _, turn := constants.HOOK_ACTIVITY[kind]; turn {
			cmd += hookNeverBlocks
		}
		if got[ev] != cmd {
			t.Errorf("%s -> %q", ev, got[ev])
		}
	}
	for _, p := range []string{"cursor", "codex"} {
		if n := len(AssetHookSet(p)); n != 2 {
			t.Errorf("%s has %d hooks; turn hooks for it are unverified and must not be installed", p, n)
		}
	}
}

func TestTurnHooksCannotBlockASessionEvenWithAnOldBinary(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, ".local", "bin"), 0o755)
	os.WriteFile(filepath.Join(home, ".local", "bin", "acp"), []byte("#!/bin/sh\necho unknown hook event >&2\nexit 2\n"), 0o755)
	for ev, cmd := range AssetHookSet("claude") {
		if ev == "SubagentStart" || ev == "SubagentStop" {
			continue
		}
		c := exec.Command("sh", "-c", cmd)
		c.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin"}
		out, err := c.CombinedOutput()
		if err != nil {
			t.Errorf("%s: an acp that exits 2 (blocking in Claude) leaked through: %v %s", ev, err, out)
		}
	}
}
