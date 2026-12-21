package constants

const SESSION_RUN_PREFIX = "run-"

const (
	SESSION_ROLE_ORCHESTRATOR = "orchestrator"
	SESSION_ROLE_WORKER       = "worker"
	SESSION_ROLE_DRIVER       = "driver"
)

var SESSION_ROLE_ALIASES = map[string]string{SESSION_ROLE_DRIVER: SESSION_ROLE_WORKER}

const TMUX_BIN = "tmux"
