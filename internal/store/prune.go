package store

import (
	"strings"
	"time"
)

func (t *Tx) PruneEnded(before time.Time) ([]string, error) {
	rows, err := t.q.QueryContext(t.ctx, `SELECT id FROM tickets t
		WHERE state IN ('closed','failed','dropped') AND closed_at > 0 AND closed_at < ?
		AND NOT EXISTS (SELECT 1 FROM deps d JOIN tickets x ON x.id = d.ticket_id
			WHERE d.on_id = t.id AND x.state NOT IN ('closed','failed','dropped'))`, before.UnixMilli())
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, id := range ids {
		for _, q := range pruneStatements {
			if _, err := t.q.ExecContext(t.ctx, q, id); err != nil {
				return nil, err
			}
		}
	}
	return ids, nil
}

var pruneStatements = strings.Split(`DELETE FROM deps WHERE ticket_id=?1 OR on_id=?1
DELETE FROM events WHERE ticket=?1
DELETE FROM activity WHERE ticket=?1
DELETE FROM messages WHERE ticket=?1
DELETE FROM sessions WHERE id='run-'||?1
DELETE FROM tickets WHERE id=?1`, "\n")
