package session

import (
	"context"
	"errors"

	"acp/internal/store"
	"acp/internal/terminal"
)

func (m *Manager) Send(ctx context.Context, id, text string) error {
	h, err := m.handle(ctx, id)
	if err != nil {
		return err
	}
	return m.Host.Send(ctx, h, text)
}

func (m *Manager) Read(ctx context.Context, id string, lines int) (string, error) {
	h, err := m.handle(ctx, id)
	if err != nil {
		return "", err
	}
	return m.Host.Read(ctx, h, lines)
}

func (m *Manager) Kill(ctx context.Context, id string) error {
	h, err := m.handle(ctx, id)
	if err != nil {
		return err
	}
	return m.Host.Kill(ctx, h)
}

func (m *Manager) handle(ctx context.Context, id string) (terminal.Handle, error) {
	var s store.Session
	err := m.Store.View(ctx, func(tx *store.Tx) (e error) { s, e = tx.GetSession(id); return })
	if errors.Is(err, store.ErrNotFound) {
		return terminal.Handle{}, ErrNotEnrolled
	}
	return terminal.Handle{Locator: s.Locator, Birth: s.Birth, AttemptID: s.Attempt}, err
}
