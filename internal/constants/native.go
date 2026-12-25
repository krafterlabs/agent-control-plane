package constants

import "acp/internal/types"

const (
	NATIVE_KIND_ADVISOR = "advisor"
	STATE_FIELD_ADVISOR = "advisor"
	STATE_FIELD_POWER   = "power"
	STATE_FIELD_USAGE   = "usage"
)

const (
	NATIVE_SUB_STATE_RUNNING types.NativeSubState = "running"
	NATIVE_SUB_STATE_DONE    types.NativeSubState = "done"
	NATIVE_SUB_STATE_STALE   types.NativeSubState = "stale"
)
