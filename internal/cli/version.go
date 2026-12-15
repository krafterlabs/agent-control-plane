package cli

import (
	"context"
	"fmt"

	"acp/internal/buildinfo"
)

func cmdVersion(_ context.Context, args []string, io IO) (int, error) {
	fs := newFlags("version", io)
	asJSON := fs.Bool("json", false, "JSON output")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 0 {
		return ExitUsage, usageError{"usage: acp version [--json]"}
	}
	if *asJSON {
		printJSON(io, buildinfo.Current(Version))
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "acp %s\n", Version)
	return ExitOK, nil
}
