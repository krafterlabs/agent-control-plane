package cli

import (
	"bufio"
	"fmt"
	"strings"

	"acp/internal/app"
	"acp/internal/config"
	"acp/internal/constants"
)

var setupAskTTY = func(io IO) bool {
	return isInputTerminal(io.In) && isTerminal(io.Out)
}

func setupAskOnce(io IO) {
	if !setupAskTTY(io) {
		return
	}
	paths, err := app.ResolvePaths(io.Getenv)
	if err != nil {
		return
	}
	rules, err := config.Load(paths.Config)
	if err != nil {
		return
	}
	in := bufio.NewReader(io.In)
	ask := func(question, key, yes, no string) {
		fmt.Fprint(io.Out, question)
		line, _ := in.ReadString('\n')
		answer := yes
		if a := strings.ToLower(strings.TrimSpace(line)); a == "n" || a == "no" {
			answer = no
		}
		if _, err := configSet(io, paths.Config, key, answer); err != nil {
			fmt.Fprintf(io.Err, "acp setup: %v\n", err)
		}
	}
	if rules.KeepAwake == constants.KEEP_AWAKE_ASK {
		ask(constants.POWER_KEEP_AWAKE_ASK, constants.CONFIG_KEY_KEEP_AWAKE, constants.KEEP_AWAKE_YES, constants.KEEP_AWAKE_NO)
	}
	if rules.DefaultRole == constants.DEFAULT_ROLE_ASK {
		ask(constants.DEFAULT_ROLE_QUESTION, constants.CONFIG_KEY_DEFAULT_ROLE, constants.SESSION_ROLE_ORCHESTRATOR, constants.DEFAULT_ROLE_NONE)
	}
}
