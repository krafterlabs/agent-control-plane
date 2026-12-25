package constants

const (
	COMPLETION_DIR            = "completions"
	COMPLETION_FILE_PREFIX    = "acp."
	COMPLETION_FILE_HEADER    = "# installed by acp completion; removed by uninstall.sh\n"
	COMPLETION_BLOCK_BEGIN    = "# >>> acp completion >>>"
	COMPLETION_BLOCK_END      = "# <<< acp completion <<<"
	COMPLETION_USAGE          = "usage: acp completion [--print] bash|zsh|fish"
	COMPLETION_HIDDEN_COMMAND = "__complete"
)

var CLI_ALIASES = map[string]string{"pick": "launch", "queue": "status", "--version": "version"}

var COMPLETION_TICKET_COMMANDS = map[string]bool{"status": true, "watch": true, "report": true, "close": true, "rework": true, "send": true, "stop": true, "pause": true, "resume": true, "priority": true, "handover": true}

var COMPLETION_WORDS = map[string][]string{
	"role":       {"worker", "orchestrator"},
	"config":     {"show", "path", "validate", "init", "set", "edit"},
	"roles":      {"list", "path", "show", "add", "edit", "remove", "restore"},
	"quota":      {"status"},
	"completion": {"bash", "zsh", "fish"},
}

var COMPLETION_SCRIPTS = map[string]string{
	"bash": `_acp() {
  local IFS=$'\n' c
  local -a cands
  cands=($(acp ` + COMPLETION_HIDDEN_COMMAND + ` "${COMP_WORDS[@]:1:COMP_CWORD}" 2>/dev/null))
  COMPREPLY=()
  for c in "${cands[@]}"; do COMPREPLY+=("$(printf '%q' "$c")"); done
}
complete -o default -F _acp acp
`,
	"zsh": `#compdef acp
_acp() {
  local -a cands
  cands=("${(@f)$(acp ` + COMPLETION_HIDDEN_COMMAND + ` "${(@)words[2,CURRENT]}" 2>/dev/null)}")
  (( ${#cands} )) && [[ -n ${cands[1]} ]] && compadd -- "${cands[@]}" || _files
}
if [[ ${zsh_eval_context[-1]} == loadautofunc ]]; then
  _acp "$@"
else
  (( ${+functions[compdef]} )) || { autoload -Uz compinit && compinit -i; }
  compdef _acp acp
fi
`,
	"fish": `complete -c acp -f -a '(acp ` + COMPLETION_HIDDEN_COMMAND + ` (commandline -opc)[2..-1] (commandline -ct))'
`,
}
