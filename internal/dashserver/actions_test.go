package dashserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"acp/internal/constants"
	"acp/internal/types"
)

func TestActionArgs(t *testing.T) {
	cases := []struct {
		in   types.DashAction
		want string
	}{
		{types.DashAction{Action: "accept", Ticket: "fix"}, "close --operator --json fix"},
		{types.DashAction{Action: "fail", Ticket: "fix", Text: "bad"}, "close --operator --failed --reason=bad --json fix"},
		{types.DashAction{Action: "stop", Ticket: "fix"}, "close --operator --dropped --reason=from the dashboard --json fix"},
		{types.DashAction{Action: "rework", Ticket: "fix"}, "rework --operator --json fix"},
		{types.DashAction{Action: "review", Ticket: "fix"}, "launch --operator --json --review=fix code-reviewer"},
		{types.DashAction{Action: "send", Ticket: "fix", Text: "--all"}, "send --operator --json -- fix --all"},
		{types.DashAction{Action: "launch", Role: "implementer", Name: "n", CWD: "/w", Paths: "a/**", Text: "secret"}, "launch --operator --json --cwd=/w --brief=/b --name=n --paths=a/** implementer"},
		{types.DashAction{Action: "launch", Role: "researcher", CWD: "/w", ReadOnly: true, Text: "q"}, "launch --operator --json --cwd=/w --brief=/b --read-only researcher"},
	}
	for _, c := range cases {
		got, err := actionArgs(c.in, "/b")
		if err != nil || strings.Join(got, " ") != c.want {
			t.Errorf("%s: %q %v, want %q", c.in.Action, strings.Join(got, " "), err, c.want)
		}
	}
	for _, bad := range []types.DashAction{
		{Action: "accept", Ticket: "--all"},
		{Action: "accept"},
		{Action: "shell", Ticket: "fix"},
		{Action: "send", Ticket: "fix"},
		{Action: "launch", Role: "-x", CWD: "/w", Text: "t"},
		{Action: "launch", Role: "r", CWD: "rel", Text: "t"},
		{Action: "launch", Role: "r", CWD: "/w"},
	} {
		if args, err := actionArgs(bad, "/b"); err == nil {
			t.Errorf("%+v: accepted as %v", bad, args)
		}
	}
}

func doAction(h http.Handler, code, origin, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", constants.DASHBOARD_ROUTE_API_DO, strings.NewReader(body))
	req.Host = wantHostPort()
	req.Header.Set("Origin", origin)
	if code != "" {
		req.Header.Set(constants.DASHBOARD_HEADER_CODE, code)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestDoNeedsTheCodeAndTheOrigin(t *testing.T) {
	run := &fakeRun{stdout: []byte(`{}`)}
	cfg := testCfg()
	cfg.Code = "s3cret"
	h := Handler(cfg, run, nil, nil)
	origin, body := "http://"+wantHostPort(), `{"action":"accept","ticket":"fix"}`
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"no code":      doAction(h, "", origin, body),
		"wrong code":   doAction(h, "nope", origin, body),
		"other origin": doAction(h, "s3cret", "http://evil.example", body),
		"actions off":  doAction(Handler(testCfg(), run, nil, nil), "", origin, body),
	} {
		if rec.Code != http.StatusForbidden || run.lastArgs != nil {
			t.Fatalf("%s: %d ran %v", name, rec.Code, run.lastArgs)
		}
	}
	if rec := doAction(h, "s3cret", origin, body); rec.Code != http.StatusOK || !slices.Contains(run.lastArgs, "fix") {
		t.Fatalf("%d %s %v", rec.Code, rec.Body, run.lastArgs)
	}
	if rec := doAction(h, "s3cret", origin, "{"); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad json: %d", rec.Code)
	}
}

func TestLaunchBriefTravelsInAPrivateFile(t *testing.T) {
	cfg := testCfg()
	cfg.Code = "c"
	run := &briefRun{}
	rec := doAction(Handler(cfg, run, nil, nil), "c", "http://"+wantHostPort(), `{"action":"launch","role":"implementer","cwd":"/w","text":"the brief"}`)
	if rec.Code != http.StatusOK || run.text != "the brief" || run.mode != 0o600 || strings.Contains(strings.Join(run.lastArgs, " "), "the brief") {
		t.Fatalf("%d %q %o %v", rec.Code, run.text, run.mode, run.lastArgs)
	}
	if _, err := os.Stat(run.path); !os.IsNotExist(err) {
		t.Fatalf("brief left behind: %v", err)
	}
}

type briefRun struct {
	fakeRun
	path, text string
	mode       os.FileMode
}

func (b *briefRun) Run(ctx context.Context, args ...string) ([]byte, string, int, error) {
	for _, a := range args {
		if p, ok := strings.CutPrefix(a, "--brief="); ok {
			data, _ := os.ReadFile(p)
			info, err := os.Stat(p)
			if err != nil {
				return nil, "", 0, err
			}
			b.path, b.text, b.mode = p, string(data), info.Mode().Perm()
		}
	}
	b.lastArgs = args
	return []byte(`{}`), "", 3, nil
}

func TestSettingsCanBeChangedButNeverACommand(t *testing.T) {
	for key, value := range map[string]string{
		"retention_days": "30", "review_required": `["implementer"]`, "providers::claude::max_sessions": "2",
		"profiles::codex_review::access": `"read_only"`, "routes::implementer::small": `["balanced"]`, "scoring::bands::small": "[0,2]",
		"usage::providers::claude::window_tokens": "5",
	} {
		got, err := actionArgs(types.DashAction{Action: "setting", Key: key, Value: value}, "")
		if err != nil || !slices.Equal(got, []string{"config", "set", "--", key, value}) {
			t.Errorf("%s: %q %v", key, got, err)
		}
	}
	for _, key := range []string{
		"providers::claude::command", "providers::claude::adapter", "providers::claude", "providers", "providers.claude.command",
		"profiles::x::command", "version", "Retention_days", "providers::claude::command::0", "--json",
	} {
		if args, err := actionArgs(types.DashAction{Action: "setting", Key: key, Value: "1"}, ""); err == nil {
			t.Errorf("%s: accepted as %v", key, args)
		}
	}
}

func TestConfigReadLeavesCommandsOut(t *testing.T) {
	run := &fakeRun{stdout: []byte(`{"providers":{"c":{"command":["secret"],"max_sessions":1}},"retention_days":90}`)}
	req := httptest.NewRequest("GET", constants.DASHBOARD_ROUTE_API_CONFIG, nil)
	req.Host = wantHostPort()
	rec := httptest.NewRecorder()
	Handler(testCfg(), run, nil, nil).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "secret") || !strings.Contains(rec.Body.String(), "max_sessions") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if strings.Join(run.lastArgs, " ") != "config show --effective --json" {
		t.Fatalf("ran %v", run.lastArgs)
	}
}

func TestAFailedActionSaysWhy(t *testing.T) {
	cfg := testCfg()
	cfg.Code = "c"
	run := &fakeRun{stderr: "worktree /w on branch acp/x\nacp launch: decoding failed:\n\n* 'bands[0]' is not a number\n", code: 1}
	rec := doAction(Handler(cfg, run, nil, nil), "c", "http://"+wantHostPort(), `{"action":"accept","ticket":"fix"}`)
	want := `worktree /w on branch acp/x acp launch: decoding failed: * 'bands[0]' is not a number`
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), want) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestRolesAndProfilesFromThePage(t *testing.T) {
	cases := []struct {
		in   types.DashAction
		want []string
	}{
		{types.DashAction{Action: "role-add", Name: "auditor", Access: "read", Description: "checks", Text: "--force"}, []string{"roles", "add", "--access=read", "--description=checks", "--body=--force", "--", "auditor"}},
		{types.DashAction{Action: "role-remove", Name: "auditor"}, []string{"roles", "remove", "--", "auditor"}},
		{types.DashAction{Action: "schedule-remove", Name: "nightly"}, []string{"schedule", "--operator", "remove", "nightly"}},
		{types.DashAction{Action: "launch", Role: "implementer", CWD: "/w", Text: "x", Name: "n", Every: "24h", Goal: "v1"}, []string{"launch", "--operator", "--json", "--cwd=/w", "--brief=", "--name=n", "--goal=v1", "--every=24h", "implementer"}},
		{types.DashAction{Action: "unset", Key: "profiles::mine"}, []string{"config", "unset", "--", "profiles::mine"}},
		{types.DashAction{Action: "pause", Ticket: "fix"}, []string{"pause", "--operator", "--json", "fix"}},
		{types.DashAction{Action: "resume", Ticket: "fix"}, []string{"resume", "--operator", "--json", "fix"}},
		{types.DashAction{Action: "priority", Ticket: "fix", Value: "high"}, []string{"priority", "--operator", "--json", "fix", "high"}},
		{types.DashAction{Action: "queue-pause"}, []string{"pause", "--operator", "--json", "--queue"}},
		{types.DashAction{Action: "queue-resume"}, []string{"resume", "--operator", "--json", "--queue"}},
		{types.DashAction{Action: "setting", Key: "profiles::mine", Value: "{}"}, []string{"config", "set", "--", "profiles::mine", "{}"}},
	}
	for _, c := range cases {
		got, err := actionArgs(c.in, "")
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%s: %q %v", c.in.Action, got, err)
		}
	}
	for _, bad := range []types.DashAction{
		{Action: "role-add", Name: "-x", Access: "read"}, {Action: "role-add", Name: "a", Access: "root"}, {Action: "role-remove", Name: "../x"},
		{Action: "unset", Key: "providers::claude"}, {Action: "unset", Key: "retention_days"},
	} {
		if args, err := actionArgs(bad, ""); err == nil {
			t.Errorf("%+v: accepted as %v", bad, args)
		}
	}
}

func TestRolesAreReadThroughTheBinary(t *testing.T) {
	run := &fakeRun{stdout: []byte(`[{"name":"implementer"}]`)}
	req := httptest.NewRequest("GET", constants.DASHBOARD_ROUTE_API_ROLES, nil)
	req.Host = wantHostPort()
	rec := httptest.NewRecorder()
	Handler(testCfg(), run, nil, nil).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.Join(run.lastArgs, " ") != "roles list --json" {
		t.Fatalf("%d %v", rec.Code, run.lastArgs)
	}
}

type ctxRun struct {
	fakeRun
	err      error
	deadline bool
}

func (c *ctxRun) Run(ctx context.Context, args ...string) ([]byte, string, int, error) {
	c.err = ctx.Err()
	_, c.deadline = ctx.Deadline()
	return []byte(`{}`), "", 0, nil
}

func TestAnActionFinishesWhenTheBrowserGoesAway(t *testing.T) {
	cfg := testCfg()
	cfg.Code = "c"
	run := &ctxRun{}
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequestWithContext(gone, "POST", constants.DASHBOARD_ROUTE_API_DO, strings.NewReader(`{"action":"accept","ticket":"fix"}`))
	req.Host = wantHostPort()
	req.Header.Set("Origin", "http://"+wantHostPort())
	req.Header.Set(constants.DASHBOARD_HEADER_CODE, "c")
	Handler(cfg, run, nil, nil).ServeHTTP(httptest.NewRecorder(), req)
	if run.err != nil || !run.deadline {
		t.Fatalf("command context: err=%v deadline=%v", run.err, run.deadline)
	}
}

func TestDetailNeedsTheCode(t *testing.T) {
	cases := []struct {
		name, code, header, body string
		want                     int
	}{
		{"actions off", "", "", `{"ticket":"T1"}`, http.StatusForbidden},
		{"wrong code", "right", "wrong", `{"ticket":"T1"}`, http.StatusForbidden},
		{"a flag is not a ticket", "right", "right", `{"ticket":"--all"}`, http.StatusBadRequest},
		{"allowed", "right", "right", `{"ticket":"T1"}`, http.StatusOK},
	}
	for _, c := range cases {
		run := &fakeRun{stdout: []byte(`{"id":"T1","brief":"b","report":"r"}`)}
		h := Handler(types.DashConfig{Port: 6900, Code: c.code}, run, nil, nil)
		r := httptest.NewRequest(http.MethodPost, "/api/detail", strings.NewReader(c.body))
		r.Host = wantHostPort()
		r.Header.Set("Origin", "http://"+wantHostPort())
		r.Header.Set(constants.DASHBOARD_HEADER_CODE, c.header)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s: %d %s", c.name, w.Code, w.Body)
		}
		if c.want != http.StatusOK && run.lastArgs != nil {
			t.Errorf("%s: ran %v", c.name, run.lastArgs)
		}
		if c.want == http.StatusOK && !slices.Equal(run.lastArgs, []string{"status", "--detail", "--json", "T1"}) {
			t.Errorf("%s: ran %v", c.name, run.lastArgs)
		}
	}
}
