package scheduler

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
)

func (s *Scheduler) Hold(ctx context.Context, id, byOwner string, operator, held bool) error {
	event := constants.EVENT_RELEASED
	if held {
		event = constants.EVENT_HELD
	}
	return s.onQueued(ctx, id, byOwner, operator, func(tx *store.Tx) error {
		if err := tx.SetHeld(id, held); err != nil {
			return err
		}
		return tx.Event(id, event, "")
	})
}

func (s *Scheduler) Prioritize(ctx context.Context, id, byOwner string, operator bool, p task.Priority) error {
	return s.onQueued(ctx, id, byOwner, operator, func(tx *store.Tx) error {
		if err := tx.SetPriority(id, p); err != nil {
			return err
		}
		return tx.Event(id, constants.EVENT_PRIORITY, strconv.Itoa(int(p)))
	})
}

func (s *Scheduler) PauseQueue(ctx context.Context, paused bool) error {
	event := constants.EVENT_QUEUE_RESUMED
	if paused {
		event = constants.EVENT_QUEUE_PAUSED
	}
	return s.Store.Tx(ctx, func(tx *store.Tx) error {
		if err := tx.SetQueuePaused(paused); err != nil {
			return err
		}
		return tx.Event("", event, "")
	})
}

func AdmissionOrder(all []task.Ticket) []task.Ticket {
	var queued []task.Ticket
	for _, t := range all {
		if t.State == task.Queued {
			queued = append(queued, t)
		}
	}
	eff := effectivePriority(all, queued)
	sort.SliceStable(queued, func(i, j int) bool {
		a, b := queued[i], queued[j]
		if eff[a.ID] != eff[b.ID] {
			return eff[a.ID] > eff[b.ID]
		}
		if a.Arrival != b.Arrival {
			return a.Arrival < b.Arrival
		}
		return a.ID < b.ID
	})
	return queued
}

func (s *Scheduler) onQueued(ctx context.Context, id, byOwner string, operator bool, change func(*store.Tx) error) error {
	return s.Store.Tx(ctx, func(tx *store.Tx) error {
		t, err := tx.Get(id)
		if err != nil {
			return err
		}
		if !operator && (t.Owner == "" || t.Owner != byOwner) {
			return fmt.Errorf("%w: %q", ErrNotOwner, byOwner)
		}
		if t.State != task.Queued {
			return fmt.Errorf("scheduler: %s is %s; only queued work can be changed", t.Label(), t.State)
		}
		return change(tx)
	})
}
