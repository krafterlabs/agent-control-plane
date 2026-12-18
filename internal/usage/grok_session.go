package usage

import (
	"encoding/json"

	"acp/internal/types"
)

func GrokSession(out []byte) (types.UsageSplit, string, bool) {
	var sum types.UsageSplit
	var doc struct {
		Session *struct {
			InputTokens         int64  `json:"inputTokens"`
			OutputTokens        int64  `json:"outputTokens"`
			CachedReadTokens    int64  `json:"cachedReadTokens"`
			CacheCreationTokens int64  `json:"cacheCreationTokens"`
			PrimaryModelID      string `json:"primaryModelId"`
		} `json:"session"`
	}
	if json.Unmarshal(out, &doc) != nil || doc.Session == nil {
		return sum, "", false
	}
	s := doc.Session
	if s.InputTokens < 0 || s.OutputTokens < 0 || s.CachedReadTokens < 0 || s.CacheCreationTokens < 0 {
		return sum, "", false
	}
	if s.InputTokens == 0 && s.OutputTokens == 0 && s.CachedReadTokens == 0 && s.CacheCreationTokens == 0 {
		return sum, "", false
	}
	input := s.InputTokens - s.CachedReadTokens
	if input < 0 {
		input = 0
	}
	sum.Input = input
	sum.Output = s.OutputTokens
	sum.CacheWrite = s.CacheCreationTokens
	sum.CacheRead = s.CachedReadTokens
	return sum, s.PrimaryModelID, true
}
