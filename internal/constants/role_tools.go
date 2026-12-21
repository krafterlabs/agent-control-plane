package constants

const (
	ROLE_TOOL_EDIT  = "Edit"
	ROLE_TOOL_WRITE = "Write"
	ROLE_TOOL_BASH  = "Bash"
)

const ROLE_GEMINI_READ_ONLY_SHELL = "run_shell_command(acp)"

var ROLE_GEMINI_TOOLS = map[string]string{
	"Read":          "read_file",
	"Grep":          "grep_search",
	"Glob":          "glob",
	ROLE_TOOL_EDIT:  "replace",
	ROLE_TOOL_WRITE: "write_file",
	ROLE_TOOL_BASH:  "run_shell_command",
	"WebFetch":      "web_fetch",
	"WebSearch":     "google_web_search",
}

var (
	ROLE_DEFAULT_TOOLS      = []string{"Read", "Grep", "Glob", ROLE_TOOL_EDIT, ROLE_TOOL_WRITE, ROLE_TOOL_BASH}
	ROLE_DEFAULT_READ_TOOLS = []string{"Read", "Grep", "Glob", ROLE_TOOL_BASH}
)
