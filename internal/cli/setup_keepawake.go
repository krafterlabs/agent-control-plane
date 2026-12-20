package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"

	"acp/internal/app"
	"acp/internal/config"
	"acp/internal/constants"
)

var setupAskTTY = func(io IO) bool {
	f, ok := io.In.(*os.File)
	return ok && term.IsTerminal(int(f.Fd())) && isTerminal(io.Out)
}

func setupAskKeepAwake(io IO) {
	if !setupAskTTY(io) {
		return
	}
	paths, err := app.ResolvePaths(io.Getenv)
	if err != nil {
		return
	}
	rules, err := config.Load(paths.Config)
	if err != nil || rules.KeepAwake != constants.KEEP_AWAKE_ASK {
		return
	}
	fmt.Fprint(io.Out, constants.POWER_KEEP_AWAKE_ASK)
	line, _ := bufio.NewReader(io.In).ReadString('\n')
	answer := constants.KEEP_AWAKE_YES
	if a := strings.ToLower(strings.TrimSpace(line)); a == "n" || a == "no" {
		answer = constants.KEEP_AWAKE_NO
	}
	if _, err := configSet(io, paths.Config, constants.CONFIG_KEY_KEEP_AWAKE, answer); err != nil {
		fmt.Fprintf(io.Err, "acp setup: %v\n", err)
	}
}
