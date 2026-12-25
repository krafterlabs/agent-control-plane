package scheduler

import (
	"errors"
	"time"
)

var (
	ErrNotOwner   = errors.New("scheduler: caller does not own this ticket")
	ErrNotRunning = errors.New("scheduler: ticket has no live session")
	ERR_HANDOVER  = errors.New("scheduler: handover refused")
)

var ErrChanged = errors.New("scheduler: ticket changed since it was displayed")

const briefSweepGrace = time.Minute

const (
	eventMessageQueued = "message-queued"
	eventMessageFailed = "message-failed"
)
