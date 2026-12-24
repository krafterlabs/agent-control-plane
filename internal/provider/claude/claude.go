package claude

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

var RequiredFlags = []string{"--model", "--effort", "--permission-mode", "--append-system-prompt", "--allowedTools", "--disallowedTools", "--session-id", "--resume"}

func Argv(s Spec, briefFile string) ([]string, error) {
	if s.Model == "" {
		return nil, fmt.Errorf("claude: model is required")
	}
	mode := ""
	var deny []string
	switch s.Access {
	case "read_only":
		mode = "default"
		deny = []string{"--disallowedTools", "Edit", "Write", "NotebookEdit"}
	case "scoped_write":
		mode = "acceptEdits"
	default:
		return nil, fmt.Errorf("claude: unsupported access %q", s.Access)
	}
	a := []string{"claude", "--model", s.Model}
	switch {
	case s.Session == "":
	case s.Resume:
		a = append(a, "--resume", s.Session)
	default:
		a = append(a, "--session-id", s.Session)
	}
	switch s.Effort {
	case "":
	case "low", "medium", "high":
		a = append(a, "--effort", s.Effort)
	default:
		return nil, fmt.Errorf("claude: unsupported effort %q", s.Effort)
	}

	a = append(a, "--allowedTools")
	a = append(a, workerRules...)
	if rule := readRule(briefFile); rule != "" {
		a = append(a, rule)
	}
	a = append(a, deny...)
	a = append(a, "--permission-mode", mode, "--append-system-prompt", s.Primer, "--", s.Prompt)
	return a, nil
}

func HasSession(configDir, id string) bool {
	found, _ := filepath.Glob(filepath.Join(configDir, "projects", "*", id+".jsonl"))
	return len(found) > 0
}

func readRule(path string) string {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" || !utf8.ValidString(path) {
		return ""
	}
	unsafe := func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune(BRIEF_RULE_UNSAFE_CHARS, r)
	}
	if strings.IndexFunc(path, unsafe) >= 0 {
		return ""
	}
	return "Read(/" + path + ")"
}
