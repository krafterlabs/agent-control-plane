package config

import (
	"strings"

	"acp/internal/types"
)

func (r *Ruleset) PriceFor(model string) (types.UsagePrice, bool) {
	if r == nil || len(r.Pricing) == 0 {
		return types.UsagePrice{}, false
	}
	model = strings.ToLower(model)
	if p, ok := r.Pricing[model]; ok {
		return p, true
	}
	var (
		best    types.UsagePrice
		bestLen int
		found   bool
	)
	for key, price := range r.Pricing {
		if !pricingPrefix(model, key) {
			continue
		}
		if len(key) > bestLen {
			bestLen = len(key)
			best = price
			found = true
		}
	}
	return best, found
}

func pricingPrefix(model, key string) bool {
	if len(model) < len(key) {
		return false
	}
	if !strings.HasPrefix(model, key) {
		return false
	}
	if len(model) == len(key) {
		return true
	}
	return model[len(key)] == '-'
}
