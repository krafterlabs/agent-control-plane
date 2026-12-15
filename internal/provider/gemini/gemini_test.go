package gemini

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
		{"read only", Spec{Model: "g", Access: "read_only", Primer: "P", Prompt: "Q"},
			[]string{"gemini", "--model", "g", "--approval-mode", "default", "--prompt-interactive", "P\n\nQ"}, ""},
		{"write", Spec{Model: "g", Access: "scoped_write", Primer: "P", Prompt: "Q"},
			[]string{"gemini", "--model", "g", "--approval-mode", "auto_edit", "--prompt-interactive", "P\n\nQ"}, ""},
		{"missing model", Spec{Access: "read_only"}, nil, "model is required"},
		{"effort unmapped", Spec{Model: "g", Access: "read_only", Effort: "high"}, nil, "not mapped"},
		{"bad access", Spec{Model: "g", Access: "root"}, nil, "unsupported access"},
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

func TestRequiredFlagsAreUsed(t *testing.T) {
	got, _ := Argv(Spec{Model: "g", Access: "read_only"})
	joined := " " + strings.Join(got, " ") + " "
	for _, f := range RequiredFlags {
		if !strings.Contains(joined, " "+f+" ") {
			t.Errorf("argv lacks required flag %s: %q", f, got)
		}
	}
}
