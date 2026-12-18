package constants

import "time"

const (
	USAGE_REFRESH         = time.Minute
	USAGE_CLAUDE_MAX_LINE = 4 << 20
	USAGE_PRICE_UNIT      = 1_000_000
	USAGE_GEMINI_MAX_FILE = 8 << 20
)
