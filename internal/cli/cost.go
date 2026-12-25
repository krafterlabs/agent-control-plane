package cli

import (
	"fmt"
	"path/filepath"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/task"
	"acp/internal/types"
	"acp/internal/usage"
)

func ticketCosts(a *app.App, getenv func(string) string, ts []task.Ticket) map[string]types.TicketCost {
	dir := getenv(constants.ENV_CLAUDE_CONFIG_DIR)
	if dir == "" {
		dir = filepath.Join(getenv(constants.ENV_HOME), ".claude")
	}
	var ids []string
	for _, t := range ts {
		if a.Rules.Providers[t.Provider].Adapter == "claude" {
			ids = append(ids, t.ID)
		}
	}
	models := map[string]map[string]types.UsageSplit{}
	if filepath.IsAbs(dir) && len(ids) > 0 {
		models = usage.TicketModels(dir, filepath.Join(a.Paths.State, constants.USAGE_CACHE_FILE), ids)
	}
	out := map[string]types.TicketCost{}
	for _, t := range ts {
		out[t.ID] = usage.TicketCost(models[t.ID], a.Rules.Pricing)
	}
	return out
}

func addCost(row map[string]any, c types.TicketCost) map[string]any {
	row["tokens"], row["cost"], row["source"] = c.Tokens, c.Cost, c.Source
	return row
}

func costWord(c types.TicketCost) string {
	switch {
	case c.Tokens == nil:
		return constants.COST_UNKNOWN
	case c.Cost != nil:
		return fmt.Sprintf("~%.2f", *c.Cost)
	}
	return tokenWord(c.Tokens.Input + c.Tokens.Output + c.Tokens.CacheWrite + c.Tokens.CacheRead)
}

func tokenWord(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM tok", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.1fk tok", float64(n)/1_000)
	}
	return fmt.Sprintf("%d tok", n)
}
