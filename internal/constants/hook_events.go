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
	HOOK_TOOL_DONE   = "tool-done"
)

const HOOK_SESSION_NOTE = "ACP: this session is enrolled as orchestrator. Delegate with acp launch (acp-orchestrator skill). Subagents do not enroll."

const DEFAULT_ROLE_NONE = "none"

const DEFAULT_ROLE_ASK = "ask"

const DEFAULT_ROLE_QUESTION = "Start the agents you open yourself as ACP orchestrator, so they can delegate work? [Y/n] "

var DEFAULT_ROLES = []string{DEFAULT_ROLE_ASK, SESSION_ROLE_ORCHESTRATOR, DEFAULT_ROLE_NONE}
