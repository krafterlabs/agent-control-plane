package dashserver

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"strings"

	"acp/internal/constants"
	"acp/internal/types"
)

func NewExecRunner(bin string) types.Runner {
	return execRunner{bin: bin}
}

func (e execRunner) Run(ctx context.Context, args ...string) (stdout []byte, stderr string, code int, err error) {
	cmd := exec.CommandContext(ctx, e.bin, args...)
	cmd.Env = dashChildEnv()
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	if err = cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return outBuf.Bytes(), dashTrimStderr(errBuf.String()), ee.ExitCode(), nil
		}
		return nil, "", 0, err
	}
	return outBuf.Bytes(), dashTrimStderr(errBuf.String()), 0, nil
}

func (e execRunner) Stream(ctx context.Context, args ...string) (io.ReadCloser, error) {
	cmd := exec.CommandContext(ctx, e.bin, args...)
	cmd.Env = dashChildEnv()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &streamProc{ReadCloser: stdout, cmd: cmd}, nil
}

func dashChildEnv() []string {
	strip := map[string]bool{
		constants.ENV_ACP_TICKET:     true,
		constants.ENV_ACP_ROLE:       true,
		constants.ENV_ACP_ATTEMPT:    true,
		constants.ENV_ACP_BRIEF_FILE: true,
	}
	var out []string
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if strip[key] {
			continue
		}
		out = append(out, kv)
	}
	return out
}

func dashTrimStderr(s string) string {
	s = strings.TrimRight(s, "\n")
	if len(s) > constants.DASHBOARD_RUNNER_STDERR_LIMIT {
		s = s[:constants.DASHBOARD_RUNNER_STDERR_LIMIT]
	}
	return s
}

func (s *streamProc) Close() error {
	_ = s.ReadCloser.Close()
	if s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
	_ = s.cmd.Wait()
	return nil
}
