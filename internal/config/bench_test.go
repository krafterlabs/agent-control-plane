package config

import "testing"

func BenchmarkParseDefaults(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Parse(nil); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseWithOverride(b *testing.B) {
	user := []byte("providers:\n  claude: {max_sessions: 5}\nmodels:\n  operator_review_model: some-model\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Parse(user); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRoute(b *testing.B) {
	r, err := Defaults()
	if err != nil {
		b.Fatal(err)
	}
	for name, in := range map[string]RouteInput{
		"small":   {Role: "implementer", Scores: sc(1, 0, 0, 0)},
		"complex": {Role: "implementer", Scores: sc(3, 3, 1, 0), Quota: map[string]int{"claude": 40}, Live: map[string]int{"claude": 1}},
		"skips":   {Role: "reviewer", Scores: sc(1, 0, 0, 0), Live: map[string]int{"codex": 2}},
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := r.Route(in); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
