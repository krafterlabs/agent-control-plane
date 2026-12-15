package cli

import (
	"context"
	"fmt"
	"strings"
)

func cmdCompletion(_ context.Context, args []string, io IO) (int, error) {
	fs := newFlags("completion", io)
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() != 1 {
		return ExitUsage, usageError{"usage: acp completion bash|zsh|fish"}
	}
	var cmds []string
	for _, e := range commandTable {
		if e.Group != "" {
			cmds = append(cmds, e.Name)
		}
	}
	list := strings.Join(cmds, " ")
	switch fs.Arg(0) {
	case "bash":
		fmt.Fprintf(io.Out, "_acp_complete() {\n  local cur=${COMP_WORDS[COMP_CWORD]}\n  if [ \"$COMP_CWORD\" -eq 1 ]; then\n    COMPREPLY=($(compgen -W \"%s\" -- \"$cur\"))\n  fi\n}\ncomplete -F _acp_complete acp\n", list)
	case "zsh":
		fmt.Fprintf(io.Out, "#compdef acp\n_acp() {\n  local -a cmds\n  cmds=(%s)\n  _arguments '1:command:($cmds)'\n}\ncompdef _acp acp\n", list)
	case "fish":
		fmt.Fprintln(io.Out, "complete -c acp -f")
		for _, e := range commandTable {
			if e.Group != "" {
				desc := strings.ReplaceAll(e.Desc, "'", "")
				fmt.Fprintf(io.Out, "complete -c acp -n '__fish_use_subcommand' -a '%s' -d '%s'\n", e.Name, desc)
			}
		}
	default:
		return ExitUsage, usageError{"usage: acp completion bash|zsh|fish"}
	}
	return ExitOK, nil
}
