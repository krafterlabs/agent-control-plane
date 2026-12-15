package cli

import (
	"context"
	"fmt"
	"time"

	"acp/internal/app"
	"acp/internal/graph"
	"acp/internal/store"
	"acp/internal/task"
)

func cmdGraph(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("graph", io)
	mermaid := fs.Bool("mermaid", false, "Mermaid flowchart output")
	dot := fs.Bool("dot", false, "Graphviz DOT output")
	asJSON := fs.Bool("json", false, "JSON output")
	layers := fs.Bool("layers", false, "group output by dependency layer")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 0 {
		return ExitUsage, usageError{"usage: acp graph [--mermaid | --dot | --json | --layers]"}
	}
	formats := 0
	for _, b := range []bool{*mermaid, *dot, *asJSON, *layers} {
		if b {
			formats++
		}
	}
	if formats > 1 {
		return ExitUsage, usageError{"choose at most one of --mermaid, --dot, --json, --layers"}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	var ts []task.Ticket
	if a.Store != nil {
		if err := a.Store.View(ctx, func(tx *store.Tx) (e error) { ts, e = tx.List(); return }); err != nil {
			return ExitError, err
		}
	}
	g := graph.Build(ts, time.Now())
	switch {
	case *asJSON:
		printJSON(io, g)
	case *mermaid:
		fmt.Fprint(io.Out, graph.RenderMermaid(g))
	case *dot:
		fmt.Fprint(io.Out, graph.RenderDOT(g))
	case *layers:
		fmt.Fprint(io.Out, graph.RenderLayers(g))
	default:
		fmt.Fprint(io.Out, graph.RenderText(g))
	}
	return ExitOK, nil
}
