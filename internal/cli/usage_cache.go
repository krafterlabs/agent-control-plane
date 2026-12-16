package cli

import (
	"os"
	"time"

	"acp/internal/config"
	"acp/internal/constants"
	"acp/internal/types"
	"acp/internal/usage"
)

func (c *usageCache) get(cfg config.UsageConfig, now time.Time) []types.UsageReading {
	if !cfg.Enabled {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.at.IsZero() && now.Sub(c.at) < constants.USAGE_REFRESH {
		return c.read
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	c.read = usage.Collect(home, cfg, now)
	c.at = now
	return c.read
}
