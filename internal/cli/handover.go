package cli

import (
	"context"
	"fmt"
	"strings"

	"acp/internal/app"
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/utils"
)

func cmdHandover(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("handover", io)
	asJSON := fs.Bool("json", false, "JSON output")
	to := fs.String("to", "", "session id of the live orchestrator that takes the tickets")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if *to == "" || fs.NArg() == 0 {
		return ExitUsage, usageError{"usage: acp handover [--json] --to SESSION TICKET..."}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	if _, err := ticketCaller(ctx, a, io, true); err != nil {
		return ExitError, err
	}
	observed, obsErr := a.Sess.Host.Inventory(ctx)
	var procs session.Proc = session.ProcFS{}
	if io.Proc != nil {
		procs = io.Proc
	}
	state := func(s store.Session) string { return session.Liveness(procs, observed, obsErr, s) }
	handed := []string{}
	var problems []string
	for _, ref := range fs.Args() {
		tk, err := resolveTicket(ctx, a, ref)
		if err == nil {
			err = a.Sched.Handover(ctx, tk.ID, *to, state)
		}
		if err != nil {
			problems = append(problems, ref+": "+err.Error())
			continue
		}
		handed = append(handed, tk.Label())
	}
	if *asJSON {
		printJSON(io, map[string]any{"handed": handed, "to": *to})
	} else {
		for _, what := range handed {
			fmt.Fprintf(io.Out, "handed %s to %s\n", utils.Safe(what), utils.Safe(*to))
		}
	}
	if len(problems) > 0 {
		return ExitError, fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return ExitOK, nil
}
