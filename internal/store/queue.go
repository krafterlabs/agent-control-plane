package store

import (
	"database/sql"
	"errors"

	"acp/internal/constants"
	"acp/internal/task"
)

func (t *Tx) SetOwner(id, owner string) error {
	_, err := t.q.ExecContext(t.ctx, `UPDATE tickets SET owner=? WHERE id=?`, owner, id)
	return err
}

func (t *Tx) SetHeld(id string, held bool) error {
	return t.updateQueued(`UPDATE tickets SET held=?, reason='' WHERE id=? AND state='queued'`, held, id)
}

func (t *Tx) SetPriority(id string, p task.Priority) error {
	return t.updateQueued(`UPDATE tickets SET priority=? WHERE id=? AND state='queued'`, int(p), id)
}

func (t *Tx) SetQueuePaused(paused bool) error {
	value := ""
	if paused {
		value = "1"
	}
	_, err := t.q.ExecContext(t.ctx, `INSERT INTO control(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, constants.CONTROL_KEY_QUEUE_PAUSED, value)
	return err
}

func (t *Tx) QueuePaused() (bool, error) {
	var value string
	err := t.q.QueryRowContext(t.ctx, `SELECT value FROM control WHERE key=?`, constants.CONTROL_KEY_QUEUE_PAUSED).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return value != "", err
}

func (t *Tx) updateQueued(query string, args ...any) error {
	res, err := t.q.ExecContext(t.ctx, query, args...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrConflict
	}
	return nil
}
