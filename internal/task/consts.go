package task

import "errors"

const (
	PriorityLow    Priority = 0
	PriorityNormal Priority = 1
	PriorityHigh   Priority = 2
)

const MaxBriefBytes = 32 * 1024

const MaxNameBytes = 200

var ErrCycle = errors.New("task: dependency cycle")

const (
	DepPending DepStatus = iota
	DepReady
	DepBroken
)

const (
	Queued    State = "queued"
	Reserved  State = "reserved"
	Running   State = "running"
	Reported  State = "reported"
	Closed    State = "closed"
	Blocked   State = "blocked"
	Uncertain State = "uncertain"
	Failed    State = "failed"
	Dropped   State = "dropped"
	Stale     State = "stale"
)

var HOLDING_STATES = []State{Reserved, Running, Reported, Uncertain, Blocked}

var ErrBadTransition = errors.New("task: invalid state transition")

const (
	Accepted Disposition = "accepted"
	FailedD  Disposition = "failed"
	DroppedD Disposition = "dropped"
)
