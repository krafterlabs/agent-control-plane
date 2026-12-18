package constants

import "time"

const (
	WATCH_KIND_STATE    = "state"
	WATCH_KIND_ACTIVITY = "activity"
	WATCH_KIND_NEW      = "new"
	WATCH_KIND_STALLED  = "stalled"
	WATCH_KIND_DONE     = "done"
	WATCH_KIND_QUOTA    = "quota"

	WATCH_INTERVAL_DEFAULT = 5 * time.Second
	WATCH_STALL_DEFAULT    = 10 * time.Minute
)
