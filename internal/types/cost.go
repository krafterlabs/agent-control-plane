package types

type UsageSplit struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	CacheWrite int64 `json:"cache_write"`
	CacheRead  int64 `json:"cache_read"`
}

type UsagePrice struct {
	Input      float64 `json:"input" mapstructure:"input"`
	Output     float64 `json:"output" mapstructure:"output"`
	CacheWrite float64 `json:"cache_write" mapstructure:"cache_write"`
	CacheRead  float64 `json:"cache_read" mapstructure:"cache_read"`
}

type TicketCost struct {
	Tokens *UsageSplit `json:"tokens"`
	Cost   *float64    `json:"cost"`
	Source string      `json:"source"`
}

type UsageCacheEntry struct {
	Stamp  string                `json:"stamp"`
	Models map[string]UsageSplit `json:"models"`
}
