package claude

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestArgv(t *testing.T) {
	tests := []struct {
		name    string
		spec    Spec
		brief   string
		want    []string
		wantErr string
	}{
		{"write no effort", Spec{Model: "sonnet", Access: "scoped_write", Primer: "P", Prompt: "Q"}, "/home/u/.local/state/acp/briefs/T1.md",
			[]string{"claude", "--model", "sonnet", "--allowedTools", "Bash(acp role *)", "Bash(acp report *)", "Bash(acp status)", "Bash(acp status *)", "Bash(acp help *)", "Bash(acp doctor)", "Bash(acp doctor *)", "Read(//home/u/.local/state/acp/briefs/T1.md)", "--permission-mode", "acceptEdits", "--append-system-prompt", "P", "--", "Q"}, ""},
		{"read only high effort", Spec{Model: "opus", Effort: "high", Access: "read_only", Primer: "P", Prompt: "Q"}, "/b/T1.md",
			[]string{"claude", "--model", "opus", "--effort", "high", "--allowedTools", "Bash(acp role *)", "Bash(acp report *)", "Bash(acp status)", "Bash(acp status *)", "Bash(acp help *)", "Bash(acp doctor)", "Bash(acp doctor *)", "Read(//b/T1.md)", "--disallowedTools", "Edit", "Write", "NotebookEdit", "--permission-mode", "default", "--append-system-prompt", "P", "--", "Q"}, ""},
		{"read only no brief", Spec{Model: "m", Access: "read_only", Primer: "P", Prompt: "Q"}, "",
			[]string{"claude", "--model", "m", "--allowedTools", "Bash(acp role *)", "Bash(acp report *)", "Bash(acp status)", "Bash(acp status *)", "Bash(acp help *)", "Bash(acp doctor)", "Bash(acp doctor *)", "--disallowedTools", "Edit", "Write", "NotebookEdit", "--permission-mode", "default", "--append-system-prompt", "P", "--", "Q"}, ""},
		{"low effort", Spec{Model: "m", Effort: "low", Access: "scoped_write", Primer: "P", Prompt: "Q"}, "",
			[]string{"claude", "--model", "m", "--effort", "low", "--allowedTools", "Bash(acp role *)", "Bash(acp report *)", "Bash(acp status)", "Bash(acp status *)", "Bash(acp help *)", "Bash(acp doctor)", "Bash(acp doctor *)", "--permission-mode", "acceptEdits", "--append-system-prompt", "P", "--", "Q"}, ""},
		{"missing model", Spec{Access: "read_only"}, "", nil, "model is required"},
		{"bad access", Spec{Model: "m", Access: "root"}, "", nil, "unsupported access"},
		{"bad effort", Spec{Model: "m", Access: "read_only", Effort: "max"}, "", nil, "unsupported effort"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Argv(tc.spec, tc.brief)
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

func TestUnsafeBriefPathGetsNoReadRule(t *testing.T) {
	paths := []string{
		"b/T1.md", "/b/../etc/T1.md", "/b//T1.md", "/b/", "/",
		"/a b/T1.md", "/a\tb/T1.md", "/a\nb/T1.md", "/a b/T1.md", "/a\x7fb/T1.md", "/a\xffb/T1.md",
		"/a,b/T1.md", "/a(b/T1.md", "/a)b/T1.md", `/a\b/T1.md`,
		"/a*/T1.md", "/a?/T1.md", "/a[b/T1.md", "/a]b/T1.md", "/a{b/T1.md", "/a}b/T1.md",
	}
	for _, access := range []string{"read_only", "scoped_write"} {
		bare, err := Argv(Spec{Model: "m", Access: access, Primer: "P", Prompt: "Q"}, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range paths {
			got, err := Argv(Spec{Model: "m", Access: access, Primer: "P", Prompt: "Q"}, p)
			if err != nil || !reflect.DeepEqual(got, bare) {
				t.Errorf("%s %q must add nothing: %q err %v", access, p, got, err)
			}
		}
	}
}

func TestPromptAlwaysFollowsSeparator(t *testing.T) {
	hostile := "--dangerously-skip-permissions; $(rm -rf /)"
	got, err := Argv(Spec{Model: "m", Access: "read_only", Primer: "P", Prompt: hostile}, "/b/T1.md")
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
	sp := Spec{Model: "m", Effort: "low", Access: "read_only", Session: "abc"}
	got, _ := Argv(sp, "")
	sp.Resume = true
	resumed, _ := Argv(sp, "")
	joined := " " + strings.Join(append(got, resumed...), " ") + " "
	for _, f := range RequiredFlags {
		if !strings.Contains(joined, " "+f+" ") {
			t.Errorf("argv lacks required flag %s: %q", f, got)
		}
	}
}

func TestArgvNamesAndResumesTheSession(t *testing.T) {
	for resume, want := range map[bool]string{false: "claude --model m --session-id abc", true: "claude --model m --resume abc"} {
		a, err := Argv(Spec{Model: "m", Access: "read_only", Prompt: "p", Session: "abc", Resume: resume}, "")
		if err != nil || !strings.HasPrefix(strings.Join(a, " "), want) {
			t.Fatalf("resume %v: %v %v", resume, a, err)
		}
	}
}

func TestHasSession(t *testing.T) {
	dir := t.TempDir()
	if HasSession(dir, "abc") {
		t.Fatal("found a session in an empty folder")
	}
	p := filepath.Join(dir, "projects", "-repo")
	os.MkdirAll(p, 0o700)
	os.WriteFile(filepath.Join(p, "abc.jsonl"), nil, 0o600)
	if !HasSession(dir, "abc") {
		t.Fatal("missed the transcript")
	}
}
