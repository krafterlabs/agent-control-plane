package marketplace

import (
	"bytes"
	"context"
	"os/exec"

	"acp/internal/constants"
)

func run(ctx context.Context, argv []string) (int, string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, constants.MARKETPLACE_CMD_TIMEOUT)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return 0, stdout.String(), stderr.String(), nil
	}
	if ctx.Err() != nil {
		return -1, stdout.String(), stderr.String(), ctx.Err()
	}
	var code int
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
		return code, stdout.String(), stderr.String(), nil
	}
	return -1, stdout.String(), stderr.String(), err
}
