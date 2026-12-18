package usage

import (
	"os"
	"path/filepath"
	"testing"

	"acp/internal/types"
)

func TestGrokSession(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join(USAGE_TESTDATA, "grok_session.json"))
	if err != nil {
		t.Fatal(err)
	}
	twoModel := []byte(`{"session":{"inputTokens":100,"outputTokens":20,"cachedReadTokens":30,"cacheCreationTokens":5,"primaryModelId":"grok-4.5","modelUsage":{"grok-4.5":{},"grok-4.6":{}}}}`)
	cases := []struct {
		name    string
		in      []byte
		want    types.UsageSplit
		wantMod string
		wantOK  bool
	}{
		{
			name:    "real fixture",
			in:      fixture,
			want:    types.UsageSplit{Input: 78663, Output: 10588, CacheWrite: 0, CacheRead: 290560},
			wantMod: "grok-4.5",
			wantOK:  true,
		},
		{name: "not json", in: []byte("not json"), wantOK: false},
		{name: "empty object", in: []byte("{}"), wantOK: false},
		{
			name:   "negative counter",
			in:     []byte(`{"session":{"inputTokens":-1,"outputTokens":10}}`),
			wantOK: false,
		},
		{
			name:   "all zero counters",
			in:     []byte(`{"session":{"inputTokens":0,"outputTokens":0,"cachedReadTokens":0,"cacheCreationTokens":0}}`),
			wantOK: false,
		},
		{
			name:    "cached larger than input",
			in:      []byte(`{"session":{"inputTokens":100,"outputTokens":10,"cachedReadTokens":200,"cacheCreationTokens":0,"primaryModelId":"grok-4.5"}}`),
			want:    types.UsageSplit{Input: 0, Output: 10, CacheWrite: 0, CacheRead: 200},
			wantMod: "grok-4.5",
			wantOK:  true,
		},
		{
			name:    "two model session",
			in:      twoModel,
			want:    types.UsageSplit{Input: 70, Output: 20, CacheWrite: 5, CacheRead: 30},
			wantMod: "grok-4.5",
			wantOK:  true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, model, ok := GrokSession(c.in)
			if ok != c.wantOK {
				t.Fatalf("ok = %v, want %v", ok, c.wantOK)
			}
			if !c.wantOK {
				return
			}
			if got != c.want {
				t.Fatalf("split = %+v, want %+v", got, c.want)
			}
			if model != c.wantMod {
				t.Fatalf("model = %q, want %q", model, c.wantMod)
			}
		})
	}
}

const USAGE_TESTDATA = "../../testdata/internal/usage"
