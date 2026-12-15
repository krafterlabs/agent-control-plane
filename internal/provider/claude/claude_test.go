package claude

import (
	"reflect"
	"strings"
	"testing"
)

func TestArgv(t *testing.T) {
	tests := []struct {
		name    string
		spec    Spec
		want    []string
		wantErr string
	}{
		{"write no effort", Spec{Model: "sonnet", Access: "scoped_write", Primer: "P", Prompt: "Q"},
			[]string{"claude", "--model", "sonnet", "--allowedTools", "Bash(acp *)", "--permission-mode", "acceptEdits", "--append-system-prompt", "P", "--", "Q"}, ""},
		{"read only high effort", Spec{Model: "opus", Effort: "high", Access: "read_only", Primer: "P", Prompt: "Q"},
			[]string{"claude", "--model", "opus", "--effort", "high", "--allowedTools", "Bash(acp *)", "--permission-mode", "plan", "--append-system-prompt", "P", "--", "Q"}, ""},
		{"low effort", Spec{Model: "m", Effort: "low", Access: "scoped_write", Primer: "P", Prompt: "Q"},
			[]string{"claude", "--model", "m", "--effort", "low", "--allowedTools", "Bash(acp *)", "--permission-mode", "acceptEdits", "--append-system-prompt", "P", "--", "Q"}, ""},
		{"missing model", Spec{Access: "read_only"}, nil, "model is required"},
		{"bad access", Spec{Model: "m", Access: "root"}, nil, "unsupported access"},
		{"bad effort", Spec{Model: "m", Access: "read_only", Effort: "max"}, nil, "unsupported effort"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Argv(tc.spec)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err %v want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q err %v", got, err)
			}
		})
	}
}

func TestPromptAlwaysFollowsSeparator(t *testing.T) {
	hostile := "--dangerously-skip-permissions; $(rm -rf /)"
	got, err := Argv(Spec{Model: "m", Access: "read_only", Primer: "P", Prompt: hostile})
	if err != nil {
		t.Fatal(err)
	}
	sep := -1
	for i, a := range got {
		if a == "--" {
			sep = i
		}
	}
	if sep < 0 || got[len(got)-1] != hostile || sep != len(got)-2 {
		t.Fatalf("prompt must be the single argument after --: %q", got)
	}
}

func TestRequiredFlagsAreUsed(t *testing.T) {
	got, _ := Argv(Spec{Model: "m", Effort: "low", Access: "read_only"})
	joined := " " + strings.Join(got, " ") + " "
	for _, f := range RequiredFlags {
		if !strings.Contains(joined, " "+f+" ") {
			t.Errorf("argv lacks required flag %s: %q", f, got)
		}
	}
}
