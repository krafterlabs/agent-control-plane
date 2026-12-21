package session

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"

	"acp/internal/constants"
)

func (m *Manager) RefuseManaged(ctx context.Context, p Proc, pid int) error {
	managed, err := m.managedBirths(ctx)
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return nil
	case err != nil && underTmux(p, pid):
		return fmt.Errorf("%w: cannot verify the caller is not a managed worker: %w", ErrNotPermitted, err)
	case err != nil:
		return nil
	case len(managed) == 0:
		return nil
	case underManaged(p, pid, managed):
		return ERR_MANAGED_WRITE
	}
	for _, a := range ancestors(p, pid) {
		if _, err := p.Birth(a); err != nil {
			return fmt.Errorf("%w: cannot verify process %d is not a managed worker", ErrNotPermitted, a)
		}
	}
	return nil
}

func underTmux(p Proc, pid int) bool {
	for _, a := range ancestors(p, pid) {
		argv, err := p.Cmdline(a)
		if err != nil || (len(argv) > 0 && filepath.Base(argv[0]) == constants.TMUX_BIN) {
			return true
		}
	}
	return false
}
