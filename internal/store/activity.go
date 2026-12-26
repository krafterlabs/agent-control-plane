package store

import (
	"fmt"
	"time"

	"acp/internal/constants"
)

func (t *Tx) PutActivity(r ActivityRow) error {
	if err := knownActivity(r.State); err != nil {
		return err
	}
	_, err := t.q.ExecContext(t.ctx, `INSERT INTO activity(ticket,attempt,state,event,ts,tool) VALUES(?,?,?,?,?,?)
		ON CONFLICT(ticket) DO UPDATE SET attempt=excluded.attempt, state=excluded.state, event=excluded.event, ts=excluded.ts, tool=excluded.tool
		WHERE excluded.ts >= activity.ts OR excluded.attempt != activity.attempt`,
		r.Ticket, r.Attempt, r.State, r.Event, r.TS.UnixMilli(), r.Tool)
	return err
}

func (t *Tx) Activities() (map[string]ActivityRow, error) {
	rows, err := t.q.QueryContext(t.ctx, `SELECT ticket,attempt,state,event,ts,tool FROM activity`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]ActivityRow{}
	for rows.Next() {
		var r ActivityRow
		var ms int64
		if err := rows.Scan(&r.Ticket, &r.Attempt, &r.State, &r.Event, &ms, &r.Tool); err != nil {
			return nil, err
		}
		r.TS = time.UnixMilli(ms)
		out[r.Ticket] = r
	}
	return out, rows.Err()
}

func (t *Tx) PutAgentActivity(r AgentRow) error {
	if err := knownActivity(r.State); err != nil {
		return err
	}
	if _, err := t.q.ExecContext(t.ctx, `DELETE FROM agent_activity WHERE ts < ? AND (state != ? OR ts < ?)`,
		r.TS.Add(-constants.AGENT_ACTIVITY_RETENTION).UnixMilli(), constants.ACTIVITY_WAITING_INPUT, r.TS.Add(-constants.AGENT_ASKING_RETENTION).UnixMilli()); err != nil {
		return err
	}
	_, err := t.q.ExecContext(t.ctx, `INSERT INTO agent_activity(birth,provider,state,folder,tool,ts) VALUES(?,?,?,?,?,?)
		ON CONFLICT(birth) DO UPDATE SET provider=excluded.provider, state=excluded.state, folder=CASE excluded.folder WHEN '' THEN agent_activity.folder ELSE excluded.folder END, tool=excluded.tool, ts=excluded.ts
		WHERE excluded.ts >= agent_activity.ts`,
		r.Birth, r.Provider, r.State, r.Folder, r.Tool, r.TS.UnixMilli())
	return err
}

func (t *Tx) AgentActivities() (map[string]AgentRow, error) {
	rows, err := t.q.QueryContext(t.ctx, `SELECT birth,provider,state,folder,tool,ts FROM agent_activity`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]AgentRow{}
	for rows.Next() {
		var r AgentRow
		var ms int64
		if err := rows.Scan(&r.Birth, &r.Provider, &r.State, &r.Folder, &r.Tool, &ms); err != nil {
			return nil, err
		}
		r.TS = time.UnixMilli(ms)
		out[r.Birth] = r
	}
	return out, rows.Err()
}

func knownActivity(state string) error {
	switch state {
	case constants.ACTIVITY_IDLE, constants.ACTIVITY_WORKING, constants.ACTIVITY_WAITING_INPUT:
		return nil
	}
	return fmt.Errorf("store: unknown activity state %q", state)
}
