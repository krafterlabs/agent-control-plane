package constants

import "time"

const (
	QUOTA_POOL_FIVE_HOUR = "five_hour"
	QUOTA_POOL_SEVEN_DAY = "seven_day"
	QUOTA_ADAPTER_CLAUDE = "claude"
	QUOTA_REFRESH_AFTER  = time.Minute
)

var QUOTA_POOL_LABELS = map[string]string{
	QUOTA_POOL_FIVE_HOUR: "5h",
	QUOTA_POOL_SEVEN_DAY: "week",
}

const (
	QUOTA_ADAPTER_CODEX   = "codex"
	QUOTA_ADAPTER_GEMINI  = "gemini"
	QUOTA_ADAPTER_GROK    = "grok"
	QUOTA_COMMAND_EVERY   = 10 * time.Minute
	QUOTA_COMMAND_TIMEOUT = 20 * time.Second
	QUOTA_DASHBOARD_EVERY = time.Minute
	QUOTA_CODEX_FILES     = 5
)
