package session

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
)

func (m *Manager) RefuseManaged(ctx context.Context, p Proc, pid int) error {
	managed, err := m.managedBirths(ctx)
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return nil
	case err != nil:
		return fmt.Errorf("%w: cannot verify the caller is not a managed worker: %w", ErrNotPermitted, err)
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
