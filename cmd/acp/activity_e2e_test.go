package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const ACTIVITY_RULESET = `version: 1
providers:
  hooked:
    adapter: generic
    max_sessions: 2
    command: ["sh", "-c", "$ACP_BIN hook claude turn-start </dev/null; $ACP_BIN hook claude turn-end </dev/null; sleep 60"]
  dialog:
    adapter: claude
    max_sessions: 2
    command: ["sh", "-c", "printf ' Select login method:\\n\\n \\342\\235\\257 1. Claude account\\n   2. Console\\n'; sleep 60"]
profiles:
  hooked: {provider: hooked, model: any, access: scoped_write}
  dialog: {provider: dialog, model: any, access: scoped_write}
routes:
  implementer:
    small: [hooked]
    normal: [hooked]
    complex: [hooked]
  reviewer:
    small: [dialog]
    normal: [dialog]
    complex: [dialog]
`

type activityState struct {
	Tickets []struct {
		ID, Role string
		Activity *struct {
			State     string
			Source    string
			Heuristic bool
		}
	}
}

func TestActivityFromHooksAndPaneThroughTmux(t *testing.T) {
	r := newRig(t)
	os.WriteFile(filepath.Join(r.home, "config", "config.yml"), []byte(ACTIVITY_RULESET), 0o644)
	res := r.agent(`"$ACP_BIN" role orchestrator`,
		`"$ACP_BIN" launch implementer --text x --paths 'a/**' --json`,
		`"$ACP_BIN" launch reviewer --text y --read-only --json`)
	for _, out := range res[1:] {
		if !strings.HasPrefix(out, "0") || !strings.Contains(out, `"state": "running"`) {
			t.Fatalf("launch: %s", out)
		}
	}
	var st activityState
	want := map[string]string{"implementer": "idle/hook/false", "reviewer": "waiting_input/pane/true"}
	got := map[string]string{}
	for i := 0; i < 50; i++ {
		out, _ := r.sh(`"$ACP_BIN" state --json`)
		if err := json.Unmarshal([]byte(out), &st); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		for _, tk := range st.Tickets {
			if a := tk.Activity; a != nil {
				got[tk.Role] = a.State + "/" + a.Source + "/" + map[bool]string{true: "true", false: "false"}[a.Heuristic]
			}
		}
		if got["implementer"] == want["implementer"] && got["reviewer"] == want["reviewer"] {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("activity %v, want %v", got, want)
}
