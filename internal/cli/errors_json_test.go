package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWantsJSON(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{nil, false},
		{[]string{"send", "T1", "hi"}, false},
		{[]string{"send", "--json", "T1", "hi"}, true},
		{[]string{"close", "-json", "nope"}, true},
		{[]string{"status", "--jsonify"}, false},
		{[]string{"send", "parser", "--", "--json"}, false},
	}
	for _, tc := range tests {
		if got := wantsJSON(tc.args); got != tc.want {
			t.Fatalf("wantsJSON(%v) = %v, want %v", tc.args, got, tc.want)
		}
	}
}

func TestErrorJSONMarshalsFields(t *testing.T) {
	line, err := errorJSON("send", "usage: acp send [--json] TICKET MESSAGE", ExitUsage, "usage")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(line, &m); err != nil {
		t.Fatalf("invalid json: %q %v", line, err)
	}
	if m["error"] != "usage: acp send [--json] TICKET MESSAGE" {
		t.Fatalf("error field: %v", m["error"])
	}
	if int(m["exit_code"].(float64)) != ExitUsage {
		t.Fatalf("exit_code: %v", m["exit_code"])
	}
	if m["command"] != "send" {
		t.Fatalf("command: %v", m["command"])
	}
	if m["kind"] != "usage" {
		t.Fatalf("kind: %v", m["kind"])
	}
}

func TestRunFailureJSONUsage(t *testing.T) {
	h := newHarness(t)
	codeNoJSON, _, errsNoJSON := h.run("send")
	code, out, errs := h.run("send", "--json")
	if code != ExitUsage || codeNoJSON != ExitUsage {
		t.Fatalf("exit codes: with json %d without %d", code, codeNoJSON)
	}
	if out != "" {
		t.Fatalf("stdout %q", out)
	}
	textLine, jsonLine := splitStderrTextAndJSON(errs)
	if textLine != errsNoJSON {
		t.Fatalf("text line %q want %q", textLine, errsNoJSON)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(jsonLine), &m); err != nil {
		t.Fatalf("json line %q: %v", jsonLine, err)
	}
	if m["kind"] != "usage" || int(m["exit_code"].(float64)) != ExitUsage || m["command"] != "send" {
		t.Fatalf("payload %v", m)
	}
}

func TestRunFailureJSONError(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("role", "orchestrator")
	if code != ExitOK {
		t.Fatalf("orchestrator: %d %q", code, errs)
	}
	codeNoJSON, _, errsNoJSON := h.run("status", "nosuchticket")
	code, out, errs = h.run("status", "nosuchticket", "--json")
	if code != ExitError || codeNoJSON != ExitError {
		t.Fatalf("exit codes: with json %d without %d", code, codeNoJSON)
	}
	if out != "" {
		t.Fatalf("stdout %q", out)
	}
	textLine, jsonLine := splitStderrTextAndJSON(errs)
	if textLine != errsNoJSON {
		t.Fatalf("text line %q want %q", textLine, errsNoJSON)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(jsonLine), &m); err != nil {
		t.Fatalf("json line %q: %v", jsonLine, err)
	}
	if m["kind"] != "error" || int(m["exit_code"].(float64)) != ExitError || m["command"] != "status" {
		t.Fatalf("payload %v", m)
	}
	if !strings.Contains(m["error"].(string), `no ticket "nosuchticket"`) {
		t.Fatalf("error message %v", m["error"])
	}
}

func TestRunFailureJSONUnknownCommand(t *testing.T) {
	h := newHarness(t)
	wantText := "acp: unknown command \"nope\"; run 'acp help' for the list\n"
	code, out, errs := h.run("nope", "--json")
	if code != ExitUsage {
		t.Fatalf("exit %d", code)
	}
	if out != "" {
		t.Fatalf("stdout %q", out)
	}
	textLine, jsonLine := splitStderrTextAndJSON(errs)
	if textLine != wantText {
		t.Fatalf("text line %q want %q", textLine, wantText)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(jsonLine), &m); err != nil {
		t.Fatalf("json line %q: %v", jsonLine, err)
	}
	if m["kind"] != "usage" || int(m["exit_code"].(float64)) != ExitUsage || m["command"] != "nope" {
		t.Fatalf("payload %v", m)
	}
}

func splitStderrTextAndJSON(errs string) (string, string) {
	errs = strings.TrimSuffix(errs, "\n")
	i := strings.LastIndex(errs, "\n")
	if i < 0 {
		return errs, ""
	}
	return errs[:i+1], errs[i+1:]
}
