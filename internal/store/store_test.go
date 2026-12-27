package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"acp/internal/task"
)

func open(t *testing.T) (*Store, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "acp.db")
	s, err := Open(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, p
}

func mk(id, receipt string) task.Ticket {
	return task.Ticket{ID: id, Receipt: receipt, Brief: task.Brief{Role: "implementer", Text: "x", Priority: task.PriorityHigh,
		Scope: task.Scope{Paths: []string{"a/**"}}, Scores: task.Scores{Scope: 2}}}
}

func TestSubmitIdempotentAndRoundTrip(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	err := s.Tx(ctx, func(tx *Tx) error {
		a, created, err := tx.Submit(mk("T1", "r1"))
		if err != nil || !created || a.Arrival != 1 {
			return fmt.Errorf("first: %+v %v %v", a, created, err)
		}
		b, created, err := tx.Submit(mk("T-other", "r1"))
		if err != nil || created || b.ID != "T1" {
			return fmt.Errorf("retry: %+v %v %v", b, created, err)
		}
		ro := mk("T2", "r2")
		ro.Brief.Scope = task.Scope{Paths: []string{}}
		if _, _, err := tx.Submit(ro); err != nil {
			return err
		}
		om := mk("T3", "r3")
		om.Brief.Scope = task.Scope{}
		_, _, err = tx.Submit(om)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	s.View(ctx, func(tx *Tx) error {
		t2, _ := tx.Get("T2")
		t3, _ := tx.Get("T3")
		t1, _ := tx.Get("T1")
		if !t2.Brief.Scope.ReadOnly() || !t3.Brief.Scope.Unbounded() || t1.Brief.Scope.Paths[0] != "a/**" {
			t.Errorf("scope round trip: %+v %+v", t2.Brief.Scope, t3.Brief.Scope)
		}
		if t1.Brief.Scores.Scope != 2 || t1.Brief.Priority != task.PriorityHigh {
			t.Error("fields lost")
		}
		return nil
	})
}

func TestMoveCAS(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	s.Tx(ctx, func(tx *Tx) error { _, _, err := tx.Submit(mk("T1", "r1")); return err })
	err := s.Tx(ctx, func(tx *Tx) error { return tx.Move("T1", task.Queued, task.Closed, "") })
	if !errors.Is(err, task.ErrBadTransition) {
		t.Errorf("bad transition: %v", err)
	}
	if err := s.Tx(ctx, func(tx *Tx) error { return tx.Reserve("T1", "att1", "claude", "balanced", time.Now()) }); err != nil {
		t.Fatal(err)
	}
	err = s.Tx(ctx, func(tx *Tx) error { return tx.Reserve("T1", "att2", "claude", "balanced", time.Now()) })
	if err == nil {
		t.Error("double reserve")
	}
	err = s.Tx(ctx, func(tx *Tx) error { return tx.Move("T1", task.Queued, task.Reserved, "") })
	if !errors.Is(err, ErrConflict) {
		t.Errorf("stale CAS: %v", err)
	}
}

func TestUnknownSchemaRejected(t *testing.T) {
	_, p := open(t)

	s2, _ := Open(context.Background(), p)
	s2.db.Exec(fmt.Sprintf("PRAGMA user_version = %d", SchemaVersion()+5))
	s2.Close()
	if _, err := Open(context.Background(), p); !errors.Is(err, ErrUnknownSchema) {
		t.Fatalf("got %v", err)
	}
}

func TestConcurrentWritersAcrossHandles(t *testing.T) {
	_, p := open(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	errs := make(chan error, 40)
	for h := 0; h < 4; h++ {
		wg.Add(1)
		go func(h int) {
			defer wg.Done()
			s, err := Open(ctx, p)
			if err != nil {
				errs <- err
				return
			}
			defer s.Close()
			for i := 0; i < 10; i++ {
				errs <- s.Tx(ctx, func(tx *Tx) error {
					_, _, err := tx.Submit(mk(fmt.Sprintf("T%d-%d", h, i), fmt.Sprintf("r%d-%d", h, i)))
					return err
				})
			}
		}(h)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	s, _ := Open(ctx, p)
	defer s.Close()
	s.View(ctx, func(tx *Tx) error {
		all, _ := tx.List()
		if len(all) != 40 {
			t.Errorf("got %d tickets", len(all))
		}
		seen := map[int64]bool{}
		for _, a := range all {
			if seen[a.Arrival] {
				t.Errorf("duplicate arrival %d", a.Arrival)
			}
			seen[a.Arrival] = true
		}
		return nil
	})
}

func TestSessions(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	s.Tx(ctx, func(tx *Tx) error {
		return tx.PutSession(Session{ID: "s1", Role: "driver", Locator: "%1", Birth: "100", Attempt: "a"})
	})
	s.View(ctx, func(tx *Tx) error {
		g, err := tx.GetSession("s1")
		if err != nil || g.Birth != "100" {
			t.Error(g, err)
		}
		if _, err := tx.GetSession("zz"); !errors.Is(err, ErrNotFound) {
			t.Error(err)
		}
		return nil
	})
}

func TestNativeDedupeAndMigrationFromV1(t *testing.T) {
	ctx := context.Background()
	p := filepath.Join(t.TempDir(), "old.db")

	s, err := Open(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	s.db.Exec(`DROP INDEX events_ticket`)
	s.db.Exec(`DROP INDEX deps_on`)
	s.db.Exec(`DROP TABLE native_events`)
	s.db.Exec(`DROP TABLE quota`)
	s.db.Exec(`DROP TABLE activity`)
	s.db.Exec(`DROP TABLE messages`)
	s.db.Exec(`DROP TABLE schedules`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN goal`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN held`)
	s.db.Exec(`DROP TABLE control`)
	s.db.Exec(`DROP TABLE agent_activity`)
	s.db.Exec(`ALTER TABLE activity DROP COLUMN tool`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN closed_at`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN wanted_provider`)
	s.db.Exec(`ALTER TABLE tickets DROP COLUMN allow`)
	s.db.Exec(`PRAGMA user_version = 1`)
	s.Close()
	s, err = Open(ctx, p)
	if err != nil {
		t.Fatalf("v1 -> v2 migration: %v", err)
	}
	defer s.Close()
	e := NativeEvent{Provider: "claude", Parent: "p", Subagent: "s", Event: "e", Kind: "start", TS: time.Now()}
	s.Tx(ctx, func(tx *Tx) error {
		a, _ := tx.RecordNative(e)
		b, _ := tx.RecordNative(e)
		if !a || b {
			t.Errorf("dedupe: %v %v", a, b)
		}
		return nil
	})
}

func TestLedgerIsPrivateAndNativeEventsExpire(t *testing.T) {
	ctx := context.Background()
	p := filepath.Join(t.TempDir(), "a.db")
	s, err := Open(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.Tx(ctx, func(tx *Tx) error { _, _, err := tx.Submit(mk("T1", "r1")); return err })
	for _, f := range []string{p, p + "-wal", p + "-shm"} {
		if fi, err := os.Stat(f); err == nil && fi.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s is readable by others: %v", f, fi.Mode().Perm())
		}
	}
	old := NativeEvent{Provider: "c", Parent: "p", Subagent: "old", Event: "e1", Kind: "start", TS: time.Now().Add(-30 * 24 * time.Hour)}
	s.Tx(ctx, func(tx *Tx) error { _, err := tx.RecordNative(old); return err })
	fresh := NativeEvent{Provider: "c", Parent: "p", Subagent: "new", Event: "e2", Kind: "start", TS: time.Now()}
	s.Tx(ctx, func(tx *Tx) error { _, err := tx.RecordNative(fresh); return err })
	s.View(ctx, func(tx *Tx) error {
		evs, _ := tx.NativeEvents()
		if len(evs) != 1 || evs[0].Subagent != "new" {
			t.Errorf("old events not pruned: %+v", evs)
		}
		return nil
	})
}

func TestQuotaRoundTripAndExpiry(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	now := time.Now()
	s.Tx(ctx, func(tx *Tx) error {
		if err := tx.PutQuota("claude", "seven_day", 40, now, now.Add(time.Hour)); err != nil {
			return err
		}
		if err := tx.PutQuota("claude", "five_hour", 70, now, now.Add(time.Hour)); err != nil {
			return err
		}
		if err := tx.PutQuota("claude", "weekly", 99, now, now.Add(time.Hour)); err != nil {
			return err
		}
		if err := tx.PutQuota("claude", "seven_day_sonnet", 95, now, now.Add(time.Hour)); err != nil {
			return err
		}
		return tx.PutQuota("codex", "seven_day", 10, now.Add(-2*time.Hour), now.Add(-time.Hour))
	})
	s.View(ctx, func(tx *Tx) error {
		q, err := tx.Quotas(now)
		if err != nil || len(q) != 3 {
			t.Fatalf("%+v %v", q, err)
		}
		m := MaxQuota(q)
		if m["claude"] != 70 || len(m) != 1 {
			t.Errorf("max across pools, expired dropped: %v", m)
		}
		return nil
	})
	if err := s.Tx(ctx, func(tx *Tx) error { return tx.PutQuota("x", "p", 101, now, now) }); err == nil {
		t.Error("percent over 100 accepted")
	}
}

func TestReadersAreNotBlockedByAWriter(t *testing.T) {
	ctx := context.Background()
	s, _ := open(t)
	hold, started := make(chan struct{}), make(chan struct{})
	go s.Tx(ctx, func(tx *Tx) error { close(started); <-hold; return nil })
	<-started
	done := make(chan error, 1)
	go func() { done <- s.View(ctx, func(tx *Tx) error { _, err := tx.List(); return err }) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a read waited for the open write transaction")
	}
	close(hold)
}

func TestOpenKeepsPathsWithURIMetacharacters(t *testing.T) {
	for _, name := range []string{"a?b", "a#b", "a%20b"} {
		dir := filepath.Join(t.TempDir(), name)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, "acp.db")
		s, err := Open(context.Background(), p)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		err = s.Tx(context.Background(), func(tx *Tx) error { _, _, err := tx.Submit(mk("T1", "r1")); return err })
		s.Close()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		fi, err := os.Stat(p)
		if err != nil || fi.Size() == 0 {
			t.Fatalf("%s: ledger not written at %s (%v)", name, p, err)
		}
		entries, _ := os.ReadDir(filepath.Dir(dir))
		if len(entries) != 1 {
			t.Fatalf("%s: stray files beside the state dir: %v", name, entries)
		}
	}
}

func TestEventQueriesUseIndexes(t *testing.T) {
	s, _ := open(t)
	queries := []string{
		`SELECT seq,ticket,kind,detail FROM events WHERE ticket=? ORDER BY seq`,
		`SELECT ticket, MAX(ts) FROM events WHERE ticket != '' GROUP BY ticket`,
		`DELETE FROM events WHERE ticket=?`,
		`DELETE FROM deps WHERE ticket_id=?1 OR on_id=?1`,
	}
	for _, q := range queries {
		rows, err := s.db.Query(`EXPLAIN QUERY PLAN `+q, "T1")
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		var plan []string
		for rows.Next() {
			var id, parent, notused int
			var detail string
			if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
				t.Fatal(err)
			}
			plan = append(plan, detail)
		}
		rows.Close()
		for _, step := range plan {
			if strings.HasPrefix(step, "SCAN ") && !strings.Contains(step, "INDEX") {
				t.Errorf("%s: full table scan: %v", q, plan)
			}
		}
	}
}

func TestOpenAcceptsARelativePath(t *testing.T) {
	t.Chdir(t.TempDir())
	s, err := Open(context.Background(), "rel.db")
	if err != nil {
		t.Fatalf("relative ledger path: %v", err)
	}
	s.Close()
	if _, err := os.Stat("rel.db"); err != nil {
		t.Fatal(err)
	}
}

func TestCorruptTicketColumnsAreReported(t *testing.T) {
	for _, col := range []string{"scope", "scores", "after_ids"} {
		s, path := open(t)
		ctx := context.Background()
		if err := s.Tx(ctx, func(tx *Tx) error { _, _, err := tx.Submit(mk("T1", "r1")); return err }); err != nil {
			t.Fatal(err)
		}
		_ = path
		if err := s.Tx(ctx, func(tx *Tx) error {
			_, err := tx.q.ExecContext(ctx, `UPDATE tickets SET `+col+`='{broken'`)
			return err
		}); err != nil {
			t.Fatal(col, err)
		}
		if err := s.View(ctx, func(tx *Tx) error { _, err := tx.List(); return err }); err == nil {
			t.Errorf("%s: corrupt JSON ignored", col)
		}
	}
}

func TestOpenFailsWhenTheLedgerModeCannotBeSet(t *testing.T) {
	_, err := Open(context.Background(), filepath.Join(t.TempDir(), "missing", "acp.db"))
	var pe *os.PathError
	if !errors.As(err, &pe) || pe.Op != "chmod" {
		t.Fatalf("got %v", err)
	}
}

func TestConcurrentFirstOpens(t *testing.T) {
	for round := 0; round < 20; round++ {
		path := filepath.Join(t.TempDir(), "acp.db")
		start := make(chan struct{})
		errs := make(chan error, 8)
		for i := 0; i < cap(errs); i++ {
			go func() {
				<-start
				s, err := Open(context.Background(), path)
				if err == nil {
					s.Close()
				}
				errs <- err
			}()
		}
		close(start)
		for i := 0; i < cap(errs); i++ {
			if err := <-errs; err != nil {
				t.Errorf("round %d: %v", round, err)
			}
		}
		if t.Failed() {
			return
		}
	}
}
