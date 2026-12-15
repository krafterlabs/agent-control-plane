package generic

import (
	"acp/internal/config"
	"acp/internal/task"
)

func Argv(rules *config.Ruleset) func(task.Ticket) []string {
	return func(t task.Ticket) []string {
		p, ok := rules.Providers[t.Provider]
		if !ok {
			return nil
		}
		return append([]string(nil), p.Command...)
	}
}
