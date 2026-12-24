package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/session"
	"acp/internal/utils"
)

func sessionStartHook(ctx context.Context, io IO) (int, error) {
	if io.Getenv(constants.ENV_ACP_TICKET) != "" {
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
