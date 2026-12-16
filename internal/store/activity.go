package store

import (
	"fmt"
	"time"

	"acp/internal/constants"
)

func (t *Tx) PutActivity(r ActivityRow) error {
	switch r.State {
	case constants.ACTIVITY_IDLE, constants.ACTIVITY_WORKING, constants.ACTIVITY_WAITING_INPUT:
	default:
		return fmt.Errorf("store: unknown activity state %q", r.State)
	}
	_, err := t.q.ExecContext(t.ctx, `INSERT INTO activity(ticket,attempt,state,event,ts) VALUES(?,?,?,?,?)
		ON CONFLICT(ticket) DO UPDATE SET attempt=excluded.attempt, state=excluded.state, event=excluded.event, ts=excluded.ts
		WHERE excluded.ts >= activity.ts OR excluded.attempt != activity.attempt`,
		r.Ticket, r.Attempt, r.State, r.Event, r.TS.UnixMilli())
	return err
}

func (t *Tx) Activities() (map[string]ActivityRow, error) {
	rows, err := t.q.QueryContext(t.ctx, `SELECT ticket,attempt,state,event,ts FROM activity`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]ActivityRow{}
	for rows.Next() {
		var r ActivityRow
		var ms int64
		if err := rows.Scan(&r.Ticket, &r.Attempt, &r.State, &r.Event, &ms); err != nil {
			return nil, err
		}
		r.TS = time.UnixMilli(ms)
		out[r.Ticket] = r
	}
	return out, rows.Err()
}
