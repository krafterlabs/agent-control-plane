package store

import (
	"encoding/json"
	"fmt"
	"time"
)

func (t *Tx) PutSchedule(s Schedule) error {
	brief, err := json.Marshal(s.Brief)
	if err != nil {
		return err
	}
	_, err = t.q.ExecContext(t.ctx, `INSERT INTO schedules(name,owner,every_ms,next_run,last_ticket,brief) VALUES(?,?,?,?,?,?)
		ON CONFLICT(name) DO UPDATE SET owner=excluded.owner, every_ms=excluded.every_ms, next_run=excluded.next_run, last_ticket=excluded.last_ticket, brief=excluded.brief`,
		s.Name, s.Owner, s.Every.Milliseconds(), s.Next.UnixMilli(), s.Last, string(brief))
	return err
}

func (t *Tx) UpdateSchedule(s Schedule, was time.Time) error {
	_, err := t.q.ExecContext(t.ctx, `UPDATE schedules SET next_run=?, last_ticket=?, last_error=? WHERE name=? AND next_run=?`,
		s.Next.UnixMilli(), s.Last, s.Error, s.Name, was.UnixMilli())
	return err
}

func (t *Tx) Schedules() ([]Schedule, error) {
	rows, err := t.q.QueryContext(t.ctx, `SELECT name,owner,every_ms,next_run,last_ticket,brief,last_error FROM schedules ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Schedule
	for rows.Next() {
		var s Schedule
		var every, next int64
		var brief string
		if err := rows.Scan(&s.Name, &s.Owner, &every, &next, &s.Last, &brief, &s.Error); err != nil {
			return nil, err
		}
		s.Every, s.Next = time.Duration(every)*time.Millisecond, time.UnixMilli(next)
		if err := json.Unmarshal([]byte(brief), &s.Brief); err != nil {
			return nil, fmt.Errorf("schedule %s: %w", s.Name, err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (t *Tx) DeleteSchedule(name string) error {
	res, err := t.q.ExecContext(t.ctx, `DELETE FROM schedules WHERE name=?`, name)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return fmt.Errorf("%w: schedule %s", ErrNotFound, name)
	}
	return err
}
