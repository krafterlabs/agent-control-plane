package cli

import (
	"context"
	"fmt"
	"runtime"
	"strings"

	"acp/internal/constants"
)

func cmdCompletion(_ context.Context, args []string, io IO) (int, error) {
	fs := newFlags("completion", io)
	printOnly := fs.Bool("print", false, "print the script instead of installing it")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() != 1 {
		return ExitUsage, usageError{constants.COMPLETION_USAGE}
	}
	shell := fs.Arg(0)
	script, ok := completionScript(shell)
	if !ok {
		return ExitUsage, usageError{constants.COMPLETION_USAGE}
	}
	if *printOnly || !completionTTY(io.Out) {
		fmt.Fprint(io.Out, script)
		return ExitOK, nil
	}
	if err := installCompletion(shell, script, runtime.GOOS, io.Getenv, io.Out); err != nil {
		return ExitError, err
	}
	return ExitOK, nil
}

func completionScript(shell string) (string, bool) {
	var cmds []string
	for _, e := range commandTable {
		if e.Group != "" {
			cmds = append(cmds, e.Name)
		}
	}
	list := strings.Join(cmds, " ")
	switch shell {
	case "bash":
		return fmt.Sprintf("_acp_complete() {\n  local cur=${COMP_WORDS[COMP_CWORD]}\n  if [ \"$COMP_CWORD\" -eq 1 ]; then\n    COMPREPLY=($(compgen -W \"%s\" -- \"$cur\"))\n  fi\n}\ncomplete -F _acp_complete acp\n", list), true
	case "zsh":
		return fmt.Sprintf("#compdef acp\n_acp() {\n  local -a cmds\n  cmds=(%s)\n  _arguments '1:command:($cmds)'\n}\ncompdef _acp acp\n", list), true
	case "fish":
		var b strings.Builder
		b.WriteString("complete -c acp -f\n")
		for _, e := range commandTable {
			if e.Group != "" {
				desc := strings.ReplaceAll(e.Desc, "'", "")
				fmt.Fprintf(&b, "complete -c acp -n '__fish_use_subcommand' -a '%s' -d '%s'\n", e.Name, desc)
			}
		}
		return b.String(), true
	}
	return "", false
}
