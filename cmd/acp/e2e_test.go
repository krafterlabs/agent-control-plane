package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"acp/internal/proc"
)

const ruleset = `version: 1
providers:
  custom:
    adapter: generic
    max_sessions: 2
    command: ["sh", "-c", "$ACP_BIN role driver >/dev/null && $ACP_BIN report --evidence 'driver joined via generic path'; sleep 60"]
profiles:
  gen: {provider: custom, model: any, access: scoped_write}
routes:
  implementer:
    small: [gen]
    normal: [gen]
    complex: [gen]
`

type rig struct {
	t    *testing.T
	sck  string
	bin  string
	home string
	env  []string
}

func newRig(t *testing.T) *rig {
	t.Helper()
	tmuxPath, err := exec.LookPath("tmux")
	if err != nil {
		t.Skip("tmux missing")
	}
	if builtErr != nil {
		t.Fatalf("build: %v", builtErr)
	}
	dir := t.TempDir()
	bin := builtBin
	home := filepath.Join(dir, "home")
	os.MkdirAll(home, 0o755)
	os.WriteFile(filepath.Join(home, "config.yml"), []byte(ruleset), 0o644)
	sock := fmt.Sprintf("acp-e2e-%d-%d", os.Getpid(), time.Now().UnixNano())
	r := &rig{t: t, bin: bin, home: home, sck: sock}
	r.env = append(os.Environ(), "ACP_HOME="+home, "ACP_TMUX_SOCKET="+sock, "ACP_BIN="+bin, "HOME="+filepath.Join(dir, "realhome"), "TMUX=", "PATH=/usr/bin:/bin:"+filepath.Dir(tmuxPath)+":"+filepath.Dir(bin))
	t.Cleanup(func() {
		panes, _ := exec.Command("tmux", "-L", sock, "list-panes", "-a", "-F", "#{pane_pid}").Output()
		exec.Command("tmux", "-L", sock, "kill-server").Run()
		deadline := time.Now().Add(5 * time.Second)
		for _, f := range strings.Fields(string(panes)) {
			pid, _ := strconv.Atoi(f)
			for pid > 1 && proc.GroupRunning(pid) && time.Now().Before(deadline) {
				time.Sleep(10 * time.Millisecond)
			}
		}
	})
	return r
}

func (r *rig) sh(script string) (string, int) {
	cmd := exec.Command("bash", "-c", script)
	cmd.Env = r.env
	out, err := cmd.CombinedOutput()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		r.t.Fatal(err)
	}
	return string(out), code
}

func TestFullFlowWithGenericProvider(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	if out, code := r.sh(`"$ACP_BIN" launch implementer --text hi`); code == 0 {
		t.Fatalf("launch without enrollment succeeded: %s", out)
	}
	script := `
set -e
"$ACP_BIN" role orchestrator >/dev/null
out=$("$ACP_BIN" launch implementer --text 'do work' --paths 'a/**' --receipt rc-1 --json)
echo "$out"
t=$(echo "$out" | sed -n 's/.*"ticket": "\([^"]*\)".*/\1/p')
again=$("$ACP_BIN" launch implementer --text 'do work' --paths 'a/**' --receipt rc-1 --json)
echo "RETRY $again"
s=""
for i in $(seq 1 300); do
  s=$("$ACP_BIN" status "$t" || true)
  case "$s" in *reported*) break;; esac
  sleep 0.2
done
echo "STATUS $s"
case "$s" in *reported*) ;; *) echo "driver never reported within 60s"; exit 9;; esac
"$ACP_BIN" close "$t"
"$ACP_BIN" status "$t"
"$ACP_BIN" state --json
`
	out, code := r.sh(script)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if !strings.Contains(out, "STATUS ") || !strings.Contains(out, "reported") {
		t.Fatalf("driver never reported:\n%s", out)
	}
	if !strings.Contains(out, `"created": false`) {
		t.Fatalf("retry created a second ticket:\n%s", out)
	}
	if !strings.Contains(out, "closed") {
		t.Fatalf("not closed:\n%s", out)
	}
	i := strings.LastIndex(out, "{\n  \"counts\"")
	if i < 0 {
		i = strings.LastIndex(out, "\n{")
	}
	var st struct {
		Schema  int `json:"schema"`
		Tickets []struct{ ID, State string }
	}
	if err := json.Unmarshal([]byte(out[i:]), &st); err != nil {
		t.Fatalf("state json: %v\n%s", err, out[i:])
	}
	if st.Schema != 1 || len(st.Tickets) != 1 || st.Tickets[0].State != "closed" {
		t.Fatalf("state: %+v", st)
	}
}

func (r *rig) agent(cmds ...string) []string {
	cmd := exec.Command(os.Args[0], cmds...)
	cmd.Env = append(append([]string{}, r.env...), "ACP_TEST_HELPER=agent")
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("agent: %v\n%s", err, out)
	}
	return strings.Split(string(out), "EXIT ")[1:]
}

func TestMain(m *testing.M) {
	if os.Getenv("ACP_TEST_HELPER") == "agent" {
		runAgentHelper(os.Args[1:])
		return
	}
	dir, err := os.MkdirTemp("", "acp-e2e-bin-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	builtBin = filepath.Join(dir, "acp")
	if out, err := exec.Command("go", "build", "-o", builtBin, ".").CombinedOutput(); err != nil {
		builtErr = fmt.Errorf("%w\n%s", err, out)
	}
	home := filepath.Join(dir, "home")
	os.Mkdir(home, 0o700)
	os.Setenv("HOME", home)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

var (
	builtBin string
	builtErr error
)

func runAgentHelper(cmds []string) {
	for _, c := range cmds {
		cmd := exec.Command("bash", "-c", c)
		var stdout, stderr strings.Builder
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		code := 0
		if err := cmd.Run(); err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else {
				code = 1
			}
		}
		fmt.Printf("EXIT %d\n%s%s", code, stdout.String(), stderr.String())
	}
}

func TestSeparateCallsShareAgentIdentity(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	res := r.agent(
		`"$ACP_BIN" role orchestrator`,
		`"$ACP_BIN" launch implementer --text one --paths 'x/**' --json`,
		`"$ACP_BIN" launch implementer --text two --paths 'x/y' --json`,
	)
	if !strings.HasPrefix(res[0], "0") || !strings.HasPrefix(res[1], "0") {
		t.Fatalf("enrollment did not survive across calls:\n%v", res)
	}
	if !strings.HasPrefix(res[2], "3") || !strings.Contains(res[2], "write scope overlaps") {
		t.Fatalf("expected queued exit 3 with reason:\n%s", res[2])
	}
}

func TestOtherAgentCannotCloseOrLaunch(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	res := r.agent(`"$ACP_BIN" role orchestrator`, `"$ACP_BIN" launch implementer --text one --json`)
	var tk struct{ Ticket string }
	body := res[1][strings.Index(res[1], "{"):]
	if err := json.Unmarshal([]byte(body), &tk); err != nil {
		t.Fatalf("%v\n%s", err, res[1])
	}

	other := r.agent(
		`"$ACP_BIN" close `+tk.Ticket+` --dropped --reason hijack`,
		`"$ACP_BIN" launch implementer --text x`,
	)
	for _, o := range other {
		if strings.HasPrefix(o, "0") {
			t.Fatalf("unenrolled agent succeeded: %s", o)
		}
	}

	other = r.agent(`"$ACP_BIN" role orchestrator`, `"$ACP_BIN" close `+tk.Ticket+` --dropped --reason hijack`)
	if !strings.HasPrefix(other[1], "1") || !strings.Contains(other[1], "does not own") {
		t.Fatalf("non-owner closed: %s", other[1])
	}
}

func TestDoctorAndUsage(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	out, code := r.sh(`"$ACP_BIN" doctor`)
	if code != 0 || !strings.Contains(out, "ruleset") {
		t.Fatalf("%d %s", code, out)
	}
	if _, code := r.sh(`"$ACP_BIN" nonsense`); code != 2 {
		t.Errorf("unknown command exit %d", code)
	}
	if _, code := r.sh(`"$ACP_BIN" launch`); code != 2 {
		t.Errorf("usage exit %d", code)
	}
}

func TestSetupRefusesLiveHome(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	out, code := r.sh(`"$ACP_BIN" setup --apply`)
	if code == 0 || !strings.Contains(out, "acp setup -g") {
		t.Fatalf("live apply was not refused: %d %s", code, out)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(r.home), "realhome", ".claude")); !os.IsNotExist(err) {
		t.Fatal("live home was written")
	}
}

func TestNativeHooksDedupeAndAdvisorIsInert(t *testing.T) {
	t.Parallel()
	r := newRig(t)

	out, code := r.sh(`echo '{"session_id":"s1","agent_id":"a1"}' | "$ACP_BIN" hook claude subagent-start`)
	if code != 0 || strings.TrimSpace(out) != "" {
		t.Fatalf("%d %q", code, out)
	}
	if _, err := os.Stat(filepath.Join(r.home, "acp.db")); !os.IsNotExist(err) {
		t.Fatal("hook created a ledger")
	}
	res := r.agent(`"$ACP_BIN" role orchestrator`, `"$ACP_BIN" launch implementer --text x --json`)
	_ = res
	send := func(ev, payload string) {
		if o, c := r.sh(`echo '` + payload + `' | "$ACP_BIN" hook claude ` + ev); c != 0 {
			t.Fatalf("hook exit %d: %s", c, o)
		}
	}
	send("subagent-start", `{"session_id":"s1","agent_id":"a1"}`)
	send("subagent-start", `{"session_id":"s1","agent_id":"a1"}`)
	send("subagent-stop", `{"session_id":"s1","agent_id":"a1"}`)
	send("subagent-stop", `{"session_id":"s1","agent_id":"a2"}`)
	send("subagent-start", `{"session_id":"s1","agent_id":"a3"}`)
	send("advisor", `{"session_id":"s1"}`)
	if o, c := r.sh(`echo 'not json' | "$ACP_BIN" hook claude subagent-start`); c != 0 {
		t.Fatalf("garbage payload broke the host agent: %d %s", c, o)
	}
	out, _ = r.sh(`"$ACP_BIN" state --json`)
	var st struct {
		Native []struct {
			Running, Done, Stale int
			Subagents            []struct{ ID, State string }
		}
		Advisor struct {
			State    string
			Observed int `json:"observed_calls"`
		}
		Counts  map[string]int
		Tickets []struct{ State string }
	}
	if err := json.Unmarshal([]byte(out), &st); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(st.Native) != 1 || st.Native[0].Running != 1 || st.Native[0].Done != 2 {
		t.Fatalf("native: %+v", st.Native)
	}
	if st.Advisor.Observed != 1 {
		t.Fatalf("advisor: %+v", st.Advisor)
	}
	if len(st.Tickets) != 1 {
		t.Fatalf("native subagents were counted as work: %+v", st.Tickets)
	}
}

func TestDocumentedClaudeHookPayloads(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.agent(`"$ACP_BIN" role orchestrator`, `"$ACP_BIN" launch implementer --text x --json`)
	for _, c := range [][2]string{{"subagent-start", "claude_subagent_start.json"}, {"subagent-stop", "claude_subagent_stop.json"}} {
		f, _ := filepath.Abs(filepath.Join(TESTDATA, "hooks", c[1]))
		if out, code := r.sh(`"$ACP_BIN" hook claude ` + c[0] + ` < ` + f); code != 0 || strings.TrimSpace(out) != "" {
			t.Fatalf("%s: exit %d %q (a rejected payload prints a warning)", c[1], code, out)
		}
	}
	out, _ := r.sh(`"$ACP_BIN" state --json`)
	var st struct {
		Native []struct {
			Parent        string
			Running, Done int
			Subagents     []struct{ ID, State string }
		}
	}
	if err := json.Unmarshal([]byte(out), &st); err != nil || len(st.Native) != 1 {
		t.Fatalf("%v\n%s", err, out)
	}
	n := st.Native[0]
	if n.Parent != "abc123" || n.Running != 1 || n.Done != 1 {
		t.Fatalf("documented payloads not understood: %+v", n)
	}
}

func TestOnlyOrchestratorsLaunchAndClose(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	res := r.agent(`"$ACP_BIN" role driver`, `"$ACP_BIN" launch implementer --text x`)
	if !strings.HasPrefix(res[0], "0") || strings.HasPrefix(res[1], "0") || !strings.Contains(res[1], "orchestrator") {
		t.Fatalf("a driver launched work: %v", res)
	}
	res = r.agent(`"$ACP_BIN" role orchestrator`, `"$ACP_BIN" launch implementer --text x --json`)
	if !strings.HasPrefix(res[1], "0") {
		t.Fatalf("orchestrator refused: %v", res)
	}
}

func TestTickFindsLostTerminalsAndDoctorChecks(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	rs := strings.Replace(ruleset, `command: ["sh", "-c", "$ACP_BIN role driver >/dev/null && $ACP_BIN report --evidence 'driver joined via generic path'; sleep 60"]`, `command: ["sh", "-c", "exit 0"]`, 1)
	os.WriteFile(filepath.Join(r.home, "config.yml"), []byte(rs), 0o644)
	res := r.agent(`"$ACP_BIN" role orchestrator`, `"$ACP_BIN" launch implementer --text x --json`)
	if !strings.HasPrefix(res[1], "0") {
		t.Fatal(res)
	}
	time.Sleep(500 * time.Millisecond)
	if out, code := r.sh(`"$ACP_BIN" tick`); code != 0 {
		t.Fatalf("tick: %d %s", code, out)
	}
	out, _ := r.sh(`"$ACP_BIN" status`)
	if !strings.Contains(out, "blocked") || !strings.Contains(out, "terminal lost") {
		t.Fatalf("a vanished worker must be noticed by tick:\n%s", out)
	}
	out, _ = r.sh(`"$ACP_BIN" doctor --json`)
	for _, want := range []string{"tmux version", "acp on PATH"} {
		if !strings.Contains(out, want) {
			t.Errorf("doctor lacks %q:\n%s", want, out)
		}
	}
}

func TestQuotaReadFromClaudeAppliesTheCeiling(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	stub := t.TempDir()
	os.WriteFile(filepath.Join(stub, "claude"), []byte("#!/bin/sh\nexit 0\n"), 0o755)
	r.env = append(r.env, r.env[len(r.env)-1]+string(os.PathListSeparator)+stub)
	rs := strings.Replace(ruleset, "max_sessions: 2", "max_sessions: 2\n    quota_ceiling_pct: 50", 1)
	rs = strings.Replace(rs, "adapter: generic", "adapter: claude", 1)
	rs = regexp.MustCompile(`(?m)^    command:.*\n`).ReplaceAllString(rs, "")
	os.WriteFile(filepath.Join(r.home, "config.yml"), []byte(rs), 0o644)
	r.agent(`"$ACP_BIN" role orchestrator`)
	realhome := filepath.Join(filepath.Dir(r.home), "realhome")
	os.MkdirAll(realhome, 0o755)
	cache := fmt.Sprintf(`{"cachedUsageUtilization":{"fetchedAtMs":%d,"utilization":{"seven_day":{"utilization":80,"resets_at":%q}}}}`, time.Now().UnixMilli(), time.Now().Add(time.Hour).Format(time.RFC3339))
	os.WriteFile(filepath.Join(realhome, ".claude.json"), []byte(cache), 0o600)
	out, _ := r.sh(`"$ACP_BIN" quota`)
	if !strings.Contains(out, "custom") || !strings.Contains(out, "80%") || !strings.Contains(out, "week") {
		t.Fatalf("%s", out)
	}
	res := r.agent(`"$ACP_BIN" role orchestrator`, `"$ACP_BIN" launch implementer --text x --json`)
	if !strings.HasPrefix(res[1], "3") || !strings.Contains(res[1], "quota 80%") {
		t.Fatalf("launch over the ceiling must queue with the reason: %v", res[1])
	}
	if out, code := r.sh(`"$ACP_BIN" launch --preview implementer --text x`); code != 0 || !strings.Contains(out, "quota 80%") {
		t.Fatalf("preview must say the same: %s", out)
	}
}

func TestLargeBriefLaunchesThroughTmux(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	out := filepath.Join(t.TempDir(), "size")
	rs := strings.Replace(ruleset, `command: ["sh", "-c", "$ACP_BIN role driver >/dev/null && $ACP_BIN report --evidence 'driver joined via generic path'; sleep 60"]`,
		`command: ["sh", "-c", "wc -c < \"$ACP_BRIEF_FILE\" > `+out+`; sleep 30"]`, 1)
	os.WriteFile(filepath.Join(r.home, "config.yml"), []byte(rs), 0o644)
	big := filepath.Join(t.TempDir(), "brief.md")
	os.WriteFile(big, []byte(strings.Repeat("x", 30*1024)), 0o644)
	res := r.agent(`"$ACP_BIN" role orchestrator`, `"$ACP_BIN" launch implementer --brief `+big+` --json`)
	if !strings.HasPrefix(res[1], "0") || !strings.Contains(res[1], `"state": "running"`) {
		t.Fatalf("30 KB brief did not launch: %s", res[1])
	}
	var got string
	for i := 0; i < 40 && strings.TrimSpace(got) != "30720"; i++ {
		time.Sleep(100 * time.Millisecond)
		b, _ := os.ReadFile(out)
		got = string(b)
	}
	if strings.TrimSpace(got) != "30720" {
		t.Fatalf("worker saw %q bytes", got)
	}
	st, err := os.Stat(filepath.Join(r.home, "briefs"))
	if err != nil || st.Mode().Perm() != 0o700 {
		t.Fatalf("briefs dir: %v %v", st, err)
	}
}

const TESTDATA = "../../testdata/cmd/acp"
