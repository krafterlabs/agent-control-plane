package provider

import (
	"acp/internal/provider/claude"
	"acp/internal/provider/codex"
	"acp/internal/provider/gemini"
)

var adapters = map[string]struct {
	Flags []string
	Argv  func(Spec, string) ([]string, error)
}{
	"claude": {claude.RequiredFlags, func(s Spec, briefFile string) ([]string, error) { return claude.Argv(s, briefFile) }},
	"codex":  {codex.RequiredFlags, func(s Spec, _ string) ([]string, error) { return codex.Argv(s) }},
	"gemini": {gemini.RequiredFlags, func(s Spec, _ string) ([]string, error) { return gemini.Argv(s) }},
}
