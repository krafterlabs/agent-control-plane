package scheduler

import (
	"fmt"
	"strings"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
)

var ErrNeedsReview = constants.ERR_NEEDS_REVIEW

func Verdict(tx *store.Tx, t task.Ticket) (string, error) {
	events, err := tx.Events(t.ID)
	out := ""
	for _, e := range events {
		verdict, rest, _ := strings.Cut(e.Detail, " ")
		if attempt, _, _ := strings.Cut(rest, " "); e.Kind == constants.EVENT_REVIEW && attempt == t.Attempt {
			out = verdict
		}
	}
	return out, err
}

func recordVerdict(tx *store.Tx, id, verdict string) error {
	of, err := lastEvent(tx, id, constants.EVENT_REVIEW_OF)
	if err != nil {
		return err
	}
	if of == "" {
		if verdict != "" {
			return constants.ERR_VERDICT
		}
		return nil
	}
	if verdict != constants.VERDICT_PASS && verdict != constants.VERDICT_FAIL {
		return constants.ERR_VERDICT
	}
	target, attempt, _ := strings.Cut(of, " ")
	return tx.Event(target, constants.EVENT_REVIEW, verdict+" "+attempt+" "+id)
}

func reviewPassed(tx *store.Tx, t task.Ticket) error {
	of, err := lastEvent(tx, t.ID, constants.EVENT_REVIEW_OF)
	if err != nil || of != "" {
		return err
	}
	verdict, err := Verdict(tx, t)
	if err != nil {
		return err
	}
	if verdict != constants.VERDICT_PASS {
		return fmt.Errorf("%w: run acp launch code-reviewer --review %s", ErrNeedsReview, t.Brief.Name)
	}
	return nil
}

func lastEvent(tx *store.Tx, ticket, kind string) (string, error) {
	events, err := tx.Events(ticket)
	out := ""
	for _, e := range events {
		if e.Kind == kind {
			out = e.Detail
		}
	}
	return out, err
}
