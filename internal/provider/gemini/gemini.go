package gemini

import "fmt"

var RequiredFlags = []string{"--model", "--approval-mode", "--prompt-interactive"}

func Argv(s Spec) ([]string, error) {
	if s.Model == "" {
		return nil, fmt.Errorf("gemini: model is required")
	}
	if s.Effort != "" {
		return nil, fmt.Errorf("gemini: effort %q is not mapped", s.Effort)
	}
	mode := ""
	switch s.Access {
	case "read_only":
		mode = "default"
	case "scoped_write":
		mode = "auto_edit"
	default:
		return nil, fmt.Errorf("gemini: unsupported access %q", s.Access)
	}
	return []string{"gemini", "--model", s.Model, "--approval-mode", mode, "--prompt-interactive", s.Primer + "\n\n" + s.Prompt}, nil
}
