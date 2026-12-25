package scheduler

import (
	"context"
	"errors"
	"fmt"

	"acp/internal/store"
	"acp/internal/task"
)

func (s *Scheduler) SubmitDue(ctx context.Context) ([]task.Ticket, error) {
	var due []store.Schedule
	open := map[string]bool{}
	if err := s.Store.View(ctx, func(tx *store.Tx) error {
		all, err := tx.Schedules()
		if err != nil {
			return err
		}
		for _, sc := range all {
			if s.now().Before(sc.Next) {
				continue
			}
			due = append(due, sc)
			if last, err := tx.Get(sc.Last); err == nil {
				open[sc.Name] = last.State != task.Closed && last.State != task.Failed && last.State != task.Dropped
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	var out []task.Ticket
	var errs []error
	for _, sc := range due {
		if !open[sc.Name] {
			tk, created, err := s.Submit(ctx, SubmitRequest{Brief: sc.Brief, Owner: sc.Owner, Receipt: fmt.Sprintf("sched-%s-%d", sc.Name, sc.Next.UnixMilli())})
			if err != nil {
				errs = append(errs, fmt.Errorf("schedule %s: %w", sc.Name, err))
				sc.Error = err.Error()
			} else {
				sc.Last, sc.Error = tk.ID, ""
				if created {
					out = append(out, tk)
				}
			}
		}
		was := sc.Next
		sc.Next = was.Add(sc.Every * (s.now().Sub(was)/sc.Every + 1))
		if err := s.Store.Tx(ctx, func(tx *store.Tx) error { return tx.UpdateSchedule(sc, was) }); err != nil {
			errs = append(errs, err)
		}
	}
	return out, errors.Join(errs...)
}
