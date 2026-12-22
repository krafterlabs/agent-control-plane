package scheduler

import (
	"context"
	"errors"
	"fmt"

	"acp/internal/constants"
	"acp/internal/monitor"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
)

func (s *Scheduler) Message(ctx context.Context, id, byOwner, text string) (int64, error) {
	if err := monitor.ValidateMessage(text); err != nil {
		return 0, err
	}
	var mid int64
	err := s.Store.Tx(ctx, func(tx *store.Tx) error {
		t, err := tx.Get(id)
		if err != nil {
			return err
		}
		if t.Owner == "" || t.Owner != byOwner {
			return fmt.Errorf("%w: %q", ErrNotOwner, byOwner)
		}
		if t.State != task.Running && t.State != task.Reported {
			return fmt.Errorf("scheduler: ticket %s is %s; messages go only to a running or reported worker", id, t.State)
		}
		if mid, err = tx.AddMessage(store.MessageRow{Ticket: id, Attempt: t.Attempt, Sender: byOwner, Text: text, Created: s.now()}); err != nil {
			return err
		}
		return tx.Event(id, eventMessageQueued, fmt.Sprintf("message %d", mid))
	})
	return mid, err
}

func (s *Scheduler) Deliver(ctx context.Context) (int, error) {
	var claims []claim
	err := s.Store.Tx(ctx, func(tx *store.Tx) (err error) {
		if err = s.failAbandoned(tx); err != nil {
			return err
		}
		claims, err = s.claimDeliverable(tx)
		return
	})
	if err != nil {
		return 0, err
	}
	delivered := 0
	for _, c := range claims {
		state, reason, idle := constants.MESSAGE_DELIVERED, "", false
		h := terminal.Handle{Locator: c.sess.Locator, Birth: c.sess.Birth, AttemptID: c.sess.Attempt}
		if err := s.Host.Send(ctx, h, constants.MESSAGE_PREFIX+c.msg.Text); err != nil {
			state, reason = constants.MESSAGE_FAILED, sendFailure(err)
			idle = !errors.Is(err, terminal.ErrUncertain)
		} else {
			delivered++
		}
		err := s.Store.Tx(ctx, func(tx *store.Tx) error {
			if err := tx.FinishMessage(c.msg.ID, state, reason, s.now()); err != nil {
				return err
			}
			if idle {
				if err := tx.PutActivity(store.ActivityRow{Ticket: c.msg.Ticket, Attempt: c.msg.Attempt, State: constants.ACTIVITY_IDLE, Event: constants.MESSAGE_EVENT, TS: c.at}); err != nil {
					return err
				}
			}
			return tx.Event(c.msg.Ticket, "message-"+state, fmt.Sprintf("message %d %s", c.msg.ID, reason))
		})
		if err != nil {
			return delivered, err
		}
	}
	return delivered, nil
}

func (s *Scheduler) claimDeliverable(tx *store.Tx) ([]claim, error) {
	all, err := tx.PendingMessages()
	if err != nil || len(all) == 0 {
		return nil, err
	}
	rows, err := tx.Activities()
	if err != nil {
		return nil, err
	}
	now := s.now()
	seen := map[string]bool{}
	var out []claim
	for _, m := range all {
		if seen[m.Ticket] {
			continue
		}
		seen[m.Ticket] = true
		t, err := tx.Get(m.Ticket)
		if err != nil {
			return nil, err
		}
		ok, fail := monitor.Delivery(t, rows, m)
		sess, err := tx.GetSession(task.SessionID(t.ID))
		if ok && errors.Is(err, store.ErrNotFound) {
			ok, fail = false, "no terminal is recorded for the ticket"
		} else if ok && err != nil {
			return nil, err
		}
		if fail != "" {
			if err := tx.FailPendingMessage(m.ID, fail, now); err != nil {
				return nil, err
			}
			if err := tx.Event(m.Ticket, eventMessageFailed, fmt.Sprintf("message %d %s", m.ID, fail)); err != nil {
				return nil, err
			}
			continue
		}
		if !ok {
			continue
		}
		if err := tx.ClaimMessage(m.ID, now); err != nil {
			return nil, err
		}
		if err := tx.PutActivity(store.ActivityRow{Ticket: t.ID, Attempt: t.Attempt, State: constants.ACTIVITY_WORKING, Event: constants.MESSAGE_EVENT, TS: now}); err != nil {
			return nil, err
		}
		out = append(out, claim{msg: m, sess: sess, at: now})
	}
	return out, nil
}

func (s *Scheduler) failAbandoned(tx *store.Tx) error {
	stuck, err := tx.SendingMessages()
	if err != nil {
		return err
	}
	now := s.now()
	for _, m := range stuck {
		if now.Sub(m.Updated) < constants.MESSAGE_SEND_TIMEOUT {
			continue
		}
		if err := tx.FinishMessage(m.ID, constants.MESSAGE_FAILED, "delivery was interrupted; the text may have reached the pane, so it is not retried", now); err != nil {
			return err
		}
		if err := tx.Event(m.Ticket, eventMessageFailed, fmt.Sprintf("message %d delivery interrupted", m.ID)); err != nil {
			return err
		}
	}
	return nil
}

func sendFailure(err error) string {
	if errors.Is(err, terminal.ErrUncertain) {
		return "send timed out; the text may have reached the pane, so it is not retried"
	}
	return err.Error()
}
