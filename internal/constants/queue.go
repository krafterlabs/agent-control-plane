package constants

import "errors"

const (
	PRIORITY_USAGE           = "usage: acp priority [--json] [--operator] TICKET low|normal|high"
	CONTROL_KEY_QUEUE_PAUSED = "queue_paused"
	QUEUE_REASON_PAUSED      = "queue paused"
	QUEUE_REASON_HELD        = "held by owner"
	EVENT_HELD               = "held"
	EVENT_RELEASED           = "released"
	EVENT_PRIORITY           = "priority"
	EVENT_HANDED_OVER        = "handed-over"
	EVENT_QUEUE_PAUSED       = "queue-paused"
	EVENT_QUEUE_RESUMED      = "queue-resumed"
)

var ERR_QUEUE_NEEDS_OPERATOR = errors.New("pausing the whole queue affects every orchestrator; use --operator from your own terminal or the dashboard")

var PRIORITY_NAMES = map[string]bool{"low": true, "normal": true, "high": true}

const EVENT_REPORT = "report"
