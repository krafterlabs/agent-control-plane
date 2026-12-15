package store

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"acp/internal/task"
)

func benchStore(b *testing.B) *Store {
	b.Helper()
	s, err := Open(context.Background(), filepath.Join(b.TempDir(), "acp.db"))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { s.Close() })
	return s
}

func benchTicket(i int) task.Ticket {
	return task.Ticket{
		ID:      fmt.Sprintf("T%06d", i),
		Receipt: fmt.Sprintf("rcpt-%06d", i),
		Owner:   "bench",
		Brief:   task.Brief{Role: "implementer", Text: "do it", Name: "n", Scope: task.Scope{Paths: []string{fmt.Sprintf("pkg%d/**", i)}}},
	}
}

func seed(b *testing.B, s *Store, n int) {
	b.Helper()
	err := s.Tx(context.Background(), func(tx *Tx) error {
		for i := 0; i < n; i++ {
			if _, _, err := tx.Submit(benchTicket(i)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		b.Fatal(err)
	}
}

func BenchmarkSubmitTx(b *testing.B) {
	ctx := context.Background()
	s := benchStore(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tk := benchTicket(i)
		if err := s.Tx(ctx, func(tx *Tx) error { _, _, err := tx.Submit(tk); return err }); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkList(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			ctx := context.Background()
			s := benchStore(b)
			seed(b, s, n)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := s.View(ctx, func(tx *Tx) error { _, err := tx.List(); return err }); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkListQueuedOnly(b *testing.B) {
	ctx := context.Background()
	s := benchStore(b)
	seed(b, s, 10000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := s.View(ctx, func(tx *Tx) error { _, err := tx.List(task.Queued); return err }); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkReadDuringWrites(b *testing.B) {
	ctx := context.Background()
	s := benchStore(b)
	seed(b, s, 1000)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1000; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			tk := benchTicket(i)
			s.Tx(ctx, func(tx *Tx) error { _, _, err := tx.Submit(tk); return err })
		}
	}()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := s.View(ctx, func(tx *Tx) error { _, err := tx.Get("T000500"); return err }); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	close(stop)
	wg.Wait()
}
