package claude

import "fmt"

var RequiredFlags = []string{"--model", "--effort", "--permission-mode", "--append-system-prompt", "--allowedTools"}

func Argv(s Spec) ([]string, error) {
	if s.Model == "" {
		return nil, fmt.Errorf("claude: model is required")
	}
	mode := ""
	switch s.Access {
	case "read_only":
		mode = "plan"
	case "scoped_write":
		mode = "acceptEdits"
	default:
		return nil, fmt.Errorf("claude: unsupported access %q", s.Access)
	}
	a := []string{"claude", "--model", s.Model}
	switch s.Effort {
	case "":
	case "low", "medium", "high":
		a = append(a, "--effort", s.Effort)
	default:
		return nil, fmt.Errorf("claude: unsupported effort %q", s.Effort)
	}

	a = append(a, "--allowedTools", "Bash(acp *)", "--permission-mode", mode, "--append-system-prompt", s.Primer, "--", s.Prompt)
	return a, nil
}
