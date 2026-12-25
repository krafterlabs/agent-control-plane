package codex

import "fmt"

var RequiredFlags = []string{"--no-daemon", "--model", "--config", "--sandbox", "--ask-for-approval"}

func Argv(s Spec) ([]string, error) {
	sandbox := ""
	switch s.Access {
	case "read_only":
		sandbox = "read-only"
	case "scoped_write":
		sandbox = "workspace-write"
	default:
		return nil, fmt.Errorf("codex: unsupported access %q", s.Access)
	}
	a := []string{"codex"}
	if s.Resume {
		a = append(a, "resume")
	}
	a = append(a, "--no-daemon")
	if s.Model != "" {
		a = append(a, "--model", s.Model)
	}
	switch s.Effort {
	case "":
	case "low", "medium", "high":
		a = append(a, "--config", `model_reasoning_effort="`+s.Effort+`"`)
	default:
		return nil, fmt.Errorf("codex: unsupported effort %q", s.Effort)
	}
	a = append(a, "--sandbox", sandbox, "--ask-for-approval", "on-request", "--")
	if s.Resume {
		a = append(a, s.Session)
	}
	return append(a, s.Primer+"\n\n"+s.Prompt), nil
}
