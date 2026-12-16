package store

import (
	"database/sql"
	"errors"
	"time"
)

func (t *Tx) PutSession(s Session) error {
	_, err := t.q.ExecContext(t.ctx, `INSERT INTO sessions(id,role,locator,birth,attempt,enrolled_at) VALUES(?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET role=excluded.role, locator=excluded.locator, birth=excluded.birth, attempt=excluded.attempt`,
		s.ID, s.Role, s.Locator, s.Birth, s.Attempt, time.Now().UnixMilli())
	return err
}

func (t *Tx) GetSession(id string) (Session, error) {
	var s Session
	err := t.q.QueryRowContext(t.ctx, `SELECT id,role,locator,birth,attempt FROM sessions WHERE id=?`, id).
		Scan(&s.ID, &s.Role, &s.Locator, &s.Birth, &s.Attempt)
	if errors.Is(err, sql.ErrNoRows) {
		return s, ErrNotFound
	}
	return s, err
}

func (t *Tx) Sessions() ([]Session, error) {
	rows, err := t.q.QueryContext(t.ctx, `SELECT id,role,locator,birth,attempt FROM sessions ORDER BY enrolled_at, rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Session
	for rows.Next() {
		var s Session
		if err := rows.Scan(&s.ID, &s.Role, &s.Locator, &s.Birth, &s.Attempt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (t *Tx) SessionByBirth(birth string) (Session, error) {
	var s Session
	err := t.q.QueryRowContext(t.ctx, `SELECT id,role,locator,birth,attempt FROM sessions WHERE birth=? ORDER BY enrolled_at DESC LIMIT 1`, birth).
		Scan(&s.ID, &s.Role, &s.Locator, &s.Birth, &s.Attempt)
	if errors.Is(err, sql.ErrNoRows) {
		return s, ErrNotFound
	}
	return s, err
}

func (t *Tx) SessionByAttempt(attempt string) (Session, error) {
	var s Session
	err := t.q.QueryRowContext(t.ctx, `SELECT id,role,locator,birth,attempt FROM sessions WHERE attempt=? AND attempt<>'' ORDER BY enrolled_at DESC LIMIT 1`, attempt).
		Scan(&s.ID, &s.Role, &s.Locator, &s.Birth, &s.Attempt)
	if errors.Is(err, sql.ErrNoRows) {
		return s, ErrNotFound
	}
	return s, err
}

func (t *Tx) TicketByAttempt(attempt string) (string, error) {
	var id string
	err := t.q.QueryRowContext(t.ctx, `SELECT id FROM tickets WHERE attempt=? AND attempt<>''`, attempt).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

func (t *Tx) DeleteSessionsByBirth(birth string) error {
	_, err := t.q.ExecContext(t.ctx, `DELETE FROM sessions WHERE birth=?`, birth)
	return err
}
