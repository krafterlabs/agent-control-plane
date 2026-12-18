package web

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestIndexReturnsHTML(t *testing.T) {
	b := Index()
	if len(b) == 0 {
		t.Fatal("empty")
	}
	if !strings.HasPrefix(string(b), "<!DOCTYPE html>") {
		t.Fatalf("bad prefix %q", b[:min(40, len(b))])
	}
}

func TestIndexSafetyAndRoutes(t *testing.T) {
	s := string(Index())
	for _, bad := range []string{"<script src", "<link", "innerHTML", "eval(", "document.write"} {
		if strings.Contains(s, bad) {
			t.Fatalf("contains %q", bad)
		}
	}
	for _, need := range []string{"#agents", "#queue", "#events", "#graph", "#progress", "#config", "X-ACP-Token", "/api/state", "/api/graph", "/api/events"} {
		if !strings.Contains(s, need) {
			t.Fatalf("missing %q", need)
		}
	}
	lower := strings.ToLower(s)
	for i := 0; i < len(lower)-7; i++ {
		if lower[i:i+7] == "http://" || (i+8 <= len(lower) && lower[i:i+8] == "https://") {
			snip := s[max(0, i-20):min(len(s), i+60)]
			if !strings.Contains(snip, "www.w3.org/2000/svg") {
				t.Fatalf("external URL at %d: %q", i, snip)
			}
		}
	}
	for _, uri := range []string{"data:image/", "data:font/", "data:application/", "url(data:"} {
		if strings.Contains(lower, uri) {
			t.Fatalf("data URI pattern %q", uri)
		}
	}
	if len(Index()) > 48*1024 {
		t.Fatalf("size %d over 48KB", len(Index()))
	}
}

func TestStateFixture(t *testing.T) {
	raw, err := os.ReadFile("../testdata/web/state.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Tickets []struct {
			State string `json:"state"`
		} `json:"tickets"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	states := map[string]bool{}
	for _, tk := range doc.Tickets {
		states[tk.State] = true
	}
	if len(states) < 4 {
		t.Fatalf("need 4 states got %v", states)
	}
}

func TestIndexClearsTokenFromURL(t *testing.T) {
	s := string(Index())
	if !strings.Contains(s, "replaceState") {
		t.Fatal("missing replaceState")
	}
	if !strings.Contains(s, "Open the URL printed by acp dashboard again") {
		t.Fatal("missing 403 reload message")
	}
}

func TestIndexGraphRefetches(t *testing.T) {
	s := string(Index())
	if strings.Contains(s, "graphDone") {
		t.Fatal("graphDone must not remain")
	}
}

func TestIndexSSEPlainDataPrefix(t *testing.T) {
	s := string(Index())
	if strings.Contains(s, `dat"+"a: `) {
		t.Fatal("split SSE data prefix")
	}
	if !strings.Contains(s, `pfx="data: "`) {
		t.Fatal("missing plain data: prefix")
	}
}
