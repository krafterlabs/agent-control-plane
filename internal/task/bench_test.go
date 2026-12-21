package task

import (
	"fmt"
	"testing"
)

func BenchmarkOverlapsAgainstLeases(b *testing.B) {
	for _, n := range []int{100, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			leases := make([]Brief, n)
			for i := range leases {
				leases[i] = Brief{CWD: "/repo", Scope: Scope{Paths: []string{fmt.Sprintf("pkg%d/sub/**", i), fmt.Sprintf("docs/page%d.md", i)}}}
			}
			candidate := Brief{CWD: "/repo", Scope: Scope{Paths: []string{"pkg-new/**", "internal/store/*.go"}}}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for _, l := range leases {
					Overlaps(candidate, l)
				}
			}
		})
	}
}

func chain(n int) Graph {
	g := Graph{}
	for i := 1; i < n; i++ {
		g[fmt.Sprintf("T%04d", i)] = []string{fmt.Sprintf("T%04d", i-1)}
	}
	return g
}

func BenchmarkDependentsClosure(b *testing.B) {
	for _, n := range []int{100, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			g := chain(n)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if got := g.Dependents("T0000"); len(got) != n-1 {
					b.Fatalf("closure %d", len(got))
				}
			}
		})
	}
}

func BenchmarkWouldCycle(b *testing.B) {
	g := chain(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := g.WouldCycle("T0999", []string{"T0000"}); err != nil {
			b.Fatal(err)
		}
	}
}
