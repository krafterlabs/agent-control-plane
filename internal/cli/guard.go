package cli

import (
	"context"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/session"
)

var guardHost = app.ProvideHost

func refuseManagedWorker(ctx context.Context, io IO) error {
	if io.Getenv(constants.ENV_ACP_TICKET) != "" {
		return session.ERR_MANAGED_WRITE
	}
	host, err := guardHost(io.Getenv)
	if err != nil {
		return err
	}
	var proc session.Proc = session.ProcFS{}
	if io.Proc != nil {
		proc = io.Proc
	}
	return (&session.Manager{Host: host}).RefuseManaged(ctx, proc, io.Pid)
}
