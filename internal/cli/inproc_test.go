package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"acp/internal/app"
	"acp/internal/store"
	"acp/internal/utils"
)

const testRules = `version: 1
providers:
  custom:
    adapter: generic
    max_sessions: 2
    command: ["sleep", "60"]
profiles:
  gen: {provider: custom, model: any, access: scoped_write, weekly_ceiling_pct: 70}
routes:
  implementer:
    small: [gen]
    normal: [gen]
    complex: [gen]
`

type procMap struct {
	parent map[int]int
	birth  map[int]string
	cmd    map[int][]string
}

func (p procMap) Parent(pid int) (int, error) {
	if v, ok := p.parent[pid]; ok {
		return v, nil
	}
	return 0, os.ErrNotExist
}

func (p procMap) Birth(pid int) (string, error) {
	if v, ok := p.birth[pid]; ok {
		return v, nil
	}
	return "", os.ErrNotExist
}

func (p procMap) Cmdline(pid int) ([]string, error) { return p.cmd[pid], nil }

type harness struct {
	t    testing.TB
	home string
	env  map[string]string
	proc procMap
	pid  int
	in   string
}

func newHarness(t testing.TB) *harness {
	t.Helper()
	home := t.TempDir()
	oldPower := powerOnBattery
	powerOnBattery = func() (bool, bool) { return false, true }
	t.Cleanup(func() { powerOnBattery = oldPower })
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(testRules), 0o644); err != nil {
		t.Fatal(err)
	}
	return &harness{t: t, home: home, pid: 300,
		env: map[string]string{"ACP_HOME": home, "ACP_BACKEND": "fake", "TERM": "xterm"},
		proc: procMap{parent: map[int]int{300: 200, 200: 100, 100: 1},
			birth: map[int]string{200: "200:5000", 100: "100:4000"},
			cmd:   map[int][]string{200: {"claude"}}}}
}

func (h *harness) run(args ...string) (int, string, string) {
	h.t.Helper()
	var out, errb bytes.Buffer
	io := IO{Out: &out, Err: &errb, In: strings.NewReader(h.in), Pid: h.pid, Proc: h.proc,
		Getenv: func(k string) string { return h.env[k] }}
	code := Run(args, io)
	return code, out.String(), errb.String()
}

func TestRunDispatch(t *testing.T) {
	h := newHarness(t)
	tests := []struct {
		name string
		args []string
		code int
		out  string
		err  string
	}{
		{"no args prints usage", nil, ExitOK, "Usage: acp <command>", ""},
		{"help", []string{"help"}, ExitOK, "Usage: acp <command>", ""},
		{"unknown command", []string{"bogus"}, ExitUsage, "", "unknown command"},
		{"role rejects other", []string{"role", "root"}, ExitUsage, "", "usage: acp role"},
		{"state human ok", []string{"state"}, ExitOK, "host:", ""},
		{"bad flag", []string{"status", "--nope"}, ExitUsage, "", "flag provided but not defined"},
		{"launch needs role", []string{"launch", "--preview"}, ExitUsage, "", "usage: acp launch"},
		{"launch bad priority", []string{"launch", "--preview", "implementer", "zzz", "--text", "x"}, ExitUsage, "", ""},
		{"launch bad score", []string{"launch", "--preview", "implementer", "--text", "x", "--score", "bogus"}, ExitUsage, "", "bad --score"},
		{"launch exclusive", []string{"launch", "--preview", "implementer", "--text", "x", "--read-only", "--paths", "a"}, ExitUsage, "", "exclusive"},
		{"report needs ticket", []string{"report", "--evidence", "x"}, ExitUsage, "", "TICKET"},
		{"report needs evidence", []string{"report", "T1"}, ExitUsage, "", "--evidence"},
		{"close needs ticket", []string{"close"}, ExitUsage, "", "TICKET"},
		{"close exclusive", []string{"close", "T1", "--failed", "--dropped"}, ExitUsage, "", "exclusive"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errs := h.run(tc.args...)
			if code != tc.code {
				t.Fatalf("code %d want %d (out %q err %q)", code, tc.code, out, errs)
			}
			if !strings.Contains(out, tc.out) || !strings.Contains(errs, tc.err) {
				t.Fatalf("out %q err %q", out, errs)
			}
		})
	}
}

func TestPreviewWritesNothingInProcess(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("launch", "--preview", "implementer", "--text", "hi")
	if code != ExitOK || !strings.Contains(out, "result gen") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(h.home, "acp.db")); !os.IsNotExist(err) {
		t.Fatal("preview created state")
	}
	code, out, _ = h.run("launch", "--preview", "--json", "implementer", "--text", "hi")
	if code != ExitOK || !json.Valid([]byte(out)) {
		t.Fatalf("json preview %d %q", code, out)
	}
}

func TestStateWithoutLedger(t *testing.T) {
	h := newHarness(t)
	if code, out, errs := h.run("state"); code != ExitOK || !strings.Contains(out, "tickets: 0") {
		t.Fatalf("human state %d %q %q", code, out, errs)
	}
	code, out, errs := h.run("state", "--json")
	if code != ExitOK {
		t.Fatalf("%d %q", code, errs)
	}
	var st map[string]any
	if err := json.Unmarshal([]byte(out), &st); err != nil {
		t.Fatal(err)
	}
	if st["schema"].(float64) != stateSchema || st["host"] != "fake" {
		t.Fatalf("state %v", st)
	}
	if len(st["tickets"].([]any)) != 0 {
		t.Fatal("expected no tickets")
	}
	if n, ok := st["running_agents"].(float64); !ok || n != 0 {
		t.Fatalf("running_agents %v", st["running_agents"])
	}
}

func TestRoleEnforcement(t *testing.T) {
	h := newHarness(t)

	code, _, errs := h.run("launch", "implementer", "--text", "hi")
	if code != ExitError || errs == "" {
		t.Fatalf("unenrolled launch: %d %q", code, errs)
	}

	code, out, errs := h.run("role", "worker")
	if code != ExitOK || !strings.Contains(out, "as worker") || strings.Contains(out, "launch") {
		t.Fatalf("enroll driver: %d %q %q", code, out, errs)
	}
	code, out, _ = h.run("role", "--json", "driver")
	if code != ExitOK {
		t.Fatalf("re-enroll %d", code)
	}
	var j struct {
		Role string   `json:"role"`
		Caps []string `json:"capabilities"`
	}
	if err := json.Unmarshal([]byte(out), &j); err != nil || j.Role != "worker" || len(j.Caps) != 2 {
		t.Fatalf("role json %q %v", out, err)
	}

	for _, args := range [][]string{
		{"launch", "implementer", "--text", "hi"},
		{"close", "T-1"},
	} {
		code, _, errs = h.run(args...)
		if code != ExitError || !strings.Contains(errs, "orchestrator") {
			t.Fatalf("driver %v: %d %q", args, code, errs)
		}
	}

	code, out, errs = h.run("role", "orchestrator")
	if code != ExitOK || !strings.Contains(out, "launch") {
		t.Fatalf("enroll orchestrator: %d %q %q", code, out, errs)
	}
}

func TestSubmitStatusReportClose(t *testing.T) {
	h := newHarness(t)
	if code, _, errs := h.run("role", "orchestrator"); code != ExitOK {
		t.Fatalf("role: %d %q", code, errs)
	}
	code, out, errs := h.run("launch", "--json", "implementer", "--name", "n", "--paths", "a.go", "--text", "do it")
	if code != ExitOK && code != ExitQueued {
		t.Fatalf("launch: %d %q %q", code, out, errs)
	}
	var rec struct {
		Ticket  string `json:"ticket"`
		Receipt string `json:"receipt"`
		Created bool   `json:"created"`
	}
	if err := json.Unmarshal([]byte(out), &rec); err != nil || rec.Ticket == "" || !rec.Created {
		t.Fatalf("launch json %q %v", out, err)
	}

	code, out, _ = h.run("launch", "--json", "--receipt", rec.Receipt, "implementer", "--name", "n", "--paths", "a.go", "--text", "do it")
	if code != ExitOK && code != ExitQueued {
		t.Fatalf("retry: %d %q", code, out)
	}
	var again struct {
		Ticket  string `json:"ticket"`
		Created bool   `json:"created"`
	}
	json.Unmarshal([]byte(out), &again)
	if again.Ticket != rec.Ticket || again.Created {
		t.Fatalf("receipt retry created a new ticket: %q", out)
	}

	code, out, _ = h.run("status")
	if !strings.HasPrefix(out, "n ") || strings.Contains(out, rec.Ticket) || strings.Contains(out, "\x1b") {
		t.Fatalf("status %d %q", code, out)
	}
	code, out, _ = h.run("status", "--json")
	if code != ExitOK || !strings.Contains(out, rec.Ticket) {
		t.Fatalf("status json %d %q", code, out)
	}
	code, out, _ = h.run("status", rec.Ticket)
	if !strings.HasPrefix(out, "n ") {
		t.Fatalf("status one %d %q", code, out)
	}
	if code, _, errs := h.run("status", "NOPE"); code != ExitError || !strings.Contains(errs, "no ticket") {
		t.Fatalf("missing ticket %d %q", code, errs)
	}

	code, out, _ = h.run("state", "--json")
	if code != ExitOK || !strings.Contains(out, rec.Ticket) {
		t.Fatalf("state %d %q", code, out)
	}

	code, _, errs = h.run("report", rec.Ticket, "--evidence", "done")
	if code != ExitError {
		t.Fatalf("orchestrator that does not own the attempt reported: %d %q", code, errs)
	}

	code, out, errs = h.run("close", rec.Ticket, "--dropped", "--reason", "test")
	if code != ExitOK || out != "closed n as dropped\n" {
		t.Fatalf("close %d %q %q", code, out, errs)
	}
	code, out, _ = h.run("status", rec.Ticket)
	if !strings.Contains(out, "dropped") {
		t.Fatalf("after close %d %q", code, out)
	}
}

func TestStatusHonorsTicketEnvAndTicketsEmpty(t *testing.T) {
	h := newHarness(t)
	h.run("role", "driver")
	h.env["ACP_TICKET"] = "NOPE"
	if code, _, errs := h.run("report", "--evidence", "x"); code != ExitError {
		t.Fatalf("env ticket report %d %q", code, errs)
	}
}

func TestSafeStripsControlCharacters(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"plain", "hello", "hello"},
		{"newline and tab become spaces", "a\nb\tc", "a b c"},
		{"escape dropped", "x\x1b[31mred\x1b[0m", "x[31mred[0m"},
		{"osc bell dropped", "a\x1b]0;title\x07b", "a]0;titleb"},
		{"nul and del dropped", "a\x00b\x7fc", "abc"},
		{"c1 dropped", "a\u009bb", "ab"},
		{"unicode kept", "héllo ✓", "héllo ✓"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := utils.Safe(tc.in)
			if got != tc.want || strings.ContainsRune(got, 0x1b) {
				t.Fatalf("utils.Safe(%q) = %q want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestSplitListAndTicketArg(t *testing.T) {
	if got := splitList(" a, ,b ,"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("splitList %q", got)
	}
	if got := splitList(""); len(got) != 0 {
		t.Fatalf("empty %q", got)
	}
	fs := newFlags("x", IO{Err: &bytes.Buffer{}})
	fs.Parse(nil)
	if _, err := ticketArg(fs, IO{Getenv: func(string) string { return "" }}); err == nil {
		t.Fatal("expected usage error")
	}
	if id, err := ticketArg(fs, IO{Getenv: func(k string) string {
		if k == "ACP_TICKET" {
			return "T9"
		}
		return ""
	}}); err != nil || id != "T9" {
		t.Fatalf("env ticket %q %v", id, err)
	}
}

func TestParseScoresTable(t *testing.T) {
	tests := []struct {
		in      string
		wantErr bool
		impact  int
	}{
		{"impact=3:big", false, 3},
		{"scope=1:x", false, 0},
		{"impact=x", true, 0},
		{"nope=1:x", true, 0},
		{"impact", true, 0},
	}
	for _, tc := range tests {
		sc, err := parseScores([]string{tc.in})
		if (err != nil) != tc.wantErr || sc.Impact != tc.impact {
			t.Errorf("%q: err %v impact %d", tc.in, err, sc.Impact)
		}
	}
}

func writeConfig(t *testing.T, home, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(home, "config.yml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRoleWithoutAnArgumentSaysWhoYouAre(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("role")
	if code != ExitOK || !strings.Contains(out, "not enrolled") || !strings.Contains(out, "acp role orchestrator") {
		t.Fatalf("before enrolling: %d %q %q", code, out, errs)
	}
	h.run("role", "orchestrator")
	code, out, _ = h.run("role")
	if code != ExitOK || !strings.Contains(out, "enrolled as orchestrator") {
		t.Fatalf("after enrolling: %d %q", code, out)
	}
	if code, _, _ := h.run("role", "root"); code != ExitUsage {
		t.Fatalf("an unknown role must stay a usage error, got %d", code)
	}
}

func TestStatusAlignsColumnsForLongNames(t *testing.T) {
	h := newHarness(t)
	if code, _, errs := h.run("role", "orchestrator"); code != ExitOK {
		t.Fatalf("role: %d %q", code, errs)
	}
	long := "worker-permissions-review-with-a-long-name"
	for i, name := range []string{"short", long} {
		path := fmt.Sprintf("p%d.go", i)
		if code, out, errs := h.run("launch", "implementer", "--name", name, "--paths", path, "--text", "x"); code != ExitOK && code != ExitQueued {
			t.Fatalf("launch: %d %q %q", code, out, errs)
		}
	}
	_, out, _ := h.run("status")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("status lines %q", out)
	}
	col := func(line string) int {
		return strings.Index(line, "implementer")
	}
	if col(lines[0]) != col(lines[1]) || col(lines[0]) < 0 {
		t.Fatalf("role column not aligned:\n%s", out)
	}
}

func TestOldDriverSessionsShowAsWorker(t *testing.T) {
	h := newHarness(t)
	if code, _, errs := h.run("role", "worker"); code != ExitOK {
		t.Fatalf("enroll: %d %q", code, errs)
	}
	a, err := app.Open(context.Background(), func(k string) string { return h.env[k] }, app.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	err = a.Store.Tx(context.Background(), func(tx *store.Tx) error {
		all, err := tx.Sessions()
		for _, s := range all {
			s.Role = "driver"
			if err := tx.PutSession(s); err != nil {
				return err
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	code, out, errs := h.run("role")
	if code != ExitOK || !strings.Contains(out, "enrolled as worker") || strings.Contains(out, "launch") {
		t.Fatalf("stored driver: %d %q %q", code, out, errs)
	}
}
