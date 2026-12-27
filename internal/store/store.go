package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"acp/internal/constants"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func SchemaVersion() int { return len(migrations) }

func Open(ctx context.Context, path string) (*Store, error) {

	if f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600); err == nil {
		f.Close()
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "busy_timeout(10000)")
	q.Add("_pragma", "foreign_keys(ON)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Set("_txlock", "immediate")
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	dsn := url.URL{Scheme: "file", Path: abs, RawQuery: q.Encode()}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	s := &Store{db: db}
	if err := retryBusy(ctx, s.migrate); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Tx(ctx context.Context, fn func(*Tx) error) error {
	t, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(&Tx{q: t, ctx: ctx}); err != nil {
		t.Rollback()
		return err
	}
	return t.Commit()
}

func (s *Store) View(ctx context.Context, fn func(*Tx) error) error {
	t, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer t.Rollback()
	return fn(&Tx{q: t, ctx: ctx})
}

var migrations = []string{
	`CREATE TABLE tickets(
		id TEXT PRIMARY KEY, role TEXT NOT NULL, kind TEXT NOT NULL, name TEXT NOT NULL,
		priority INTEGER NOT NULL, cwd TEXT NOT NULL, text TEXT NOT NULL,
		scope TEXT NOT NULL, scores TEXT NOT NULL, after_ids TEXT NOT NULL,
		state TEXT NOT NULL, reason TEXT NOT NULL DEFAULT '',
		attempt TEXT NOT NULL DEFAULT '', generation INTEGER NOT NULL DEFAULT 1,
		arrival INTEGER NOT NULL, owner TEXT NOT NULL DEFAULT '',
		provider TEXT NOT NULL DEFAULT '', profile TEXT NOT NULL DEFAULT '',
		receipt TEXT NOT NULL UNIQUE, reserved_at INTEGER NOT NULL DEFAULT 0);
	CREATE INDEX tickets_state ON tickets(state, arrival);
	CREATE TABLE deps(ticket_id TEXT NOT NULL, on_id TEXT NOT NULL, generation INTEGER NOT NULL,
		PRIMARY KEY(ticket_id, on_id));
	CREATE TABLE sessions(
		id TEXT PRIMARY KEY, role TEXT NOT NULL, locator TEXT NOT NULL,
		birth TEXT NOT NULL, attempt TEXT NOT NULL DEFAULT '', enrolled_at INTEGER NOT NULL);
	CREATE TABLE events(
		seq INTEGER PRIMARY KEY AUTOINCREMENT, ts INTEGER NOT NULL,
		ticket TEXT NOT NULL DEFAULT '', kind TEXT NOT NULL, detail TEXT NOT NULL DEFAULT '');`,

	`CREATE TABLE native_events(
		provider TEXT NOT NULL, parent TEXT NOT NULL, subagent TEXT NOT NULL, event TEXT NOT NULL,
		kind TEXT NOT NULL, ts INTEGER NOT NULL, acp_session TEXT NOT NULL DEFAULT '',
		PRIMARY KEY(provider, parent, subagent, event));
	CREATE INDEX native_parent ON native_events(provider, parent);
	CREATE INDEX native_ts ON native_events(ts);`,

	`CREATE TABLE quota(
		provider TEXT NOT NULL, pool TEXT NOT NULL, percent INTEGER NOT NULL,
		recorded_at INTEGER NOT NULL, expires_at INTEGER NOT NULL,
		PRIMARY KEY(provider, pool));`,

	`ALTER TABLE tickets ADD COLUMN closed_at INTEGER NOT NULL DEFAULT 0;
	UPDATE tickets SET closed_at = CAST(strftime('%s', 'now') AS INTEGER) * 1000 WHERE state IN ('closed','failed','dropped');`,

	`CREATE INDEX events_ticket ON events(ticket, ts);
	CREATE INDEX deps_on ON deps(on_id);`,

	`CREATE TABLE activity(
		ticket TEXT PRIMARY KEY, attempt TEXT NOT NULL, state TEXT NOT NULL,
		event TEXT NOT NULL DEFAULT '', ts INTEGER NOT NULL);`,

	`CREATE TABLE messages(
		id INTEGER PRIMARY KEY AUTOINCREMENT, ticket TEXT NOT NULL, attempt TEXT NOT NULL,
		sender TEXT NOT NULL DEFAULT '', text TEXT NOT NULL, state TEXT NOT NULL,
		reason TEXT NOT NULL DEFAULT '', created INTEGER NOT NULL, updated INTEGER NOT NULL);
	CREATE INDEX messages_ticket ON messages(ticket, state, id);`,

	`ALTER TABLE tickets ADD COLUMN wanted_provider TEXT NOT NULL DEFAULT '';`,

	`CREATE TABLE schedules(
		name TEXT PRIMARY KEY, owner TEXT NOT NULL, every_ms INTEGER NOT NULL, next_run INTEGER NOT NULL,
		last_ticket TEXT NOT NULL DEFAULT '', brief TEXT NOT NULL);`,

	`ALTER TABLE tickets ADD COLUMN goal TEXT NOT NULL DEFAULT '';`,

	`ALTER TABLE schedules ADD COLUMN last_error TEXT NOT NULL DEFAULT '';`,

	`ALTER TABLE tickets ADD COLUMN held INTEGER NOT NULL DEFAULT 0;
	CREATE TABLE control(key TEXT PRIMARY KEY, value TEXT NOT NULL);`,

	`ALTER TABLE activity ADD COLUMN tool TEXT NOT NULL DEFAULT '';
	CREATE TABLE agent_activity(
		birth TEXT PRIMARY KEY, provider TEXT NOT NULL, state TEXT NOT NULL,
		folder TEXT NOT NULL DEFAULT '', tool TEXT NOT NULL DEFAULT '', ts INTEGER NOT NULL);`,

	`ALTER TABLE tickets ADD COLUMN allow TEXT NOT NULL DEFAULT '';`,
}

func (s *Store) migrate(ctx context.Context) error {
	var cur int
	if err := s.db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&cur); err != nil {
		return err
	}
	if cur > len(migrations) {
		return fmt.Errorf("%w: have %d, support %d", ErrUnknownSchema, cur, len(migrations))
	}
	if cur == len(migrations) {
		return nil
	}
	return s.Tx(ctx, func(tx *Tx) error {

		var v int
		if err := tx.q.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&v); err != nil {
			return err
		}
		if v > len(migrations) {
			return fmt.Errorf("%w: have %d, support %d", ErrUnknownSchema, v, len(migrations))
		}
		for i := v; i < len(migrations); i++ {
			if _, err := tx.q.ExecContext(ctx, migrations[i]); err != nil {
				return fmt.Errorf("migration %d: %w", i+1, err)
			}
		}
		_, err := tx.q.ExecContext(ctx, `PRAGMA user_version = `+strconv.Itoa(len(migrations)))
		return err
	})
}

func retryBusy(ctx context.Context, fn func(context.Context) error) error {
	deadline := time.Now().Add(constants.STORE_BUSY_WAIT)
	for {
		err := fn(ctx)
		var se *sqlite.Error
		if !errors.As(err, &se) || se.Code()&0xff != sqlite3.SQLITE_BUSY || ctx.Err() != nil || time.Now().After(deadline) {
			return err
		}
		time.Sleep(constants.STORE_BUSY_RETRY)
	}
}
