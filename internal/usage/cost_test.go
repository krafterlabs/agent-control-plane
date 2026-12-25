package usage

import (
	"math"
	"testing"

	"acp/internal/types"
)

func TestCostTable(t *testing.T) {
	price := types.UsagePrice{Input: 3, Output: 15, CacheWrite: 3.75, CacheRead: 0.3}
	cases := []struct {
		name string
		in   types.UsageSplit
		want float64
	}{
		{"zero", types.UsageSplit{}, 0},
		{"input only", types.UsageSplit{Input: 1_000_000}, 3},
		{"output only", types.UsageSplit{Output: 2_000_000}, 30},
		{"all four", types.UsageSplit{Input: 1_000_000, Output: 1_000_000, CacheWrite: 1_000_000, CacheRead: 1_000_000}, 22.05},
		{"small", types.UsageSplit{Input: 2, CacheWrite: 29620, CacheRead: 16737, Output: 121}, 0.00000 + (2*3+121*15+29620*3.75+16737*0.3)/1e6},
	}
	for _, c := range cases {
		if got := Cost(c.in, price); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestPricedOnlyWhenEveryUsedKindHasAPrice(t *testing.T) {
	if _, ok := Priced(types.UsageSplit{Input: 5}, types.UsagePrice{}); ok {
		t.Error("an all-zero price must not count as priced")
	}
	if _, ok := Priced(types.UsageSplit{Input: 5}, types.UsagePrice{Input: 3}); !ok {
		t.Error("input price covers input-only usage")
	}
	if _, ok := Priced(types.UsageSplit{Input: 5, CacheRead: 9}, types.UsagePrice{Input: 3}); ok {
		t.Error("cache reads used but unpriced must not be priced")
	}
}

func TestTicketCostPricesEveryModelOrNone(t *testing.T) {
	models := map[string]types.UsageSplit{"a": {Input: 1_000_000}, "b": {Output: 1_000_000}}
	table := map[string]types.UsagePrice{"a": {Input: 2}, "b": {Output: 3}}
	got := TicketCost(models, table)
	if got.Source != "transcript" || got.Cost == nil || *got.Cost != 5 || got.Tokens == nil || got.Tokens.Input != 1_000_000 || got.Tokens.Output != 1_000_000 {
		t.Fatalf("%+v", got)
	}
	delete(table, "b")
	if got := TicketCost(models, table); got.Cost != nil || got.Tokens == nil {
		t.Fatalf("a partly priced ticket claimed a cost: %+v", got)
	}
	if got := TicketCost(nil, table); got.Source != "unknown" || got.Tokens != nil || got.Cost != nil {
		t.Fatalf("%+v", got)
	}
}
