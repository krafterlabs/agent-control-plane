package cli

import "acp/internal/constants"

const (
	ExitOK     = constants.EXIT_OK
	ExitError  = constants.EXIT_ERROR
	ExitUsage  = constants.EXIT_USAGE
	ExitQueued = constants.EXIT_QUEUED
)

var Version = "dev"

const stateSchema = 1

var launchWaitPoll = constants.LAUNCH_WAIT_POLL
