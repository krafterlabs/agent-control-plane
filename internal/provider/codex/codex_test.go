package codex

import (
	"slices"
	"testing"
)

func TestArgv(t *testing.T) {
	for name, tc := range map[string]struct {
		spec Spec
		want []string
	}{
		"write": {Spec{Access: "scoped_write", Primer: "primer", Prompt: "read /b"},
			[]string{"codex", "--no-daemon", "--sandbox", "workspace-write", "--ask-for-approval", "on-request", "--", "primer\n\nread /b"}},
		"read with model and effort": {Spec{Model: "m", Effort: "high", Access: "read_only", Primer: "primer", Prompt: "-p"},
			[]string{"codex", "--no-daemon", "--model", "m", "--config", `model_reasoning_effort="high"`, "--sandbox", "read-only", "--ask-for-approval", "on-request", "--", "primer\n\n-p"}},
		"resume": {Spec{Access: "scoped_write", Primer: "primer", Prompt: "read /b", Session: "s", Resume: true},
			[]string{"codex", "resume", "--no-daemon", "--sandbox", "workspace-write", "--ask-for-approval", "on-request", "--", "s", "primer\n\nread /b"}},
	} {
		got, err := Argv(tc.spec)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q %v", name, got, err)
		}
	}
	for name, bad := range map[string]Spec{"access": {Access: "all"}, "effort": {Access: "read_only", Effort: "max"}} {
		if _, err := Argv(bad); err == nil {
			t.Errorf("bad %s accepted", name)
		}
	}
}
