package store

import "time"

func (t *Tx) RecordNative(e NativeEvent) (bool, error) {
	res, err := t.q.ExecContext(t.ctx, `INSERT OR IGNORE INTO native_events(provider,parent,subagent,event,kind,ts,acp_session) VALUES(?,?,?,?,?,?,?)`,
		e.Provider, e.Parent, e.Subagent, e.Event, e.Kind, e.TS.UnixMilli(), e.ACPSession)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()

	_, err = t.q.ExecContext(t.ctx, `DELETE FROM native_events WHERE ts < ?`, time.Now().Add(-NativeRetention).UnixMilli())
	return n > 0, err
}

func (t *Tx) NativeEvents() ([]NativeEvent, error) {
	rows, err := t.q.QueryContext(t.ctx, `SELECT provider,parent,subagent,event,kind,ts,acp_session FROM native_events ORDER BY ts, rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []NativeEvent
	for rows.Next() {
		var e NativeEvent
		var ms int64
		if err := rows.Scan(&e.Provider, &e.Parent, &e.Subagent, &e.Event, &e.Kind, &ms, &e.ACPSession); err != nil {
			return nil, err
		}
		e.TS = time.UnixMilli(ms)
		out = append(out, e)
	}
	return out, rows.Err()
}
