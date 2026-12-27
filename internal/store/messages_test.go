package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"acp/internal/constants"
)

func TestMessagesAreClaimedOnceAndFinished(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	now := time.UnixMilli(1_700_000_000_000)
	var id int64
	err := s.Tx(ctx, func(tx *Tx) (err error) {
		id, err = tx.AddMessage(MessageRow{Ticket: "T1", Attempt: "a1", Sender: "orch", Text: "use the v2 API", Created: now})
		return
	})
	if err != nil || id == 0 {
		t.Fatalf("add: %d %v", id, err)
	}
	claim := func() error { return s.Tx(ctx, func(tx *Tx) error { return tx.ClaimMessage(id, now) }) }
	if err := claim(); err != nil {
		t.Fatalf("first claim: %v", err)
	}
	if err := claim(); !errors.Is(err, ErrConflict) {
		t.Fatalf("a second claim must lose, got %v", err)
	}
	if err := s.Tx(ctx, func(tx *Tx) error { return tx.FinishMessage(id, constants.MESSAGE_DELIVERED, "", now) }); err != nil {
		t.Fatal(err)
	}
	if err := s.Tx(ctx, func(tx *Tx) error { return tx.FinishMessage(id, constants.MESSAGE_FAILED, "x", now) }); !errors.Is(err, ErrConflict) {
		t.Fatalf("a finished message changed again: %v", err)
	}
	var ms []MessageRow
	s.View(ctx, func(tx *Tx) (err error) { ms, err = tx.Messages(""); return })
	if len(ms) != 1 || ms[0].State != constants.MESSAGE_DELIVERED || ms[0].Text != "use the v2 API" || ms[0].Sender != "orch" {
		t.Fatalf("%+v", ms)
	}
}

func TestPendingMessagesAreOldestFirstPerTicket(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	now := time.UnixMilli(1_700_000_000_000)
	s.Tx(ctx, func(tx *Tx) error {
		for i, tk := range []string{"T1", "T2", "T1"} {
			if _, err := tx.AddMessage(MessageRow{Ticket: tk, Attempt: "a", Text: tk, Created: now.Add(time.Duration(i) * time.Second)}); err != nil {
				return err
			}
		}
		return nil
	})
	var ms []MessageRow
	s.View(ctx, func(tx *Tx) (err error) { ms, err = tx.Messages("T1"); return })
	if len(ms) != 2 || !ms[0].Created.Before(ms[1].Created) || ms[0].State != constants.MESSAGE_PENDING {
		t.Fatalf("%+v", ms)
	}
}

func TestMigrationFromV6AddsMessages(t *testing.T) {
	ctx := context.Background()
	s, p := open(t)
	s.db.Exec(`DROP TABLE messages`)
	s.db.Exec(`DROP TABLE schedules`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN goal`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN held`)
	s.db.Exec(`DROP TABLE control`)
	s.db.Exec(`DROP TABLE agent_activity`)
	s.db.Exec(`ALTER TABLE activity DROP COLUMN tool`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN wanted_provider`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN allow`)
	s.db.Exec(`PRAGMA user_version = 6`)
	s.Close()
	s2, err := Open(ctx, p)
	if err != nil {
		t.Fatalf("v6 -> v7: %v", err)
	}
	defer s2.Close()
	if SchemaVersion() != 14 {
		t.Fatalf("schema %d", SchemaVersion())
	}
	if err := s2.Tx(ctx, func(tx *Tx) error {
		_, err := tx.AddMessage(MessageRow{Ticket: "T", Attempt: "a", Text: "x", Created: time.Now()})
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestPruneDropsMessagesOfPrunedTickets(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	old := time.Now().Add(-48 * time.Hour)
	s.Tx(ctx, func(tx *Tx) error {
		if _, _, err := tx.Submit(mk("T1", "r1")); err != nil {
			return err
		}
		if _, err := tx.AddMessage(MessageRow{Ticket: "T1", Attempt: "a", Text: "x", Created: old}); err != nil {
			return err
		}
		_, err := tx.q.ExecContext(ctx, `UPDATE tickets SET state='closed', closed_at=? WHERE id='T1'`, old.UnixMilli())
		return err
	})
	s.Tx(ctx, func(tx *Tx) error { _, err := tx.PruneEnded(time.Now().Add(-time.Hour)); return err })
	var ms []MessageRow
	s.View(ctx, func(tx *Tx) (err error) { ms, err = tx.Messages(""); return })
	if len(ms) != 0 {
		t.Fatalf("messages of a pruned ticket survived: %+v", ms)
	}
}

func TestPendingMessagesSkipFinishedHistory(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	now := time.UnixMilli(1_700_000_000_000)
	var done int64
	s.Tx(ctx, func(tx *Tx) (err error) {
		if done, err = tx.AddMessage(MessageRow{Ticket: "T1", Attempt: "a", Text: "old", Created: now}); err != nil {
			return err
		}
		if err = tx.ClaimMessage(done, now); err != nil {
			return err
		}
		if err = tx.FinishMessage(done, constants.MESSAGE_DELIVERED, "", now); err != nil {
			return err
		}
		for _, tk := range []string{"T2", "T1"} {
			if _, err = tx.AddMessage(MessageRow{Ticket: tk, Attempt: "a", Text: tk, Created: now}); err != nil {
				return err
			}
		}
		return nil
	})
	var ms []MessageRow
	if err := s.View(ctx, func(tx *Tx) (err error) { ms, err = tx.PendingMessages(); return }); err != nil {
		t.Fatal(err)
	}
	if len(ms) != 2 || ms[0].Ticket != "T2" || ms[1].Ticket != "T1" || ms[0].State != constants.MESSAGE_PENDING {
		t.Fatalf("%+v", ms)
	}
}
