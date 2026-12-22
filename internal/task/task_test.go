package task

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func sc(p ...string) Scope { return Scope{Paths: append([]string{}, p...)} }

func TestOverlaps(t *testing.T) {
	cases := []struct {
		name string
		a, b Scope
		want bool
	}{
		{"omitted vs literal", Scope{}, sc("a"), true},
		{"omitted vs omitted", Scope{}, Scope{}, true},
		{"read-only vs omitted", sc(), Scope{}, false},
		{"read-only vs read-only", sc(), sc(), false},
		{"same literal", sc("a/b.go"), sc("a/b.go"), true},
		{"disjoint literals", sc("a/b.go"), sc("a/c.go"), false},
		{"sibling prefix not component", sc("a/b"), sc("a/bc"), false},
		{"dir contains file", sc("a"), sc("a/x.go"), true},
		{"glob contains file", sc("a/**"), sc("a/b/c.go"), true},
		{"glob vs sibling prefix", sc("a/**"), sc("ab/c.go"), false},
		{"glob vs glob nested", sc("a/**"), sc("a/b/**"), true},
		{"glob vs glob disjoint", sc("a/**"), sc("b/**"), false},
		{"alias dot-slash", sc("./a//b.go"), sc("a/b.go"), true},
		{"alias dotdot", sc("a/x/../b.go"), sc("a/b.go"), true},
		{"root glob", sc("**"), sc("z/y"), true},
		{"multi path one overlap", sc("a", "b"), sc("c", "b/x"), true},
		{"invalid conservative", sc("a/*/b"), sc("zzz"), true},
	}
	for _, c := range cases {
		if got := Overlaps(Brief{Scope: c.a}, Brief{Scope: c.b}); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
		if got := Overlaps(Brief{Scope: c.b}, Brief{Scope: c.a}); got != c.want {
			t.Errorf("%s (reversed): got %v want %v", c.name, got, c.want)
		}
	}
}

func TestBriefValidate(t *testing.T) {
	ok := Brief{Role: "implementer", Text: "x", Scope: sc("a/**"),
		Scores: Scores{Scope: 2, Reasons: map[string]string{"scope": "two files"}}}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := ok
	bad.Scores.Reasons = nil
	if bad.Validate() == nil {
		t.Error("missing reason accepted")
	}
	bad = ok
	bad.Scores.Impact = 4
	if bad.Validate() == nil {
		t.Error("out of range accepted")
	}
	bad = ok
	bad.Scope = sc("../etc")
	if bad.Validate() == nil {
		t.Error("escaping path accepted")
	}
	if (Brief{}).Validate() == nil {
		t.Error("empty brief accepted")
	}
}

func TestTransitions(t *testing.T) {
	good := [][2]State{{Queued, Reserved}, {Reserved, Running}, {Running, Reported}, {Reported, Closed}, {Reserved, Uncertain}, {Uncertain, Running}, {Failed, Queued}}
	for _, g := range good {
		if _, err := Transition(g[0], g[1]); err != nil {
			t.Errorf("%v: %v", g, err)
		}
	}
	bad := [][2]State{{Queued, Running}, {Queued, Closed}, {Dropped, Queued}, {Closed, Running}}
	for _, g := range bad {
		if _, err := Transition(g[0], g[1]); !errors.Is(err, ErrBadTransition) {
			t.Errorf("%v accepted", g)
		}
	}
	for s := range transitions {
		holds := s == Reserved || s == Running || s == Reported || s == Uncertain || s == Blocked
		if s.HoldsCapacity() != holds || slices.Contains(HOLDING_STATES, s) != holds {
			t.Errorf("%s: capacity semantics", s)
		}
	}
}

func TestDisposition(t *testing.T) {
	for d, want := range map[Disposition]State{Accepted: Closed, FailedD: Failed, DroppedD: Dropped} {
		got, err := d.Target()
		if err != nil || got != want {
			t.Errorf("%s: %v %v", d, got, err)
		}
	}
	if _, err := Disposition("x").Target(); err == nil {
		t.Error("unknown disposition")
	}
}

func TestGraph(t *testing.T) {
	g := Graph{"b": {"a"}, "c": {"b"}}
	if err := g.WouldCycle("a", []string{"c"}); !errors.Is(err, ErrCycle) {
		t.Error("cycle missed")
	}
	if err := g.WouldCycle("a", []string{"a"}); !errors.Is(err, ErrCycle) {
		t.Error("self cycle missed")
	}
	if err := g.WouldCycle("d", []string{"c", "a"}); err != nil {
		t.Error(err)
	}
	if len(g) != 2 {
		t.Error("graph mutated")
	}
	if got := g.Dependents("a"); len(got) != 2 || got[0] != "b" || got[1] != "c" {
		t.Errorf("dependents %v", got)
	}
}

func TestCheckDep(t *testing.T) {
	d := Dep{On: "a", Generation: 1}
	cases := []struct {
		p    Ticket
		want DepStatus
	}{
		{Ticket{State: Running, Generation: 1}, DepPending},
		{Ticket{State: Closed, Generation: 1}, DepReady},
		{Ticket{State: Closed, Generation: 2}, DepBroken},
		{Ticket{State: Failed, Generation: 1}, DepBroken},
		{Ticket{State: Dropped, Generation: 1}, DepBroken},
		{Ticket{State: Stale, Generation: 1}, DepBroken},
	}
	for i, c := range cases {
		if got := CheckDep(d, c.p); got != c.want {
			t.Errorf("%d: got %v want %v", i, got, c.want)
		}
	}
}

func FuzzOverlaps(f *testing.F) {
	f.Add("a/**", "a/b")
	f.Add("../x", "")
	f.Add("a//b/./c", "a/b/c/**")
	f.Fuzz(func(t *testing.T, x, y string) {
		a, b := Brief{Scope: sc(x)}, Brief{CWD: "/r", Scope: sc(y)}
		if Overlaps(a, b) != Overlaps(b, a) {
			t.Fatalf("asymmetric overlap %q %q", x, y)
		}
		if Overlaps(a, Brief{Scope: sc()}) {
			t.Fatal("read-only conflicted")
		}
	})
}

func TestBriefSizeLimits(t *testing.T) {
	ok := Brief{Role: "r", Text: strings.Repeat("a", MaxBriefBytes)}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	big := ok
	big.Text += "a"
	if err := big.Validate(); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("oversized brief accepted: %v", err)
	}
	long := ok
	long.Name = strings.Repeat("n", MaxNameBytes+1)
	if long.Validate() == nil {
		t.Fatal("oversized name accepted")
	}
}
