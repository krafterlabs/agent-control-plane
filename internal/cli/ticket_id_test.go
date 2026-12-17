package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"acp/internal/task"
)

func tk(id, name string, s task.State) task.Ticket {
	return task.Ticket{ID: id, State: s, Brief: task.Brief{Name: name, Role: "implementer"}}
}

func TestTicketsAreFoundByName(t *testing.T) {
	h := newHarness(t)
	if code, _, errs := h.run("role", "orchestrator"); code != ExitOK {
		t.Fatalf("role: %d %q", code, errs)
	}
	var ids []string
	for _, n := range []string{"parser", "lexer"} {
		code, out, errs := h.run("launch", "--json", "implementer", "--name", n, "--paths", n+".go", "--text", "do "+n)
		if code != ExitOK && code != ExitQueued {
			t.Fatalf("launch: %d %q %q", code, out, errs)
		}
		var rec struct {
			Ticket string `json:"ticket"`
		}
		if err := json.Unmarshal([]byte(out), &rec); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, rec.Ticket)
	}
	code, out, errs := h.run("status", "parser")
	if code != ExitOK && code != ExitQueued || !strings.HasPrefix(out, "parser ") || strings.Contains(out, ids[0]) {
		t.Fatalf("status by name must print the name, not the ID: %d %q %q", code, out, errs)
	}
	if code, out, _ := h.run("status", ids[1]); !strings.HasPrefix(out, "lexer ") {
		t.Fatalf("the full ID still works: %d %q", code, out)
	}
	code, out, errs = h.run("close", "parser", "--dropped", "--reason", "x")
	if code != ExitOK || out != "closed parser as dropped\n" {
		t.Fatalf("close by name: %d %q %q", code, out, errs)
	}
	if _, _, errs := h.run("status", "nope"); !strings.Contains(errs, `no ticket "nope"`) {
		t.Fatalf("got %q", errs)
	}
}

func TestMatchTicket(t *testing.T) {
	ts := []task.Ticket{tk("id-1", "a", task.Closed), tk("id-2", "a", task.Running), tk("id-3", "b", task.Closed), tk("id-4", "b", task.Closed)}
	for _, c := range []struct {
		ref, want, err string
	}{
		{"id-3", "id-3", ""},
		{"a", "id-2", ""},
		{"b", "", `2 tickets are named "b"`},
		{"zzz", "", `no ticket "zzz"`},
		{"", "", `no ticket ""`},
		{"id", "", `no ticket "id"`},
	} {
		got, err := matchTicket(c.ref, ts)
		switch {
		case c.err == "" && (err != nil || got.ID != c.want):
			t.Fatalf("%q: got %q %v, want %s", c.ref, got.ID, err, c.want)
		case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
			t.Fatalf("%q: got %v, want error %q", c.ref, err, c.err)
		}
	}
}
