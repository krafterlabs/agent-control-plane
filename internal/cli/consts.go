package cli

import "acp/internal/constants"

const (
	ExitOK     = 0
	ExitError  = 1
	ExitUsage  = 2
	ExitQueued = 3
)

var Version = "dev"

const stateSchema = 1

var launchWaitPoll = constants.LAUNCH_WAIT_POLL
