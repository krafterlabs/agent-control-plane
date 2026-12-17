package cli

import (
	"context"
	"fmt"
	"strings"

	"acp/internal/app"
	"acp/internal/store"
)

func resolveTicket(ctx context.Context, a *app.App, id string) (string, error) {
	if a.Store == nil {
		return id, nil
	}
	var ids []string
	err := a.Store.View(ctx, func(tx *store.Tx) error {
		ts, err := tx.List()
		for _, t := range ts {
			ids = append(ids, t.ID)
		}
		return err
	})
	if err != nil {
		return "", err
	}
	return matchTicket(id, ids)
}

func matchTicket(id string, ids []string) (string, error) {
	var hits []string
	for _, c := range ids {
		if c == id {
			return c, nil
		}
		if id != "" && strings.HasPrefix(c, id) {
			hits = append(hits, c)
		}
	}
	switch len(hits) {
	case 0:
		return "", fmt.Errorf("no ticket %q", id)
	case 1:
		return hits[0], nil
	}
	if len(hits) > 4 {
		hits = append(hits[:4], "...")
	}
	return "", fmt.Errorf("%q matches %d tickets (%s); type more of the ID", id, len(hits), strings.Join(hits, ", "))
}
