package utils

import (
	"slices"
	"testing"

	"acp/internal/constants"
)

func TestChildEnvDropsTheWorkerNamesOnly(t *testing.T) {
	for _, name := range []string{constants.ENV_ACP_TICKET, constants.ENV_ACP_ROLE, constants.ENV_ACP_ATTEMPT, constants.ENV_ACP_BRIEF_FILE} {
		t.Setenv(name, "x")
	}
	t.Setenv("ACP_KEPT", "y")
	env := ChildEnv()
	if !slices.Contains(env, "ACP_KEPT=y") {
		t.Fatal("an unrelated variable was dropped")
	}
	for _, name := range []string{constants.ENV_ACP_TICKET, constants.ENV_ACP_ROLE, constants.ENV_ACP_ATTEMPT, constants.ENV_ACP_BRIEF_FILE} {
		if slices.Contains(env, name+"=x") {
			t.Errorf("%s reaches a child", name)
		}
	}
}
