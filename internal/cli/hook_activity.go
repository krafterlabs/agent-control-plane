package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/scheduler"
	"acp/internal/store"
)

func activityHook(ctx context.Context, event string, io_ IO) (int, error) {
	if io_.In != nil {
		io.Copy(io.Discard, io.LimitReader(io_.In, 1<<20))
	}
	if io_.Getenv(constants.ENV_ACP_TICKET) == "" {
		return ExitOK, nil
	}
	soft := func(err error) (int, error) {
		fmt.Fprintf(io_.Err, "acp hook: %v\n", err)
		return ExitOK, nil
	}
	a, err := app.Open(ctx, io_.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return soft(err)
	}
	defer a.Close()
	if a.Store == nil {
		return ExitOK, nil
	}
	s, err := a.Sess.Caller(ctx, io_.Proc, io_.Pid)
	if err != nil || s.Attempt == "" || !strings.HasPrefix(s.ID, "run-") {
		return ExitOK, nil
	}
	id := strings.TrimPrefix(s.ID, "run-")
	if scheduler.SessionID(id) != s.ID {
		return ExitOK, nil
	}
	err = a.Store.Tx(ctx, func(tx *store.Tx) error {
		t, err := tx.Get(id)
		if err != nil || t.Attempt != s.Attempt {
			return nil
		}
		return tx.PutActivity(store.ActivityRow{Ticket: id, Attempt: s.Attempt, State: constants.HOOK_ACTIVITY[event], Event: event, TS: time.Now()})
	})
	if err != nil {
		return soft(err)
	}
	return ExitOK, nil
}
