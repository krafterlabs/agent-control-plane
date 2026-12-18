package usage

import (
	"acp/internal/constants"
	"acp/internal/types"
)

func Cost(u types.UsageSplit, p types.UsagePrice) float64 {
	sum := float64(u.Input)*p.Input + float64(u.Output)*p.Output +
		float64(u.CacheWrite)*p.CacheWrite + float64(u.CacheRead)*p.CacheRead
	return sum / constants.USAGE_PRICE_UNIT
}

func Priced(u types.UsageSplit, p types.UsagePrice) (float64, bool) {
	covered := (u.Input == 0 || p.Input > 0) &&
		(u.Output == 0 || p.Output > 0) &&
		(u.CacheWrite == 0 || p.CacheWrite > 0) &&
		(u.CacheRead == 0 || p.CacheRead > 0)
	if !covered || (p == types.UsagePrice{}) {
		return 0, false
	}
	return Cost(u, p), true
}
