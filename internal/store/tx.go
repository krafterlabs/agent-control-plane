package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"acp/internal/task"
)

func (t *Tx) Submit(tk task.Ticket) (out task.Ticket, created bool, err error) {
	if tk.Receipt == "" {
		return tk, false, errors.New("store: receipt is required")
	}
	if ex, err := t.ByReceipt(tk.Receipt); err == nil {
		return ex, false, nil
	} else if !errors.Is(err, ErrNotFound) {
		return tk, false, err
	}
	var max sql.NullInt64
	if err := t.q.QueryRowContext(t.ctx, `SELECT MAX(arrival) FROM tickets`).Scan(&max); err != nil {
		return tk, false, err
	}
	tk.Arrival = max.Int64 + 1
	tk.State = task.Queued
	if tk.Generation == 0 {
		tk.Generation = 1
	}
	b := tk.Brief
	_, err = t.q.ExecContext(t.ctx, `INSERT INTO tickets(`+insertCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		tk.ID, b.Role, b.Kind, b.Name, int(b.Priority), b.CWD, b.Text, marshal(b.Scope.Paths), marshal(b.Scores),
		marshal(b.After), string(tk.State), tk.Reason, tk.Attempt, tk.Generation, tk.Arrival, tk.Owner,
		tk.Provider, tk.Profile, tk.Receipt, b.Provider, b.Goal, marshal(b.Allow))
	if err != nil {
		return tk, false, err
	}
	for _, d := range tk.Deps {
		if _, err := t.q.ExecContext(t.ctx, `INSERT INTO deps(ticket_id,on_id,generation) VALUES(?,?,?)`, tk.ID, d.On, d.Generation); err != nil {
			return tk, false, err
		}
	}
	return tk, true, t.Event(tk.ID, "submitted", tk.Receipt)
}

func (t *Tx) Get(id string) (task.Ticket, error) {
	tk, err := scanTicket(t.q.QueryRowContext(t.ctx, `SELECT `+ticketCols+` FROM tickets WHERE id=?`, id))
	if err != nil {
		return tk, err
	}
	return tk, t.loadDeps(&tk)
}

func (t *Tx) ByReceipt(receipt string) (task.Ticket, error) {
	tk, err := scanTicket(t.q.QueryRowContext(t.ctx, `SELECT `+ticketCols+` FROM tickets WHERE receipt=?`, receipt))
	if err != nil {
		return tk, err
	}
	return tk, t.loadDeps(&tk)
}

func (t *Tx) List(states ...task.State) ([]task.Ticket, error) {
	q := `SELECT ` + ticketCols + ` FROM tickets`
	var args []any
	if len(states) > 0 {
		q += ` WHERE state IN (?` + strings.Repeat(",?", len(states)-1) + `)`
		for _, s := range states {
			args = append(args, string(s))
		}
	}
	rows, err := t.q.QueryContext(t.ctx, q+` ORDER BY arrival`, args...)
	if err != nil {
		return nil, err
	}
	var out []task.Ticket
	for rows.Next() {
		tk, err := scanTicket(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, tk)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, t.loadAllDeps(out)
}

func (t *Tx) RefreshDeps(id string) error {
	_, err := t.q.ExecContext(t.ctx, `UPDATE deps SET generation=COALESCE((SELECT generation FROM tickets WHERE id=deps.on_id), generation) WHERE ticket_id=?`, id)
	return err
}

func (t *Tx) Move(id string, from, to task.State, reason string) error {
	if _, err := task.Transition(from, to); err != nil {
		return err
	}
	closed := int64(0)
	if to.Terminal() {
		closed = time.Now().UnixMilli()
	}
	res, err := t.q.ExecContext(t.ctx, `UPDATE tickets SET state=?, reason=?, closed_at=CASE WHEN ? > 0 THEN ? ELSE closed_at END WHERE id=? AND state=?`, string(to), reason, closed, closed, id, string(from))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrConflict
	}
	return t.Event(id, "state", string(from)+"->"+string(to)+" "+reason)
}

func (t *Tx) Reserve(id, attempt, provider, profile string, now time.Time) error {
	if _, err := task.Transition(task.Queued, task.Reserved); err != nil {
		return err
	}
	res, err := t.q.ExecContext(t.ctx, `UPDATE tickets SET state='reserved', attempt=?, provider=?, profile=?, reason='', reserved_at=? WHERE id=? AND state='queued'`,
		attempt, provider, profile, now.UnixMilli(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrConflict
	}
	return t.Event(id, "reserved", attempt+" "+provider+"/"+profile)
}

func (t *Tx) SetReason(id, reason string) error {
	_, err := t.q.ExecContext(t.ctx, `UPDATE tickets SET reason=? WHERE id=?`, reason, id)
	return err
}

func (t *Tx) Event(ticket, kind, detail string) error {
	_, err := t.q.ExecContext(t.ctx, `INSERT INTO events(ts,ticket,kind,detail) VALUES(?,?,?,?)`, time.Now().UnixMilli(), ticket, kind, detail)
	return err
}

func (t *Tx) Events(ticket string) ([]Event, error) {
	q, args := `SELECT seq,ticket,kind,detail FROM events ORDER BY seq`, []any{}
	if ticket != "" {
		q, args = `SELECT seq,ticket,kind,detail FROM events WHERE ticket=? ORDER BY seq`, []any{ticket}
	}
	rows, err := t.q.QueryContext(t.ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.Seq, &e.Ticket, &e.Kind, &e.Detail); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (t *Tx) LastMoves() (map[string]StateMove, error) {
	rows, err := t.q.QueryContext(t.ctx, `SELECT ticket,ts,detail FROM events WHERE kind='state' ORDER BY seq`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]StateMove{}
	for rows.Next() {
		var ticket, detail string
		var ms int64
		if err := rows.Scan(&ticket, &ms, &detail); err != nil {
			return nil, err
		}
		change, _, _ := strings.Cut(detail, " ")
		if from, to, ok := strings.Cut(change, "->"); ok {
			out[ticket] = StateMove{From: from, To: to, TS: time.UnixMilli(ms)}
		}
	}
	return out, rows.Err()
}

func (t *Tx) BumpGeneration(id string) (int, error) {
	if _, err := t.q.ExecContext(t.ctx, `UPDATE tickets SET generation=generation+1 WHERE id=?`, id); err != nil {
		return 0, err
	}
	var g int
	err := t.q.QueryRowContext(t.ctx, `SELECT generation FROM tickets WHERE id=?`, id).Scan(&g)
	return g, err
}

func marshal(v any) string { b, _ := json.Marshal(v); return string(b) }

func scanTicket(r scanner) (task.Ticket, error) {
	var tk task.Ticket
	var pri int
	var scope, scores, after, allow, state string
	err := r.Scan(&tk.ID, &tk.Brief.Role, &tk.Brief.Kind, &tk.Brief.Name, &pri, &tk.Brief.CWD, &tk.Brief.Text,
		&scope, &scores, &after, &state, &tk.Reason, &tk.Attempt, &tk.Generation, &tk.Arrival, &tk.Owner,
		&tk.Provider, &tk.Profile, &tk.Receipt, &tk.Brief.Provider, &tk.Brief.Goal, &allow, &tk.ReservedAt, &tk.ClosedAt, &tk.Held)
	if errors.Is(err, sql.ErrNoRows) {
		return tk, ErrNotFound
	}
	if err != nil {
		return tk, err
	}
	tk.State = task.State(state)
	tk.Brief.Priority = task.Priority(pri)
	for _, c := range []struct {
		raw  string
		into any
	}{{scope, &tk.Brief.Scope.Paths}, {scores, &tk.Brief.Scores}, {after, &tk.Brief.After}, {allow, &tk.Brief.Allow}} {
		if c.raw == "" {
			continue
		}
		if err := json.Unmarshal([]byte(c.raw), c.into); err != nil {
			return tk, fmt.Errorf("store: ticket %s: %w", tk.ID, err)
		}
	}
	return tk, nil
}

func (t *Tx) loadDeps(tk *task.Ticket) error {
	rows, err := t.q.QueryContext(t.ctx, `SELECT on_id, generation FROM deps WHERE ticket_id=? ORDER BY on_id`, tk.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var d task.Dep
		if err := rows.Scan(&d.On, &d.Generation); err != nil {
			return err
		}
		tk.Deps = append(tk.Deps, d)
	}
	return rows.Err()
}

func (t *Tx) loadAllDeps(tickets []task.Ticket) error {
	if len(tickets) == 0 {
		return nil
	}
	rows, err := t.q.QueryContext(t.ctx, `SELECT ticket_id, on_id, generation FROM deps ORDER BY ticket_id, on_id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	deps := map[string][]task.Dep{}
	for rows.Next() {
		var id string
		var d task.Dep
		if err := rows.Scan(&id, &d.On, &d.Generation); err != nil {
			return err
		}
		deps[id] = append(deps[id], d)
	}
	for i := range tickets {
		tickets[i].Deps = deps[tickets[i].ID]
	}
	return rows.Err()
}
