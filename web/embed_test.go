package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const WEB_TESTDATA = "../testdata/web"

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
	raw, err := os.ReadFile(filepath.Join(WEB_TESTDATA, "state.json"))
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

func TestEmbedTestUsesTestdataConstant(t *testing.T) {
	src, err := os.ReadFile("embed_test.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), `const WEB_TESTDATA = "../testdata/web"`) {
		t.Fatal("missing WEB_TESTDATA constant")
	}
	if strings.Contains(string(src), `"../testdata/web"`) && !strings.Contains(string(src), "WEB_TESTDATA") {
		t.Fatal("fixture path must use WEB_TESTDATA")
	}
}

func TestIndexSSEBackoffAndDoneEvents(t *testing.T) {
	s := string(Index())
	if !strings.Contains(s, "RECONNECT_CAP=30000") {
		t.Fatal("missing RECONNECT_CAP backoff cap")
	}
	onEv := substringThrough(s, "function onEvent", "function parseChunk")
	if onEv == "" {
		t.Fatal("missing onEvent")
	}
	doneAt := strings.Index(onEv, `ev.kind==="done"`)
	unshiftAt := strings.Index(onEv, "events.unshift")
	if doneAt < 0 || unshiftAt < 0 || doneAt > unshiftAt {
		t.Fatal("onEvent must return before inserting done into events")
	}
}

func TestIndexCapsTicketHistory(t *testing.T) {
	s := string(Index())
	push := substringThrough(s, "function pushHist", "function ")
	if push == "" {
		t.Fatal("missing pushHist")
	}
	if !strings.Contains(push, ">50") || !strings.Contains(push, "shift()") {
		t.Fatal("pushHist must cap history at 50")
	}
}

func substringThrough(s, start, next string) string {
	i := strings.Index(s, start)
	if i < 0 {
		return ""
	}
	rest := s[i:]
	j := strings.Index(rest[len(start):], next)
	if j < 0 {
		return rest
	}
	return rest[:len(start)+j]
}
