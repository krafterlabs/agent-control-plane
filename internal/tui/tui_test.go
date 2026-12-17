package tui

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"go.uber.org/mock/gomock"
)

var update = flag.Bool("update", false, "rewrite golden frames")

var t0 = time.Unix(1_700_000_000, 0)

type fakeSrc struct {
	snap   Snapshot
	err    error
	detail map[string]Detail
	derr   error
}

func (f *fakeSrc) Snapshot(context.Context) (Snapshot, error) { return f.snap, f.err }
func (f *fakeSrc) Detail(_ context.Context, id string) (Detail, error) {
	return f.detail[id], f.derr
}

func sample() Snapshot {
	return Snapshot{At: t0, Host: "tmux", Advisor: "off", Tickets: []Ticket{
		{ID: "T1", State: "blocked", Name: "Verify release", Role: "reviewer", Provider: "Codex", Profile: "review", Model: "gpt-5.1-codex-max-extra-long-name", Effort: "high", Owner: "orch", Reason: "permission request · 45s", Scope: "handoffs/**", Attempt: "att-1", Generation: 2, StartedAt: t0.Add(-45 * time.Second), UpdatedAt: t0.Add(-10 * time.Second)},
		{ID: "T2", State: "running", Name: "Update docs", Role: "writer", Provider: "Claude", Profile: "balanced", Model: "sonnet", Effort: "medium", Attempt: "att-2", Generation: 1, StartedAt: t0.Add(-12 * time.Second), UpdatedAt: t0.Add(-12 * time.Second)},
		{ID: "T3", State: "closed", Name: "Review config", Role: "reviewer", Provider: "Cursor", Attempt: "att-3", Generation: 1},
		{ID: "T4", State: "failed", Name: "Lint fixtures", Role: "implementer", Provider: "Gemini", Reason: "launch failed", Attempt: "att-4", Generation: 1},
		{ID: "T5", State: "queued", Name: "Package build", Role: "implementer", Reason: "waiting for T1", Deps: []string{"T1"}, Layer: 1, Generation: 1, UpdatedAt: t0.Add(-3 * time.Minute)},
		{ID: "T6", State: "queued", Name: "Update fixtures", Role: "implementer", Reason: "capacity", Generation: 1},
	}, Native: []SubSummary{{Parent: "run-T1", Running: 1, Done: 1, Source: "provider hook events"}}}
}

func newModel(t testing.TB, snap Snapshot, th Theme, w, h int) (*Model, *fakeSrc, *MockActions) {
	t.Helper()
	src, act := &fakeSrc{snap: snap, detail: map[string]Detail{}}, NewMockActions(gomock.NewController(t))
	m := New(src, act, th)
	m.Interval = 0
	m.bucket = BUCKET_ALL
	m.now = func() time.Time { return t0.Add(2 * time.Second) }
	m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	m.Update(SnapshotMsg{Snap: snap})
	return m, src, act
}

func drive(m *Model, msg tea.Msg) {
	var run func(tea.Cmd)
	run = func(c tea.Cmd) {
		if c == nil {
			return
		}
		done := make(chan tea.Msg, 1)
		go func() { done <- c() }()
		var msg tea.Msg
		select {
		case msg = <-done:
		case <-time.After(DRIVE_TIMER_CUTOFF):
			return
		}
		switch r := msg.(type) {
		case nil:
		case tea.BatchMsg:
			for _, x := range r {
				run(x)
			}
		case tea.QuitMsg:
		default:
			_, next := m.Update(r)
			run(next)
		}
	}
	_, c := m.Update(msg)
	run(c)
}

func key(s string) tea.Msg {
	switch s {
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown}
	case "pgup":
		return tea.KeyPressMsg{Code: tea.KeyPgUp}
	}
	r := []rune(s)
	return tea.KeyPressMsg{Code: r[0], Text: s}
}

var themes = map[string]Theme{
	"dark":    {Dark: true},
	"light":   {Dark: false},
	"nocolor": {NoColor: true},
}

var sizes = [][2]int{{140, 40}, {100, 28}, {70, 20}, {40, 10}}

func TestFrameInvariants(t *testing.T) {
	for name, th := range themes {
		for _, sz := range sizes {
			m, _, _ := newModel(t, sample(), th, sz[0], sz[1])
			out := m.Render()
			lines := strings.Split(out, "\n")
			if len(lines) != sz[1] {
				t.Errorf("%s %v: %d lines", name, sz, len(lines))
			}
			for i, l := range lines {
				if w := ansi.StringWidth(l); w != sz[0] {
					t.Errorf("%s %v line %d width %d: %q", name, sz, i, w, ansi.Strip(l))
				}
			}
			if name == "nocolor" && strings.Contains(out, "\x1b") {
				t.Errorf("NO_COLOR frame has escape codes at %v", sz)
			}
			if name != "nocolor" && sz[1] >= 12 && !strings.Contains(out, "\x1b[") {
				t.Errorf("%s %v: expected color", name, sz)
			}
			plain := ansi.Strip(out)
			if sz[1] >= 12 && (!strings.Contains(plain, "RUN") || !strings.Contains(plain, "HOLD")) || !strings.Contains(plain, "HOLD") {
				t.Errorf("%s %v: status words missing:\n%s", name, sz, plain)
			}
		}
	}
}

func TestGoldenFrames(t *testing.T) {
	for _, sz := range sizes {
		m, _, _ := newModel(t, sample(), Theme{NoColor: true}, sz[0], sz[1])
		got := m.Render() + "\n"
		p := filepath.Join(TESTDATA, fmt.Sprintf("frame_%dx%d.txt", sz[0], sz[1]))
		if *update {
			os.WriteFile(p, []byte(got), 0o644)
		}
		want, err := os.ReadFile(p)
		if err != nil || string(want) != got {
			t.Errorf("%dx%d golden mismatch:\n%s\nwant:\n%s", sz[0], sz[1], got, want)
		}
	}
}

func TestEmptyAndLoadingStates(t *testing.T) {
	src := &fakeSrc{detail: map[string]Detail{}}
	m := New(src, NewMockActions(gomock.NewController(t)), Theme{NoColor: true})
	m.Interval = 0
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 28})
	if out := m.Render(); !strings.Contains(out, "loading") {
		t.Errorf("loading state:\n%s", out)
	}
	m.Update(SnapshotMsg{Snap: Snapshot{At: t0, Host: "tmux"}})
	out := m.Render()
	if !strings.Contains(out, "No agents yet") || !strings.Contains(out, "acp launch") {
		t.Errorf("empty state:\n%s", out)
	}
	for _, sz := range sizes {
		m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		if n := len(strings.Split(m.Render(), "\n")); n != sz[1] {
			t.Errorf("empty %v: %d lines", sz, n)
		}
	}
}

func TestStaleKeepsLastSnapshot(t *testing.T) {
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 100, 28)
	m.Update(SnapshotMsg{Err: errors.New("timeout")})
	out := m.Render()
	if !strings.Contains(out, "Package build") || !strings.Contains(out, "STALE") {
		t.Errorf("stale marking:\n%s", out)
	}
	m.Update(SnapshotMsg{Snap: sample()})
	if strings.Contains(m.Render(), "refresh failed") {
		t.Error("stale not cleared after recovery")
	}
}

func TestSelectionSurvivesRefreshReorderAndResize(t *testing.T) {
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 100, 28)
	drive(m, key("down"))
	if got, _ := m.selected(); got.ID != "T2" {
		t.Fatalf("selected %s", got.ID)
	}
	s := sample()
	s.Tickets[0], s.Tickets[1] = s.Tickets[1], s.Tickets[0]
	drive(m, SnapshotMsg{Snap: s})
	if got, _ := m.selected(); got.ID != "T2" {
		t.Fatalf("selection moved on reorder: %s", got.ID)
	}
	for _, sz := range sizes {
		m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		if got, _ := m.selected(); got.ID != "T2" {
			t.Fatalf("selection lost at %v: %s", sz, got.ID)
		}
	}

	s.Tickets = s.Tickets[:1]
	drive(m, SnapshotMsg{Snap: s})
	if _, ok := m.selected(); !ok {
		t.Error("no selection after removal")
	}
}

func TestNavigationFilterAndQuit(t *testing.T) {
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 100, 28)
	for _, step := range []struct{ key, want string }{{"tab", VIEW_GRAPH}, {"tab", VIEW_SETUP}, {"tab", VIEW_CONFIG}, {"tab", VIEW_AGENTS}, {"3", VIEW_SETUP}, {"1", VIEW_AGENTS}} {
		drive(m, key(step.key))
		if m.view != step.want {
			t.Fatalf("after %s view is %q, want %q", step.key, m.view, step.want)
		}
	}
	drive(m, key("/"))
	for _, r := range "docs" {
		drive(m, key(string(r)))
	}
	drive(m, key("enter"))
	if l := m.list(); len(l) != 1 || l[0].ID != "T2" {
		t.Fatalf("filter: %+v", l)
	}
	drive(m, key("esc"))
	if ticketCount(m.list()) != 6 {
		t.Fatal("esc did not clear filter")
	}
	_, cmd := m.Update(key("q"))
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q must quit")
	}
}

func TestNarrowOneScreenAtATime(t *testing.T) {
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 40, 20)
	out := m.Render()
	if strings.Contains(out, "Status") || !strings.Contains(out, "Agents") {
		t.Errorf("list screen:\n%s", out)
	}
	drive(m, key("enter"))
	out = m.Render()
	if !strings.Contains(out, "Status") || strings.Contains(out, "Update fixtures") {
		t.Errorf("detail screen:\n%s", out)
	}
	drive(m, key("esc"))
	if m.detail {
		t.Error("esc must go back")
	}
}

func TestGuardedAction(t *testing.T) {
	m, _, act := newModel(t, sample(), Theme{NoColor: true}, 100, 28)
	drive(m, key("x"))
	out := m.Render()
	if !strings.Contains(out, "Confirm") || !strings.Contains(out, "Verify release") || strings.Contains(out, "T1 ") || !strings.Contains(out, "Drop") {
		t.Fatalf("modal missing target/action:\n%s", out)
	}
	drive(m, key("enter"))
	if !strings.Contains(m.Render(), "a reason is required") {
		t.Fatal("action ran without a reason")
	}
	drive(m, key("esc"))
	drive(m, key("x"))
	for _, r := range "obsolete" {
		drive(m, key(string(r)))
	}
	act.EXPECT().Close(gomock.Any(), CloseRequest{ID: "T1", Attempt: "att-1", Disposition: "dropped", Reason: "obsolete"}).Return(nil)
	drive(m, key("enter"))

	act.EXPECT().Close(gomock.Any(), gomock.Any()).Return(errors.New("ticket changed"))
	drive(m, key("f"))
	for _, r := range "bad" {
		drive(m, key(string(r)))
	}
	drive(m, key("enter"))
	if !strings.Contains(m.Render(), "action failed: ticket changed") {
		t.Errorf("error not shown:\n%s", m.Render())
	}

	drive(m, key("/"))
	for _, r := range "config" {
		drive(m, key(string(r)))
	}
	drive(m, key("enter"))
	drive(m, key("x"))
	if m.modal != nil {
		t.Error("modal opened for a closed ticket")
	}
}

func TestDetailSaysWhyOutputIsUnreadable(t *testing.T) {
	m, src, _ := newModel(t, sample(), Theme{NoColor: true}, 100, 28)
	src.detail["T1"] = Detail{OutputErr: "permission denied"}
	drive(m, key("enter"))
	drive(m, key("]"))
	if out := m.Render(); !strings.Contains(out, "Could not read this worker's terminal: permission denied") {
		t.Errorf("unreadable output must say why:\n%s", out)
	}
	src.derr = errors.New("timeout")
	delete(m.loaded, "T1")
	drive(m, key("["))
	drive(m, key("]"))
	if out := m.Render(); !strings.Contains(out, "Could not load: timeout") {
		t.Errorf("timeout must be shown:\n%s", out)
	}
}

func TestWideCharactersAndASCII(t *testing.T) {
	s := sample()
	s.Tickets[1].Name = "日本語のタスク 🙂 done"
	for _, sz := range sizes {
		m, _, _ := newModel(t, s, Theme{Dark: true}, sz[0], sz[1])
		for i, l := range strings.Split(m.Render(), "\n") {
			if w := ansi.StringWidth(l); w != sz[0] {
				t.Errorf("wide %v line %d width %d", sz, i, w)
			}
		}
	}
	as := sample()
	as.Tickets[0].Reason = "permission request - 45s"
	m, _, _ := newModel(t, as, Theme{NoColor: true, ASCII: true}, 100, 28)
	for _, r := range m.Render() {
		if r > 127 && r != '\n' {
			t.Fatalf("non-ASCII rune %q in ASCII mode", r)
		}
	}
}

func TestNativeSubagentsNestedNotCounted(t *testing.T) {
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 100, 28)
	if out := m.Render(); !strings.Contains(out, "1 sub-agent finished") {
		t.Errorf("native summary missing:\n%s", out)
	}
	if n := ticketCount(m.list()); n != 6 {
		t.Errorf("native subagents changed the ticket count: %d", n)
	}
}

func ticketCount(rs []row) int {
	n := 0
	for _, r := range rs {
		if !r.session && r.note == "" {
			n++
		}
	}
	return n
}

func bigSnapshot(n int) Snapshot {
	s := Snapshot{At: t0, Host: "tmux"}
	for i := 0; i < n; i++ {
		st := []string{"running", "queued", "closed", "blocked"}[i%4]
		s.Tickets = append(s.Tickets, Ticket{ID: fmt.Sprintf("T%04d", i), State: st, Name: fmt.Sprintf("task number %d", i), Role: "implementer", Provider: "Claude"})
	}
	return s
}

func BenchmarkRender(b *testing.B) {
	for _, n := range []int{100, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			m, _, _ := newModel(b, bigSnapshot(n), Theme{Dark: true}, 140, 40)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				m.Render()
			}
		})
	}
}

func TestRenderCostBoundedByVisibleRows(t *testing.T) {
	cost := func(n int) time.Duration {
		m, _, _ := newModel(t, bigSnapshot(n), Theme{Dark: true}, 140, 40)
		start := time.Now()
		for i := 0; i < 50; i++ {
			m.Render()
		}
		return time.Since(start) / 50
	}
	small, big := cost(100), cost(1000)
	t.Logf("render: 100 rows %v, 1000 rows %v", small, big)
	if big > 4*small+5*time.Millisecond {
		t.Errorf("render cost grows with rows: 100 rows %v, 1000 rows %v", small, big)
	}
}

func TestDepsShowsBothDirections(t *testing.T) {
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 100, 28)
	for _, k := range []string{"enter", "]", "]"} {
		drive(m, key(k))
	}
	if out := m.Render(); !strings.Contains(out, "Blocks:") || !strings.Contains(out, "T5 WAIT queued") {
		t.Errorf("dependents missing:\n%s", out)
	}
	m.sel = ticketKey("T5")
	if out := m.Render(); !strings.Contains(out, "Waits for:") || !strings.Contains(out, "T1 HOLD blocked") {
		t.Errorf("prerequisites missing:\n%s", out)
	}
}

func percentiles(d []time.Duration) (p50, p95 time.Duration) {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return d[len(d)/2], d[len(d)*95/100]
}

func TestLatencyPercentiles(t *testing.T) {
	var p95s [][2]time.Duration
	for _, n := range []int{100, 1000} {
		m, _, _ := newModel(t, bigSnapshot(n), Theme{Dark: true}, 140, 40)
		snap := bigSnapshot(n)
		var upd, rnd []time.Duration
		for i := 0; i < 200; i++ {
			s := time.Now()
			m.Update(SnapshotMsg{Snap: snap})
			upd = append(upd, time.Since(s))
			s = time.Now()
			m.Render()
			rnd = append(rnd, time.Since(s))
		}
		u50, u95 := percentiles(upd)
		r50, r95 := percentiles(rnd)
		t.Logf("%4d rows: update p50 %v p95 %v | render p50 %v p95 %v", n, u50, u95, r50, r95)
		p95s = append(p95s, [2]time.Duration{u95, r95})
	}
	if len(p95s) == 2 {
		for i, c := range []struct {
			name   string
			factor time.Duration
		}{{"update", 30}, {"render", 4}} {
			if p95s[1][i] > c.factor*p95s[0][i]+10*time.Millisecond {
				t.Errorf("%s p95 grows faster than expected: 100 rows %v, 1000 rows %v", c.name, p95s[0][i], p95s[1][i])
			}
		}
	}
}

func TestDepsTransitiveChainMissingAndLease(t *testing.T) {
	snap := Snapshot{At: t0, Host: "tmux", Tickets: []Ticket{
		{ID: "A", State: "failed", Name: "root"},
		{ID: "B", State: "stale", Name: "mid", Deps: []string{"A"}},
		{ID: "C", State: "queued", Name: "leaf", Deps: []string{"B", "GONE"}, Reason: "write scope overlaps T9"},
	}}
	m, _, _ := newModel(t, snap, Theme{NoColor: true}, 100, 28)
	m.sel = ticketKey("C")
	m.detail, m.tab = true, 2
	out := m.Render()
	for _, want := range []string{"Waits for:", "  B STALE stale", "    A FAIL failed", "  GONE MISSING", "Lease blocker: write scope overlaps T9"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}

	cyc := Snapshot{At: t0, Host: "x", Tickets: []Ticket{{ID: "X", State: "queued", Deps: []string{"Y"}}, {ID: "Y", State: "queued", Deps: []string{"X"}}}}
	m2, _, _ := newModel(t, cyc, Theme{NoColor: true}, 100, 28)
	m2.detail, m2.tab = true, 2
	_ = m2.Render()
	drive(m2, key("2"))
	_ = m2.Render()
}

func TestTerminalEscapesInDataAreNeutralized(t *testing.T) {
	s := sample()
	s.Tickets[0].Name = "evil\x1b]0;pwned\x07\x1b[31mred\x1b[2J"
	s.Tickets[0].Reason = "line1\nline2\x08\x7f"
	m, src, _ := newModel(t, s, Theme{NoColor: true}, 100, 28)
	src.detail["T1"] = Detail{Output: "ok\x1b[2Jcleared\x1b]52;c;SGVsbG8=\x07 done", Log: []string{"x\x1b[31m"}}
	drive(m, key("enter"))
	drive(m, key("]"))
	for i := 0; i < 2; i++ {
		drive(m, tea.WindowSizeMsg{Width: 100, Height: 28})
	}
	for _, tab := range []int{0, 1, 3} {
		m.tab = tab
		drive(m, SnapshotMsg{Snap: s})
		if out := m.Render(); strings.ContainsRune(out, '\x1b') || strings.ContainsRune(out, '\x07') || strings.ContainsRune(out, '\x7f') {
			t.Fatalf("tab %d leaked control characters:\n%q", tab, out)
		}
	}
	m.tab = 1
	drive(m, tea.KeyPressMsg{Code: 'r', Text: "r"})
	if out := m.Render(); !strings.Contains(out, "cleared done") {
		t.Errorf("sanitized text should survive:\n%s", out)
	}
}

func TestStatusLineShowsRecordedQuotaOnly(t *testing.T) {
	s := sample()
	s.Quota = []QuotaEntry{{Provider: "claude", Percent: 54, Known: true, Windows: []QuotaWindow{{Label: "5h", Percent: 41}, {Label: "week", Percent: 54}}}, {Provider: "codex"}, {Provider: "bad\x1b[2J", Percent: 5, Known: true, Windows: []QuotaWindow{{Label: "5h\x1b[2J", Percent: 5}}}}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 140, 40)
	out := m.Render()
	if !strings.Contains(out, "limits claude 5h 41% week 54%") || !strings.Contains(out, "codex no reading") || strings.Contains(out, "Unknown") || strings.ContainsRune(out, '\x1b') {
		t.Errorf("limits line:\n%s", out)
	}
}

func TestLimitsStayOnTheBottomLineEvenWithoutAReading(t *testing.T) {
	s := sample()
	s.Quota = []QuotaEntry{{Provider: "claude"}, {Provider: "codex"}, {Provider: "gemini", Off: true}}
	for _, sz := range [][2]int{{140, 40}, {100, 28}, {70, 20}} {
		m, _, _ := newModel(t, s, Theme{NoColor: true}, sz[0], sz[1])
		lines := strings.Split(m.Render(), "\n")
		if got := lines[len(lines)-2]; !strings.Contains(got, "limits claude no reading") {
			t.Errorf("%v: the line above the key hints is %q", sz, got)
		}
		if strings.Contains(m.Render(), "gemini") {
			t.Errorf("%v: a provider that is off has no limits to show", sz)
		}
	}
}

func sgr(out, word string) string {
	for _, l := range strings.Split(out, "\n") {
		if i := strings.Index(l, word); i > 0 {
			j := strings.LastIndex(l[:i], "\x1b[")
			if j >= 0 {
				return l[j : strings.Index(l[j:], "m")+j+1]
			}
		}
	}
	return ""
}

func TestColorCodingDistinguishesMeaning(t *testing.T) {
	s := sample()
	s.Quota = []QuotaEntry{{Provider: "a", Percent: 31, Ceiling: 90, Known: true}, {Provider: "b", Percent: 75, Ceiling: 90, Known: true}, {Provider: "c", Percent: 95, Ceiling: 90, Known: true}}
	s.Tickets = append(s.Tickets, Ticket{ID: "T7", State: "dropped", Name: "Dropped one", Role: "implementer"})
	m, _, _ := newModel(t, s, Theme{Dark: true}, 140, 40)
	out := m.Render()
	seen := map[string]string{}
	for _, w := range []string{"RUN", "FAIL", "WAIT", "HOLD", "DONE", "DROP"} {
		c := sgr(out, w)
		if c == "" {
			t.Fatalf("%s is not colored", w)
		}
		if other, dup := seen[c]; dup {
			t.Errorf("%s and %s share a color", w, other)
		}
		seen[c] = w
	}
	low, mid, high := sgr(out, "31%"), sgr(out, "75%"), sgr(out, "95%")
	if low == "" || low == mid || mid == high || low == high {
		t.Errorf("quota severity colors must differ: %q %q %q", low, mid, high)
	}
	if k, d := sgr(out, "Enter"), sgr(out, "details"); k == "" || k == d {
		t.Errorf("hint keys must stand out from their descriptions: %q vs %q", k, d)
	}
}

func TestSessionWordsAreColoredByMeaning(t *testing.T) {
	s := Snapshot{At: t0, Host: "tmux", Sessions: []Session{
		{ID: "ext-1", Role: "orchestrator", State: "live"},
		{ID: "ext-2", Role: "orchestrator", State: "ended"},
		{ID: "run-x", Role: "driver", State: "unknown"},
	}}
	m, _, _ := newModel(t, s, Theme{Dark: true}, 140, 40)
	out := m.Render()
	seen := map[string]string{}
	for _, w := range []string{"live", "ended", "unknown"} {
		c := sgr(out, w)
		if c == "" {
			t.Fatalf("%s is not colored", w)
		}
		if other, ok := seen[c]; ok {
			t.Errorf("%s and %s share a color", w, other)
		}
		seen[c] = w
	}
}

func TestEveryTicketStateHasItsOwnLabel(t *testing.T) {
	for state, want := range map[string]string{
		"queued": "WAIT", "reserved": "WAIT", "running": "RUN", "reported": "READY", "closed": "DONE",
		"blocked": "HOLD", "uncertain": "HOLD", "failed": "FAIL", "dropped": "DROP", "stale": "STALE",
	} {
		if _, ok := stateLabels[state]; !ok {
			t.Errorf("%s has no entry and relies on the unknown-state fallback", state)
		}
		if word, _ := Label(state); word != want {
			t.Errorf("Label(%q) = %s, want %s", state, word, want)
		}
	}
}

func TestDroppedTicketsAreCountedAsDropNotStale(t *testing.T) {
	ts := []Ticket{{ID: "T1", State: "dropped"}, {ID: "T2", State: "dropped"}}
	m, _, _ := newModel(t, Snapshot{At: t0, Host: "tmux", Tickets: ts}, Theme{NoColor: true}, 140, 40)
	if out := m.Render(); !strings.Contains(out, "Dropped 2") || strings.Contains(out, "STALE") {
		t.Errorf("dropped tickets must be counted as dropped:\n%s", out)
	}
}

func TestNoColorEmitsNoEscapesAnywhere(t *testing.T) {
	s := sample()
	s.Quota = []QuotaEntry{{Provider: "a", Percent: 95, Known: true}}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 140, 40)
	if strings.ContainsRune(m.Render(), '\x1b') {
		t.Error("NO_COLOR frame contains an escape sequence")
	}
}

func TestSeverityBands(t *testing.T) {
	for _, c := range []struct {
		pct, ceiling int
		want         string
	}{{0, 0, "RUN"}, {69, 0, "RUN"}, {70, 0, "WAIT"}, {89, 0, "WAIT"}, {90, 0, "WAIT"}, {100, 0, "WAIT"},
		{55, 80, "RUN"}, {56, 80, "WAIT"}, {63, 80, "WAIT"}, {80, 80, "FAIL"}, {85, 80, "FAIL"}} {
		if got := Severity(c.pct, c.ceiling); got != c.want {
			t.Errorf("%d%% with ceiling %d -> %s, want %s", c.pct, c.ceiling, got, c.want)
		}
	}
}

func TestRowShowsStateProviderModelEffort(t *testing.T) {
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 140, 40)
	out := m.Render()
	var row string
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "Update docs") && strings.Contains(l, "RUN") {
			row = l
		}
	}
	if !strings.Contains(row, "RUN") || !strings.Contains(row, "Claude") || !strings.Contains(row, "sonnet medium") {
		t.Fatalf("row lacks state word or provider/model effort:\n%s", out)
	}
}

func TestDetailShowsProviderModelEffortProfileScope(t *testing.T) {
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 140, 40)
	drive(m, key("enter"))
	for _, want := range []string{"App      Codex", "Model    gpt-5.1-codex-max-extra-long-name", "Effort   high", "Profile  review", "Scope    handoffs/**", "State    HOLD"} {
		if !strings.Contains(m.Render(), want) {
			t.Fatalf("detail lacks %q:\n%s", want, m.Render())
		}
	}
}

func TestModelColumnIsDroppedFirstAndRowsNeverOverflow(t *testing.T) {
	for _, sz := range sizes {
		m, _, _ := newModel(t, sample(), Theme{NoColor: true}, sz[0], sz[1])
		for _, l := range strings.Split(m.Render(), "\n") {
			if w := strWidth(l); w > sz[0] {
				t.Fatalf("%dx%d line is %d wide: %q", sz[0], sz[1], w, l)
			}
		}
	}
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 100, 28)
	out := m.Render()
	if !strings.Contains(out, "HOLD") || !strings.Contains(out, "Codex") || strings.Contains(out, "MODEL") {
		t.Fatalf("a 100 column list keeps state and app and drops the model:\n%s", out)
	}
}

func TestArrowKeysMoveThroughTheListAndInFilterMode(t *testing.T) {
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 100, 28)
	for _, step := range []struct{ key, want string }{{"down", "T2"}, {"down", "T5"}, {"down", "T6"}, {"down", "T3"}, {"up", "T6"}} {
		drive(m, key(step.key))
		if got, _ := m.selected(); got.ID != step.want {
			t.Fatalf("after %s selected %s, want %s", step.key, got.ID, step.want)
		}
	}
	m.sel = ""
	drive(m, key("/"))
	drive(m, key("down"))
	if got, _ := m.selected(); got.ID != "T2" {
		t.Fatalf("down while filtering must move the selection, got %s", got.ID)
	}
	if !m.filtering {
		t.Fatal("arrow must not leave filter mode")
	}
}

func TestVersionShownInHeaderAndNeverWraps(t *testing.T) {
	for _, c := range []struct{ ver, want string }{{"0.3.0", "acp v0.3.0"}, {"v0.3.0", "acp v0.3.0"}, {"dev", "acp dev"}, {"", "acp dev"}} {
		for _, th := range []Theme{{NoColor: true}, {NoColor: true, ASCII: true}} {
			s := sample()
			s.Version = c.ver
			m, _, _ := newModel(t, s, th, 100, 28)
			lines := strings.Split(m.Render(), "\n")
			top := lines[0]
			if !strings.Contains(top, c.want) || strings.ContainsRune(m.Render(), '\x1b') {
				t.Fatalf("%q: header lacks %q: %q", c.ver, c.want, top)
			}
		}
	}
	s := sample()
	s.Version = "0.3.0"
	for _, sz := range sizes {
		m, _, _ := newModel(t, s, Theme{NoColor: true}, sz[0], sz[1])
		lines := strings.Split(m.Render(), "\n")
		if len(lines) != sz[1] {
			t.Fatalf("%v: %d lines", sz, len(lines))
		}
		for _, l := range lines {
			if strWidth(l) > sz[0] {
				t.Fatalf("%v overflow: %q", sz, l)
			}
		}
		if sz[0] >= 70 && !strings.Contains(m.Render(), "acp v0.3.0") {
			t.Fatalf("%v lost the version:\n%s", sz, m.Render())
		}
	}
}

func TestFinishedTicketsComeAfterLiveOnes(t *testing.T) {
	s := sample()
	s.Native = nil
	s.Tickets = append(s.Tickets,
		Ticket{ID: "T7", State: "dropped", Name: "Dropped one", Role: "implementer"},
		Ticket{ID: "T8", State: "uncertain", Name: "Lost process", Role: "implementer", Provider: "Claude"})
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 100, 40)
	var ids []string
	for _, r := range m.list() {
		ids = append(ids, r.ID)
	}
	if got := strings.Join(ids, " "); got != "T1 T2 T5 T6 T8 T3 T4 T7" {
		t.Fatalf("rows %s, want live tickets then finished ones", got)
	}
	drive(m, key("/"))
	for _, r := range "dropped" {
		drive(m, key(string(r)))
	}
	if l := m.list(); len(l) != 1 || l[0].ID != "T7" {
		t.Fatalf("filter must reach finished tickets: %+v", l)
	}
}

func TestConfigListsEveryProvidersQuota(t *testing.T) {
	s := sample()
	s.Quota = []QuotaEntry{{Provider: "agy"}, {Provider: "claude", Percent: 54, Known: true, Windows: []QuotaWindow{{Label: "5h", Percent: 41}, {Label: "week", Percent: 54}}}, {Provider: "codex", Off: true}}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 100, 28)
	drive(m, key("4"))
	out := m.Render()
	for _, want := range []string{"agy        no reading", "claude     5h 41%  week 54%", "codex      off"} {
		if !strings.Contains(out, want) {
			t.Fatalf("%q missing:\n%s", want, out)
		}
	}
	if strings.Contains(out, "quota record") {
		t.Fatalf("the config screen still asks for a manual reading:\n%s", out)
	}
}

func TestStageMeterAgentsSummaryElapsedAndHelpLegend(t *testing.T) {
	for _, c := range []struct{ state, want string }{
		{"queued", "[-----]"},
		{"reserved", "[#----]"},
		{"running", "[##---]"},
		{"blocked", "[##---]"},
		{"reported", "[####-]"},
		{"closed", "[#####]"},
	} {
		if got := stageMeter(c.state); got != c.want {
			t.Errorf("stageMeter(%q) = %q, want %q", c.state, got, c.want)
		}
	}
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 140, 40)
	out := m.Render()
	if !strings.Contains(out, "3m") {
		t.Fatalf("list lacks the elapsed time:\n%s", out)
	}
	drive(m, key("enter"))
	out = m.Render()
	for _, want := range []string{"HOLD [##---] blocked", "Started  45s ago", "Updated  10s ago"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
	drive(m, key("down"))
	out = m.Render()
	if !strings.Contains(out, "RUN [##---] running") {
		t.Fatalf("expected running meter with state word:\n%s", out)
	}
	m.now = func() time.Time { return t0.Add(99 * time.Hour) }
	if again := m.Render(); !strings.Contains(again, "Started  12s ago") {
		t.Fatalf("ticket times must come from snapshot, not live clock:\n%s", again)
	}
	drive(m, key("?"))
	help := m.Render()
	for _, want := range []string{"Colors:", "RUN running", "WAIT queued", "HOLD blocked", "FAIL failed", "DONE closed", "STALE stale"} {
		if !strings.Contains(help, want) {
			t.Fatalf("help missing legend %q:\n%s", want, help)
		}
	}
	s := sample()
	s.Quota = []QuotaEntry{{Provider: "claude", Ceiling: 90}}
	s.Usage = []UsageEntry{{Provider: "claude", Percent: 80, Tokens: 4000, Known: true}, {Provider: "gemini", Tokens: 600}}
	mu, _, _ := newModel(t, s, Theme{NoColor: true}, 140, 40)
	if uout := mu.Render(); !strings.Contains(uout, "usage claude 80% · gemini 600tok") {
		t.Fatalf("expected usage line:\n%s", uout)
	}
}

func TestViewNeverReadsTheClock(t *testing.T) {
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 100, 28)
	reads := 0
	m.now = func() time.Time { reads++; return t0.Add(time.Hour) }
	first := m.Render()
	_ = m.View()
	if reads != 0 {
		t.Fatalf("View read the clock %d times", reads)
	}
	if m.Render() != first {
		t.Fatal("two renders of one model differ")
	}
	m.Update(tickMsg(t0.Add(time.Minute)))
	if !strings.Contains(m.Render(), "1m0s ago") {
		t.Fatalf("a tick must advance the shown age:\n%s", m.Render())
	}
}

func TestActionErrorNoticeIsCleaned(t *testing.T) {
	m, _, _ := newModel(t, sample(), Theme{NoColor: true}, 100, 28)
	m.Update(ActionMsg{Err: errors.New("bad \x1b]0;pwned\x07 reason\nline")})
	if out := m.Render(); strings.ContainsAny(out, "\x1b\x07") {
		t.Fatalf("notice carries control characters: %q", out)
	}
}

const TESTDATA = "../../testdata/internal/tui"
const DRIVE_TIMER_CUTOFF = 50 * time.Millisecond

func TestAnOldQuotaReadingSaysHowOldItIs(t *testing.T) {
	for _, tc := range []struct {
		name string
		age  time.Duration
		want bool
	}{{"fresh", 2 * time.Minute, false}, {"old", 3 * time.Hour, true}} {
		s := sample()
		s.At = t0
		s.Quota = []QuotaEntry{{Provider: "claude", Percent: 54, Known: true, RecordedAt: t0.Add(-tc.age), Windows: []QuotaWindow{{Label: "week", Percent: 54}}}}
		m, _, _ := newModel(t, s, Theme{NoColor: true}, 180, 40)
		for _, screen := range []string{"1", "4"} {
			drive(m, key(screen))
			if got := strings.Contains(m.Render(), "54% (3h ago)"); got != tc.want {
				t.Errorf("%s reading, screen %s: age shown = %v\n%s", tc.name, screen, got, m.Render())
			}
		}
	}
}

func TestQuotaShowsWhenEachWindowResets(t *testing.T) {
	s := sample()
	s.At = t0
	for _, p := range []string{"claude", "codex", "agy"} {
		s.Quota = append(s.Quota, QuotaEntry{Provider: p, Percent: 58, Known: true, Windows: []QuotaWindow{
			{Label: "5h", Percent: 41, Resets: t0.Add(34 * time.Minute)}, {Label: "week", Percent: 58, Resets: t0.Add(4 * 24 * time.Hour)}}})
	}
	m, _, _ := newModel(t, s, Theme{NoColor: true}, 260, 40)
	if out := m.Render(); !strings.Contains(out, "5h 41% (34m) week 58% (4d)") {
		t.Errorf("the quota line has no reset times:\n%s", out)
	}
	drive(m, key("4"))
	out := m.Render()
	if got := strings.Count(out, "5h 41% resets in 34m  week 58% resets in 4d"); got != 3 {
		t.Errorf("want reset times for claude, codex and agy, got %d:\n%s", got, out)
	}
}
