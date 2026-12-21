package cli

import (
	"context"
	"fmt"
	"runtime"

	"acp/internal/constants"
)

func cmdCompletion(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("completion", io)
	printOnly := fs.Bool("print", false, "print the script instead of installing it")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() != 1 {
		return ExitUsage, usageError{constants.COMPLETION_USAGE}
	}
	shell := fs.Arg(0)
	script, ok := completionScript(shell)
	if !ok {
		return ExitUsage, usageError{constants.COMPLETION_USAGE}
	}
	if *printOnly || !completionTTY(io.Out) {
		fmt.Fprint(io.Out, script)
		return ExitOK, nil
	}
	if err := refuseManagedWorker(ctx, io); err != nil {
		return ExitError, err
	}
	if err := installCompletion(shell, script, runtime.GOOS, io.Getenv, io.Out); err != nil {
		return ExitError, err
	}
	return ExitOK, nil
}

func completionScript(shell string) (string, bool) {
	script, ok := constants.COMPLETION_SCRIPTS[shell]
	return script, ok
}
