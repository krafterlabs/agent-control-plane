package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestPricingParse(t *testing.T) {
	r, err := Parse([]byte(`pricing:
  alpha: {input: 1.5, output: 2, cache_write: 0.5, cache_read: 0.1}
  beta: {input: 3}
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Pricing) != 2 {
		t.Fatalf("models: %d", len(r.Pricing))
	}
	if r.Pricing["alpha"].Input != 1.5 || r.Pricing["alpha"].Output != 2 {
		t.Errorf("alpha: %+v", r.Pricing["alpha"])
	}
	if r.Pricing["beta"].Input != 3 {
		t.Errorf("beta: %+v", r.Pricing["beta"])
	}
	_, err = Parse([]byte(`pricing:
  m: {input: 1, extra_field: 2}
`))
	if err == nil || !strings.Contains(err.Error(), "invalid keys") {
		t.Fatalf("unknown price field: %v", err)
	}
}

func TestPricingValidation(t *testing.T) {
	cases := []struct {
		name, yaml string
		want       []string
	}{
		{
			"negative input",
			`pricing:
  m: {input: -1}
`,
			[]string{"pricing.m.input must not be negative"},
		},
		{
			"empty key",
			`pricing:
  "": {input: 1}
`,
			[]string{"pricing key must not be empty"},
		},
		{
			"two problems",
			`pricing:
  a: {input: -1, output: -2}
`,
			[]string{
				"pricing.a.input must not be negative",
				"pricing.a.output must not be negative",
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse([]byte(c.yaml))
			if err == nil {
				t.Fatal("expected error")
			}
			msg := err.Error()
			for _, w := range c.want {
				if !strings.Contains(msg, w) {
					t.Errorf("missing %q in %q", w, msg)
				}
			}
		})
	}
}

func TestPricingDottedKey(t *testing.T) {
	r, err := Parse([]byte(`pricing:
  gpt-5.1: {input: 2.5, output: 10}
`))
	if err != nil {
		t.Fatal(err)
	}
	p, ok := r.Pricing["gpt-5.1"]
	if !ok || p.Input != 2.5 || p.Output != 10 {
		t.Fatalf("round-trip: ok=%v %+v", ok, p)
	}
}

func TestPricingEffectiveYAMLRoundTrips(t *testing.T) {
	r, err := Parse([]byte(`pricing:
  gpt-5.1: {input: 2.5, output: 10}
  claude-sonnet: {input: 3, output: 15, cache_write: 3.75, cache_read: 0.3}
`))
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.EffectiveYAML()
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(b)
	if err != nil {
		t.Fatalf("parse effective: %v\n%s", err, b)
	}
	if !reflect.DeepEqual(r.Pricing, back.Pricing) {
		t.Fatalf("pricing map:\n%#v\n%#v", r.Pricing, back.Pricing)
	}
}

func TestDefaultsHaveNoPricing(t *testing.T) {
	r, err := Defaults()
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Pricing) != 0 {
		t.Errorf("default pricing: %v", r.Pricing)
	}
}
