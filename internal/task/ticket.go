package task

import (
	"fmt"

	"acp/internal/constants"
)

func SessionID(ticket string) string { return constants.SESSION_RUN_PREFIX + ticket }

func (s State) Terminal() bool {
	return s == Closed || s == Failed || s == Dropped
}

func (s State) HoldsCapacity() bool {
	switch s {
	case Reserved, Running, Reported, Uncertain, Blocked:
		return true
	}
	return false
}

func CanTransition(from, to State) bool {
	for _, t := range transitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

func Transition(from, to State) (State, error) {
	if !CanTransition(from, to) {
		return from, fmt.Errorf("%w: %s -> %s", ErrBadTransition, from, to)
	}
	return to, nil
}

func (d Disposition) Valid() bool {
	return d == Accepted || d == FailedD || d == DroppedD
}

func (d Disposition) Target() (State, error) {
	switch d {
	case Accepted:
		return Closed, nil
	case FailedD:
		return Failed, nil
	case DroppedD:
		return Dropped, nil
	}
	return "", fmt.Errorf("task: unknown disposition %q", string(d))
}

var transitions = map[State][]State{
	Queued:    {Reserved, Blocked, Dropped, Stale},
	Reserved:  {Running, Uncertain, Failed, Queued, Dropped, Stale},
	Running:   {Reported, Uncertain, Failed, Blocked, Dropped, Stale},
	Reported:  {Closed, Failed, Dropped, Stale, Running, Blocked},
	Blocked:   {Queued, Running, Dropped, Failed, Stale},
	Uncertain: {Running, Failed, Queued, Dropped, Stale, Blocked},
	Stale:     {Queued, Dropped},
	Failed:    {Queued, Dropped},
	Closed:    {Stale},
	Dropped:   nil,
}
