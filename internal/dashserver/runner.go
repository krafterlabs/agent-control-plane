package dashserver

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"acp/internal/constants"
	"acp/internal/types"
)

func NewExecRunner(bin string) types.Runner {
	return execRunner{bin: bin}
}

func ChildEnv() []string {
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

func (e execRunner) Run(ctx context.Context, args ...string) (stdout []byte, stderr string, code int, err error) {
	cmd := dashCommand(ctx, e.bin, args)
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
	cmd := dashCommand(ctx, e.bin, args)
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

func dashCommand(ctx context.Context, bin string, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = ChildEnv()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return dashKillGroup(cmd.Process.Pid) }
	cmd.WaitDelay = constants.DASHBOARD_RUNNER_WAIT_DELAY
	return cmd
}

func dashKillGroup(pid int) error {
	err := syscall.Kill(-pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return err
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
		_ = dashKillGroup(s.cmd.Process.Pid)
	}
	_ = s.cmd.Wait()
	return nil
}
