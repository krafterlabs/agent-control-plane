package cli

import (
	"strings"
	"testing"
)

func TestCompletionAndExtraPositionalRejection(t *testing.T) {
	h := newHarness(t)
	for _, c := range []struct{ sh, want string }{
		{"bash", "complete -o default -F _acp acp"},
		{"zsh", "#compdef acp"},
		{"fish", "complete -c acp -f"},
	} {
		code, out, errs := h.run("completion", c.sh)
		if code != ExitOK || errs != "" || !strings.Contains(out, c.want) || !strings.Contains(out, "acp __complete") {
			t.Fatalf("%s: %d %q %q", c.sh, code, out, errs)
		}
	}
	for _, args := range [][]string{
		{"completion"},
		{"completion", "tcsh"},
		{"tick", "extra"},
		{"doctor", "extra"},
		{"state", "extra"},
		{"version", "extra"},
		{"setup", "extra"},
		{"quota", "record", "custom", "10"},
	} {
		code, _, _ := h.run(args...)
		if code != ExitUsage {
			t.Fatalf("%v returned %d, want %d", args, code, ExitUsage)
		}
	}
}
