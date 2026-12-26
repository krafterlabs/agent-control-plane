package constants

import "time"

const (
	ACTIVITY_IDLE          = "idle"
	ACTIVITY_WORKING       = "working"
	ACTIVITY_WAITING_INPUT = "waiting_input"
	ACTIVITY_UNKNOWN       = "unknown"

	ACTIVITY_SOURCE_HOOK = "hook"
	ACTIVITY_SOURCE_PANE = "pane"

	ACTIVITY_PANE_LINES     = 40
	ACTIVITY_PANE_MAX_BYTES = 8 << 10
	ACTIVITY_PANE_MAX_READS = 16
)

var HOOK_ACTIVITY = map[string]string{
	HOOK_TURN_START:  ACTIVITY_WORKING,
	HOOK_TURN_END:    ACTIVITY_IDLE,
	HOOK_NEEDS_INPUT: ACTIVITY_WAITING_INPUT,
	HOOK_TOOL_DONE:   ACTIVITY_WORKING,
}

const HOOK_ACTIVITY_TIMEOUT = 2 * time.Second

const (
	AGENT_ACTIVITY_RETENTION = 24 * time.Hour
	AGENT_ASKING_RETENTION   = 7 * 24 * time.Hour
	AGENT_LABEL_MAX          = 64
	HOOK_PAYLOAD_MAX_BYTES   = 16 << 20
)

const (
	LAUNCH_WAIT_GUESS_POLLS  = 3
	LAUNCH_WAIT_SCREEN_LINES = 15
)

const LIMIT_STOPPED_HINT = "; the worker was stopped, close it as failed, then rework it"

const (
	SCHEDULE_MIN_EVERY = 5 * time.Minute
	SCHEDULE_FLAG_HELP = "submit this ticket again every D (needs --name; at least 5m)"
	SCHEDULE_ERR_FLAGS = "--every needs --name and at least 5m, and takes no --wait, --preview, --worktree, --review, --receipt or --after"
	SCHEDULE_ERR_NAME  = "--name of a recurring ticket takes letters, digits, dot, dash, underscore or slash, without spaces"
	SCHEDULE_USAGE     = "usage: acp schedule [--json] [list] | acp schedule remove NAME [--operator]"
)
