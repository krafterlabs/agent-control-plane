package scheduler

import (
	"context"
	"fmt"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"acp/internal/config"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal/fake"
)

func benchScheduler(b *testing.B, queued int) *Scheduler {
	b.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(b.TempDir(), "acp.db"))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { st.Close() })
	rules, err := config.Parse([]byte("providers:\n  claude: {max_sessions: 1000}\n"))
	if err != nil {
		b.Fatal(err)
	}
	now := time.Unix(1_700_000_000, 0)
	var n atomic.Int64
	s := &Scheduler{Store: st, Host: fake.New(), Rules: rules, Argv: noopArgv,
		Now: func() time.Time { return now }, NewID: func() string { return fmt.Sprintf("%05d", n.Add(1)) }}
	for i := 0; i < queued; i++ {
		br := task.Brief{Role: "implementer", Text: "do it", Name: "n", Scope: task.Scope{Paths: []string{fmt.Sprintf("pkg%d/**", i)}}}
		if _, _, err := s.Submit(ctx, SubmitRequest{Brief: br, Owner: "bench"}); err != nil {
			b.Fatal(err)
		}
	}
	return s
}

func BenchmarkTickAdmitting(b *testing.B) {
	for _, n := range []int{10, 100} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			ctx := context.Background()
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				s := benchScheduler(b, n)
				b.StartTimer()
				got, err := s.Tick(ctx)
				if err != nil || len(got) != n {
					b.Fatalf("admitted %d of %d: %v", len(got), n, err)
				}
			}
		})
	}
}

func BenchmarkTickNothingToAdmit(b *testing.B) {
	ctx := context.Background()
	s := benchScheduler(b, 0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.Tick(ctx); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPreview(b *testing.B) {
	ctx := context.Background()
	s := benchScheduler(b, 100)
	br := task.Brief{Role: "implementer", Text: "x", Scope: task.Scope{Paths: []string{"a/**"}}, Scores: task.Scores{Scope: 2, Uncertainty: 1, Impact: 1, Reasons: map[string]string{"scope": "two files", "uncertainty": "some", "impact": "local"}}}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.Preview(ctx, br, nil); err != nil {
			b.Fatal(err)
		}
	}
}
