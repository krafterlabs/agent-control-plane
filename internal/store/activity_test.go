package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestActivityKeepsTheLatestReadingPerTicket(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	t0 := time.UnixMilli(1_700_000_000_000)
	rows := []ActivityRow{
		{Ticket: "T1", Attempt: "a1", State: "working", Event: "turn-start", TS: t0},
		{Ticket: "T1", Attempt: "a1", State: "idle", Event: "turn-end", TS: t0.Add(time.Second)},
		{Ticket: "T2", Attempt: "b1", State: "waiting_input", Event: "needs-input", TS: t0},
	}
	for _, r := range rows {
		if err := s.Tx(ctx, func(tx *Tx) error { return tx.PutActivity(r) }); err != nil {
			t.Fatal(err)
		}
	}
	var got map[string]ActivityRow
	if err := s.View(ctx, func(tx *Tx) (err error) { got, err = tx.Activities(); return }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want one row per ticket, got %+v", got)
	}
	if r := got["T1"]; r.State != "idle" || r.Event != "turn-end" || !r.TS.Equal(t0.Add(time.Second)) || r.Attempt != "a1" {
		t.Fatalf("T1 %+v", r)
	}
	if r := got["T2"]; r.State != "waiting_input" {
		t.Fatalf("T2 %+v", r)
	}
}

func TestActivityRejectsUnknownStates(t *testing.T) {
	s, _ := open(t)
	err := s.Tx(context.Background(), func(tx *Tx) error {
		return tx.PutActivity(ActivityRow{Ticket: "T1", Attempt: "a", State: "sleeping", TS: time.Now()})
	})
	if err == nil {
		t.Fatal("an unknown activity state was stored")
	}
}

func TestMigrationFromV5AddsActivityAndStaysPrivate(t *testing.T) {
	ctx := context.Background()
	p := filepath.Join(t.TempDir(), "v4.db")
	s, err := Open(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	s.db.Exec(`DROP TABLE activity`)
	s.db.Exec(`DROP TABLE messages`)
	s.db.Exec(`DROP TABLE schedules`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN goal`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN held`)
	s.db.Exec(`DROP TABLE control`)
	s.db.Exec(`DROP TABLE agent_activity`)
	s.db.Exec(`ALTER TABLE activity DROP COLUMN tool`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN wanted_provider`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN allow`)
	s.db.Exec(`PRAGMA user_version = 5`)
	s.Close()
	s, err = Open(ctx, p)
	if err != nil {
		t.Fatalf("v5 -> v6 migration: %v", err)
	}
	defer s.Close()
	if err := s.Tx(ctx, func(tx *Tx) error {
		return tx.PutActivity(ActivityRow{Ticket: "T1", Attempt: "a", State: "idle", Event: "turn-end", TS: time.Now()})
	}); err != nil {
		t.Fatalf("activity after migration: %v", err)
	}
	for _, f := range []string{p, p + "-wal", p + "-shm"} {
		fi, err := os.Stat(f)
		if err != nil {
			continue
		}
		if fi.Mode().Perm() != 0o600 {
			t.Errorf("%s mode %v, want 0600", f, fi.Mode().Perm())
		}
	}
}

func TestPruneDropsActivityOfPrunedTickets(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	old := time.Now().Add(-48 * time.Hour)
	s.Tx(ctx, func(tx *Tx) error {
		if _, _, err := tx.Submit(mk("T1", "r1")); err != nil {
			return err
		}
		if err := tx.PutActivity(ActivityRow{Ticket: "T1", Attempt: "a", State: "idle", Event: "turn-end", TS: old}); err != nil {
			return err
		}
		_, err := tx.q.ExecContext(ctx, `UPDATE tickets SET state='closed', closed_at=? WHERE id='T1'`, old.UnixMilli())
		return err
	})
	var pruned []string
	s.Tx(ctx, func(tx *Tx) (err error) { pruned, err = tx.PruneEnded(time.Now().Add(-time.Hour)); return })
	if len(pruned) != 1 {
		t.Fatalf("pruned %v", pruned)
	}
	var got map[string]ActivityRow
	s.View(ctx, func(tx *Tx) (err error) { got, err = tx.Activities(); return })
	if len(got) != 0 {
		t.Fatalf("activity of a pruned ticket survived: %+v", got)
	}
}

func TestActivityIgnoresAReadingOlderThanTheStoredOne(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	t0 := time.UnixMilli(1_700_000_000_000)
	for _, r := range []ActivityRow{
		{Ticket: "T1", Attempt: "a", State: "idle", Event: "turn-end", TS: t0.Add(time.Second)},
		{Ticket: "T1", Attempt: "a", State: "working", Event: "turn-start", TS: t0},
	} {
		s.Tx(ctx, func(tx *Tx) error { return tx.PutActivity(r) })
	}
	var got map[string]ActivityRow
	s.View(ctx, func(tx *Tx) (err error) { got, err = tx.Activities(); return })
	if got["T1"].State != "idle" {
		t.Fatalf("a late, older reading replaced a newer one: %+v", got["T1"])
	}
}

func TestAgentActivityKeepsTheNewestAndPrunesOld(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "l.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now()
	for _, r := range []AgentRow{
		{Birth: "old", State: "idle", TS: now.Add(-48 * time.Hour)},
		{Birth: "a", State: "working", Folder: "shop", TS: now.Add(-time.Minute)},
		{Birth: "a", State: "idle", TS: now},
		{Birth: "a", State: "working", TS: now.Add(-time.Second)},
	} {
		if err := s.Tx(ctx, func(tx *Tx) error { return tx.PutAgentActivity(r) }); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Tx(ctx, func(tx *Tx) error { return tx.PutAgentActivity(AgentRow{Birth: "x", State: "asleep", TS: now}) }); err == nil {
		t.Fatal("an unknown state was stored")
	}
	var got map[string]AgentRow
	if err := s.View(ctx, func(tx *Tx) (err error) { got, err = tx.AgentActivities(); return }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got["a"].State != "idle" || got["a"].Folder != "shop" {
		t.Fatalf("%+v", got)
	}
}

func TestAnOpenQuestionOutlivesTheDayOldRows(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "l.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now()
	for _, r := range []AgentRow{
		{Birth: "friday", State: "waiting_input", TS: now.Add(-60 * time.Hour)},
		{Birth: "new", State: "working", TS: now},
	} {
		if err := s.Tx(ctx, func(tx *Tx) error { return tx.PutAgentActivity(r) }); err != nil {
			t.Fatal(err)
		}
	}
	var got map[string]AgentRow
	if err := s.View(ctx, func(tx *Tx) (err error) { got, err = tx.AgentActivities(); return }); err != nil {
		t.Fatal(err)
	}
	if got["friday"].State != "waiting_input" {
		t.Fatalf("%+v", got)
	}
}
