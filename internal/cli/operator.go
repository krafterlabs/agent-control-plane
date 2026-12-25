package cli

import (
	"context"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/dashproc"
	"acp/internal/session"
	"acp/internal/store"
)

func dashboardOnly(ctx context.Context, io IO) error {
	if !fromActionDashboard(io) {
		return constants.ERR_OPERATOR_DASHBOARD
	}
	return refuseManagedWorker(ctx, io)
}

func fromActionDashboard(io IO) bool {
	path, err := dashStateFilePath(io.Getenv)
	if err != nil {
		return false
	}
	st, ok, err := dashproc.Load(path)
	if err != nil || !ok || !st.Actions || st.Birth == "" {
		return false
	}
	var procs session.Proc = session.ProcFS{}
	if io.Proc != nil {
		procs = io.Proc
	}
	parent, err := procs.Parent(io.Pid)
	if err != nil || parent != st.PID {
		return false
	}
	birth, err := procs.Birth(parent)
	return err == nil && birth == st.Birth
}

func operatorEvent(ctx context.Context, a *app.App, id, action string) error {
	return a.Store.Tx(ctx, func(tx *store.Tx) error {
		return tx.Event(id, constants.OPERATOR_EVENT_PREFIX+action, "from the dashboard")
	})
}

func ticketCaller(ctx context.Context, a *app.App, io IO, operator bool) (string, error) {
	switch {
	case operator && fromActionDashboard(io):
		return "", refuseManagedWorker(ctx, io)
	case operator:
		return "", refuseNonOperator(ctx, io)
	}
	return orchestrator(ctx, a, io)
}
