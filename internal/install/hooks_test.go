package install

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"acp/internal/constants"
)

func TestClaudeTurnHooksAreInstalledFromDocumentedEvents(t *testing.T) {
	got := AssetHookSet("claude")
	want := map[string]string{
		"SessionStart":      constants.HOOK_EVENT_SESSION_START,
		"UserPromptSubmit":  constants.HOOK_TURN_START,
		"Stop":              constants.HOOK_TURN_END,
		"PermissionRequest": constants.HOOK_NEEDS_INPUT,
		"PostToolUse":       constants.HOOK_TOOL_DONE,
		"SubagentStart":     "subagent-start",
		"SubagentStop":      "subagent-stop",
	}
	if len(got) != len(want) {
		t.Fatalf("claude hooks %v", got)
	}
	for ev, kind := range want {
		cmd := installedHookPrefix + "claude " + kind
		if _, turn := constants.HOOK_ACTIVITY[kind]; turn || kind == constants.HOOK_EVENT_SESSION_START {
			cmd += hookNeverBlocks
		}
		if got[ev] != cmd {
			t.Errorf("%s -> %q", ev, got[ev])
		}
	}
	for p, events := range map[string]int{"cursor": 2, "codex": 3} {
		if n := len(AssetHookSet(p)); n != events {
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

func TestMergeHooksReplacesEveryFormOfAnACPHookInPlace(t *testing.T) {
	want := map[string]string{"SubagentStart": installedHookPrefix + "claude subagent-start"}
	cases := map[string]string{
		"mixed group":    `{"hooks":{"SubagentStart":[{"hooks":[{"type":"command","command":"echo mine"},{"type":"command","command":"\"$HOME/.local/bin/acp\" hook claude subagent-start"}]}]}}`,
		"absolute path":  `{"hooks":{"SubagentStart":[{"hooks":[{"type":"command","command":"/Users/someone/.local/bin/acp hook claude subagent-start"}]}]}}`,
		"tilde path":     `{"hooks":{"SubagentStart":[{"hooks":[{"type":"command","command":"~/.local/bin/acp hook claude subagent-start"}]}]}}`,
		"quoted path":    `{"hooks":{"SubagentStart":[{"hooks":[{"type":"command","command":"\"/opt/bin/acp\" hook claude subagent-start || true"}]}]}}`,
		"repeated entry": `{"hooks":{"SubagentStart":[{"hooks":[{"type":"command","command":"acp hook claude subagent-start"}]},{"hooks":[{"type":"command","command":"acp hook claude subagent-start"}]}]}}`,
	}
	for name, existing := range cases {
		t.Run(name, func(t *testing.T) {
			once, err := mergeHooks(".claude/settings.json", []byte(existing), want)
			if err != nil {
				t.Fatal(err)
			}
			if n := strings.Count(string(once), "hook claude subagent-start"); n != 1 {
				t.Fatalf("want one acp hook, got %d:\n%s", n, once)
			}
			if strings.Contains(existing, "echo mine") && !strings.Contains(string(once), "echo mine") {
				t.Fatalf("the user's own command was lost:\n%s", once)
			}
			twice, err := mergeHooks(".claude/settings.json", once, want)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(once, twice) {
				t.Fatalf("second merge changed the file:\n%s\n---\n%s", once, twice)
			}
		})
	}
}

func TestIsACPCommandLeavesOtherToolsAlone(t *testing.T) {
	for _, c := range []string{"other-tool hook claude", "echo acp hook", "/usr/bin/acpx hook claude", "node acp.js hook"} {
		if isACPCommand(c) {
			t.Errorf("%q was taken for an acp hook", c)
		}
	}
}
