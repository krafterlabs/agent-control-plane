package tmux

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"acp/internal/constants"
	"acp/internal/proc"
	"acp/internal/terminal"
)

func New(socket string) *Host { return &Host{Socket: socket} }

func (h *Host) Name() string { return "tmux" }

func (h *Host) Launch(ctx context.Context, s terminal.LaunchSpec) (terminal.Handle, error) {
	if s.AttemptID == "" || len(s.Argv) == 0 {
		return terminal.Handle{}, errors.New("tmux: attempt ID and argv are required")
	}
	args := []string{"new-session", "-d", "-s", sessionPrefix + s.AttemptID, "-P", "-F", "#{pane_id}|#{pane_pid}"}
	if s.CWD != "" {
		if fi, err := os.Stat(s.CWD); err != nil || !fi.IsDir() {
			return terminal.Handle{}, fmt.Errorf("tmux: working directory %q is not an existing directory", s.CWD)
		}
		args = append(args, "-c", s.CWD)
	}
	for _, k := range []string{constants.ENV_ACP_HOME, constants.ENV_ACP_TMUX_SOCKET} {
		args = append(args, "-e", k+"="+os.Getenv(k))
	}
	for _, e := range s.Env {
		args = append(args, "-e", e)
	}
	args = append(args, s.Argv...)
	out, err := h.run(ctx, args...)
	if err != nil {
		return terminal.Handle{}, err
	}
	parts := strings.Split(strings.TrimSpace(out), "|")
	if len(parts) != 2 {
		return terminal.Handle{}, fmt.Errorf("tmux: unexpected launch output %q", out)
	}
	pid, _ := strconv.Atoi(parts[1])
	return terminal.Handle{Locator: parts[0], Birth: birth(pid), AttemptID: s.AttemptID}, nil
}

func (h *Host) Inventory(ctx context.Context) ([]terminal.Observation, error) {
	out, err := h.run(ctx, "list-panes", "-a", "-F", "#{pane_id}|#{pane_pid}|#{session_name}|#{pane_dead}")
	if err != nil {
		var ee *execError
		if errors.As(err, &ee) && (strings.Contains(ee.stderr, "no server running") || strings.Contains(ee.stderr, "No such file") || strings.Contains(ee.stderr, "no current target")) {
			return nil, nil
		}
		return nil, err
	}
	var obs []terminal.Observation
	first := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		p := strings.Split(line, "|")
		if len(p) != 4 || !strings.HasPrefix(p[2], sessionPrefix) {
			continue
		}
		i, seen := first[p[2]]
		if seen && paneNumber(p[0]) >= paneNumber(obs[i].Locator) {
			continue
		}
		pid, _ := strconv.Atoi(p[1])
		o := terminal.Observation{
			Handle: terminal.Handle{Locator: p[0], Birth: birth(pid), AttemptID: strings.TrimPrefix(p[2], sessionPrefix)},
			Alive:  p[3] != "1",
		}
		if seen {
			obs[i] = o
			continue
		}
		first[p[2]] = len(obs)
		obs = append(obs, o)
	}
	return obs, nil
}

func (h *Host) Read(ctx context.Context, t terminal.Handle, lines int) (string, error) {
	if err := h.verify(ctx, t); err != nil {
		return "", err
	}
	if lines <= 0 {
		lines = 50
	}
	return h.run(ctx, "capture-pane", "-p", "-t", t.Locator, "-S", "-"+strconv.Itoa(lines))
}

func (h *Host) Send(ctx context.Context, t terminal.Handle, text string) error {
	if err := h.verify(ctx, t); err != nil {
		return err
	}
	buf := pasteBufferPrefix + t.AttemptID
	if _, err := h.runInput(ctx, strings.NewReader(text), "load-buffer", "-b", buf, "-"); err != nil {
		return err
	}
	if _, err := h.run(ctx, "paste-buffer", "-p", "-d", "-b", buf, "-t", t.Locator); err != nil {
		h.run(ctx, "delete-buffer", "-b", buf)
		return err
	}
	select {
	case <-time.After(submitDelay):
	case <-ctx.Done():
		return fmt.Errorf("%w: %v", terminal.ErrUncertain, ctx.Err())
	}
	_, err := h.run(ctx, "send-keys", "-t", t.Locator, "Enter")
	return err
}

func (h *Host) Kill(ctx context.Context, t terminal.Handle) error {
	if err := h.verify(ctx, t); err != nil {
		return err
	}
	out, err := h.run(ctx, "list-panes", "-s", "-t", "="+sessionPrefix+t.AttemptID+":", "-F", "#{window_linked} #{pane_pid}")
	if err != nil {
		return err
	}
	own, _, _ := strings.Cut(t.Birth, ":")
	worker, _ := strconv.Atoi(own)
	groups := []int{worker}
	for _, line := range strings.Split(out, "\n") {
		if linked, pane, _ := strings.Cut(strings.TrimSpace(line), " "); linked == "0" {
			pid, _ := strconv.Atoi(pane)
			groups = append(groups, pid)
		}
	}
	if _, err := h.run(ctx, "kill-session", "-t", sessionPrefix+t.AttemptID); err != nil {
		return err
	}
	return reap(groups)
}

func reap(groups []int) error {
	own := syscall.Getpgrp()
	groups = slices.DeleteFunc(groups, func(g int) bool { return g <= 1 || g == own })
	gone := func(g int) bool { return errors.Is(syscall.Kill(-g, 0), syscall.ESRCH) || !proc.GroupRunning(g) }
	deadline, killed := time.Now().Add(constants.TMUX_HANGUP_WAIT), false
	for {
		if groups = slices.DeleteFunc(groups, gone); len(groups) == 0 {
			return nil
		}
		if time.Now().After(deadline) {
			if killed {
				return fmt.Errorf("%w: process groups %v", constants.ERR_PANE_ALIVE, groups)
			}
			for _, g := range groups {
				syscall.Kill(-g, syscall.SIGKILL)
			}
			deadline, killed = time.Now().Add(constants.TMUX_KILL_WAIT), true
		}
		time.Sleep(constants.TMUX_EXIT_POLL)
	}
}

func paneNumber(id string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(id, "%"))
	return n
}

func (h *Host) run(ctx context.Context, args ...string) (string, error) {
	return h.runInput(ctx, nil, args...)
}

func (h *Host) runInput(ctx context.Context, stdin io.Reader, args ...string) (string, error) {
	bin := h.Bin
	if bin == "" {
		bin = findTmux()
	}
	full := append([]string{"-L", h.Socket, "-f", "/dev/null"}, args...)
	cmd := exec.CommandContext(ctx, bin, full...)

	cmd.Env = withoutEnv(os.Environ(), "TMUX", "TMUX_PANE")
	cmd.Stdin = stdin
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("%w: %v", terminal.ErrUncertain, ctx.Err())
		}
		return out.String(), &execError{args: args, stderr: strings.TrimSpace(errb.String()), err: err}
	}
	return out.String(), nil
}

func (e *execError) Error() string {
	return fmt.Sprintf("tmux %s: %v: %s", strings.Join(e.args[:min(len(e.args), 2)], " "), e.err, e.stderr)
}

func (e *execError) Unwrap() error { return e.err }

func withoutEnv(env []string, drop ...string) []string {
	var out []string
outer:
	for _, kv := range env {
		for _, d := range drop {
			if strings.HasPrefix(kv, d+"=") {
				continue outer
			}
		}
		out = append(out, kv)
	}
	return out
}

func birth(pid int) string {
	b, err := proc.Birth(pid)
	if err != nil {
		return fmt.Sprintf("%d:?", pid)
	}
	return b
}

func (h *Host) verify(ctx context.Context, want terminal.Handle) error {
	obs, err := h.Inventory(ctx)
	if err != nil {
		return err
	}
	for _, o := range obs {
		if o.Locator != want.Locator {
			continue
		}
		if !o.Alive {
			return terminal.ErrGone
		}
		if o.Birth != want.Birth || o.AttemptID != want.AttemptID {
			return terminal.ErrIdentity
		}
		return nil
	}
	return terminal.ErrGone
}

func findTmux() string {
	if p, err := exec.LookPath("tmux"); err == nil {
		return p
	}
	for _, d := range fallbackDirs {
		p := filepath.Join(d, "tmux")
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0 {
			return p
		}
	}
	return "tmux"
}
