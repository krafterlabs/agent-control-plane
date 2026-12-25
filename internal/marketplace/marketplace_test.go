package marketplace

import (
	"bytes"
	"context"
	"os/exec"
	"testing"

	"acp/internal/constants"
)

func TestApplyRunsNothingWhenSkippedScratchOrWithoutClaude(t *testing.T) {
	oldExec, oldLook := Exec, LookPath
	t.Cleanup(func() { Exec, LookPath = oldExec, oldLook })
	Exec = func(context.Context, []string) (int, string, string, error) {
		t.Fatal("claude was run")
		return 0, "", "", nil
	}
	LookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	env := func(string) string { return "" }
	var warnings bytes.Buffer
	for _, tc := range []struct{ skipped, scratch bool }{{true, false}, {false, true}, {false, false}} {
		if st := Apply(context.Background(), &warnings, env, tc.skipped, tc.scratch); len(st.Installed) != 0 {
			t.Fatalf("%+v installed %v", tc, st.Installed)
		}
	}
	if warnings.Len() == 0 {
		t.Fatal("a missing claude was not reported")
	}
}

func TestApplyReportsOnlyThePluginsThatInstalled(t *testing.T) {
	oldExec, oldLook := Exec, LookPath
	t.Cleanup(func() { Exec, LookPath = oldExec, oldLook })
	LookPath = func(string) (string, error) { return constants.CLAUDE_BIN, nil }
	failed := PluginRef(constants.MARKETPLACE_PLUGINS[0])
	Exec = func(_ context.Context, argv []string) (int, string, string, error) {
		if argv[len(argv)-1] == failed {
			return 1, "", "", nil
		}
		return 0, "", "", nil
	}
	var warnings bytes.Buffer
	st := Apply(context.Background(), &warnings, func(string) string { return "" }, false, false)
	if Installed(st, constants.MARKETPLACE_PLUGINS[0]) || len(st.Installed) != len(constants.MARKETPLACE_PLUGINS)-1 || len(st.Warnings) != 1 {
		t.Fatalf("%+v", st)
	}
}
