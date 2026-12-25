package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/provider/codex"
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/utils"
)

func sessionStartHook(ctx context.Context, provider string, io IO) (int, error) {
	if ticket := io.Getenv(constants.ENV_ACP_TICKET); ticket != "" {
		if provider == "codex" {
			if err := saveCodexSession(ctx, ticket, io); err != nil {
				fmt.Fprintf(io.Err, "acp hook: %v\n", err)
			}
		}
		return ExitOK, nil
	}
	if provider == "codex" {
		return ExitOK, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	role, err := defaultRole(ctx, io)
	if err != nil {
		fmt.Fprintf(io.Err, "acp hook: %v\n", err)
		return ExitOK, nil
	}
	if role == constants.SESSION_ROLE_ORCHESTRATOR {
		fmt.Fprintln(io.Out, constants.HOOK_SESSION_NOTE)
	}
	return ExitOK, nil
}

func defaultRole(ctx context.Context, io IO) (string, error) {
	a, err := app.Open(ctx, io.Getenv, app.Options{})
	if err != nil {
		return "", err
	}
	defer a.Close()
	if a.Rules.DefaultRole == constants.DEFAULT_ROLE_NONE {
		return "", nil
	}
	s, err := a.Sess.Caller(ctx, io.Proc, io.Pid)
	if errors.Is(err, session.ErrUnknownCaller) {
		s, err = a.Sess.EnrollCaller(ctx, io.Proc, io.Pid, constants.SESSION_ROLE_ORCHESTRATOR)
	}
	return utils.SessionRole(s.Role), err
}

func saveCodexSession(ctx context.Context, ticket string, io_ IO) error {
	if io_.In == nil {
		return nil
	}
	payload, err := io.ReadAll(io.LimitReader(io_.In, 1<<20))
	if err != nil {
		return err
	}
	a, err := app.Open(ctx, io_.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return err
	}
	defer a.Close()
	if a.Store == nil || a.Sched.Store.View(ctx, func(tx *store.Tx) error {
		_, err := tx.Get(ticket)
		return err
	}) != nil {
		return nil
	}
	return codex.SaveSession(a.Sched.BriefDir, ticket, payload)
}
