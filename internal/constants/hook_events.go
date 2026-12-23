package constants

const (
	HOOK_EVENT_SUBAGENT_START = "subagent-start"
	HOOK_EVENT_SUBAGENT_STOP  = "subagent-stop"
	HOOK_EVENT_ADVISOR        = "advisor"
	HOOK_EVENT_SESSION_START  = "session-start"
)

const (
	HOOK_TURN_START  = "turn-start"
	HOOK_TURN_END    = "turn-end"
	HOOK_NEEDS_INPUT = "needs-input"
)

const HOOK_SESSION_NOTE = "ACP: this session is enrolled as orchestrator. Delegate with acp launch (acp-orchestrator skill). Subagents do not enroll."

const DEFAULT_ROLE_NONE = "none"

var DEFAULT_ROLES = []string{SESSION_ROLE_ORCHESTRATOR, DEFAULT_ROLE_NONE}
