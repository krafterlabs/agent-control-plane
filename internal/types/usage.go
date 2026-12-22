package types

import "time"

type UsageReading struct {
	Provider string `json:"provider"`
	Source   string `json:"source"`
	Tokens   int64  `json:"tokens"`
	Percent  int    `json:"percent"`
	Known    bool   `json:"known"`
	Off      bool   `json:"off"`
}

type UsageClaudeTokens struct {
	Input         int64 `json:"input_tokens"`
	Output        int64 `json:"output_tokens"`
	CacheCreation int64 `json:"cache_creation_input_tokens"`
	CacheRead     int64 `json:"cache_read_input_tokens"`
}

type UsageGeminiMeta struct {
	Prompt     int64 `json:"promptTokenCount"`
	Candidates int64 `json:"candidatesTokenCount"`
	Total      int64 `json:"totalTokenCount"`
}

type UsageQuota struct {
	Pool    string
	Percent int
	At      time.Time
	Resets  time.Time
}

type UsageRollout struct {
	Path string
	Mod  time.Time
}
