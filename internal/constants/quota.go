package constants

import "time"

const (
	QUOTA_POOL_FIVE_HOUR = "five_hour"
	QUOTA_POOL_SEVEN_DAY = "seven_day"
	QUOTA_ADAPTER_CLAUDE = "claude"
	QUOTA_REFRESH_AFTER  = time.Minute
	QUOTA_SOURCE_TOOL    = "tool"

	QUOTA_POOL_SEVEN_DAY_SONNET = "seven_day_sonnet"
	QUOTA_MODEL_SONNET          = "sonnet"
)

const (
	QUOTA_DIR                    = "quota"
	QUOTA_STATUSLINE_FILE        = "claude-statusline.json"
	QUOTA_STATUSLINE_MAX         = 64 << 10
	QUOTA_STATUSLINE_STALE_AFTER = 10 * time.Minute
	QUOTA_STATUSLINE_SKEW        = time.Minute
)

var QUOTA_POOL_LABELS = map[string]string{
	QUOTA_POOL_FIVE_HOUR:        "5h",
	QUOTA_POOL_SEVEN_DAY:        "week",
	QUOTA_POOL_SEVEN_DAY_SONNET: "week (Sonnet)",
}

const (
	QUOTA_ADAPTER_CODEX   = "codex"
	QUOTA_ADAPTER_GEMINI  = "gemini"
	QUOTA_ADAPTER_GROK    = "grok"
	QUOTA_COMMAND_EVERY   = 10 * time.Minute
	QUOTA_COMMAND_RETRY   = time.Minute
	QUOTA_COMMAND_TIMEOUT = 20 * time.Second
	QUOTA_DASHBOARD_EVERY = time.Minute
	QUOTA_CODEX_FILES     = 5
	QUOTA_CODEX_DAYS      = 14
)

const QUOTA_CLAUDE_USAGE_LINE = `^Current (session|week \(all models\)): (\d+)% used(?: · resets (.+) \(([^()]+)\))?$`

var QUOTA_CLAUDE_USAGE_POOLS = map[string]string{
	"session":           QUOTA_POOL_FIVE_HOUR,
	"week (all models)": QUOTA_POOL_SEVEN_DAY,
}

var QUOTA_CLAUDE_RESET_DATED = []string{"Jan 2 at 3:04pm", "Jan 2 at 3pm"}

var QUOTA_CLAUDE_RESET_TIME = []string{"3:04pm", "3pm"}
