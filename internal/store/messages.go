package store

import (
	"fmt"
	"time"

	"acp/internal/constants"
)

func (t *Tx) AddMessage(m MessageRow) (int64, error) {
	res, err := t.q.ExecContext(t.ctx, `INSERT INTO messages(ticket,attempt,sender,text,state,created,updated) VALUES(?,?,?,?,?,?,?)`,
		m.Ticket, m.Attempt, m.Sender, m.Text, constants.MESSAGE_PENDING, m.Created.UnixMilli(), m.Created.UnixMilli())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (t *Tx) ClaimMessage(id int64, now time.Time) error {
	return t.moveMessage(id, constants.MESSAGE_PENDING, constants.MESSAGE_SENDING, "", now)
}

func (t *Tx) FinishMessage(id int64, state, reason string, now time.Time) error {
	switch state {
	case constants.MESSAGE_DELIVERED, constants.MESSAGE_FAILED:
	default:
		return fmt.Errorf("store: a message cannot finish as %q", state)
	}
	return t.moveMessage(id, constants.MESSAGE_SENDING, state, reason, now)
}

func (t *Tx) FailPendingMessage(id int64, reason string, now time.Time) error {
	return t.moveMessage(id, constants.MESSAGE_PENDING, constants.MESSAGE_FAILED, reason, now)
}

func (t *Tx) Messages(ticket string) ([]MessageRow, error) {
	return t.queryMessages(`WHERE ?1 = '' OR ticket = ?1`, ticket)
}

func (t *Tx) PendingMessages() ([]MessageRow, error) {
	return t.queryMessages(`WHERE state = ?1`, constants.MESSAGE_PENDING)
}

func (t *Tx) SendingMessages() ([]MessageRow, error) {
	return t.queryMessages(`WHERE state = ?1`, constants.MESSAGE_SENDING)
}

func (t *Tx) queryMessages(where, arg string) ([]MessageRow, error) {
	rows, err := t.q.QueryContext(t.ctx, `SELECT id,ticket,attempt,sender,text,state,reason,created,updated FROM messages `+where+` ORDER BY id`, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MessageRow
	for rows.Next() {
		var m MessageRow
		var c, u int64
		if err := rows.Scan(&m.ID, &m.Ticket, &m.Attempt, &m.Sender, &m.Text, &m.State, &m.Reason, &c, &u); err != nil {
			return nil, err
		}
		m.Created, m.Updated = time.UnixMilli(c), time.UnixMilli(u)
		out = append(out, m)
	}
	return out, rows.Err()
}

func (t *Tx) moveMessage(id int64, from, to, reason string, now time.Time) error {
	res, err := t.q.ExecContext(t.ctx, `UPDATE messages SET state=?, reason=?, updated=? WHERE id=? AND state=?`, to, reason, now.UnixMilli(), id, from)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return fmt.Errorf("%w: message %d is not %s", ErrConflict, id, from)
	}
	return nil
}
