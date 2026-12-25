package config

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"acp/configs"
	"acp/internal/constants"
	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

func (p Provider) AtStopCeiling(used int) bool {
	return p.StopCeilingPct > 0 && used >= p.StopCeilingPct
}

func (p Provider) AtCeiling(used int) bool { return p.QuotaCeilingPct > 0 && used >= p.QuotaCeilingPct }

func (p Profile) AtWeeklyCeiling(used int) bool {
	return p.WeeklyCeilingPct > 0 && used >= p.WeeklyCeilingPct
}

func (p Provider) IsEnabled() bool { return p.Enabled == nil || *p.Enabled }

func Defaults() (*Ruleset, error) {
	return Parse(nil)
}

func Parse(data []byte) (*Ruleset, error) {
	v := viper.NewWithOptions(viper.KeyDelimiter("::"))
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader(expandRouteLists(configs.DefaultYAML))); err != nil {
		return nil, fmt.Errorf("embedded defaults: %w", err)
	}
	if err := rejectMixedCaseKeys(data); err != nil {
		return nil, fmt.Errorf("ruleset: %w", err)
	}
	if err := v.MergeConfig(bytes.NewReader(expandRouteLists(data))); err != nil {
		return nil, fmt.Errorf("ruleset: %w", err)
	}
	r := &Ruleset{}
	if err := v.UnmarshalExact(r, strict); err != nil {
		return nil, fmt.Errorf("ruleset: %w", err)
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return r, nil
}

func Load(path string) (*Ruleset, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Defaults()
	}
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

func (r *Ruleset) Validate() error {
	var errs []error
	add := func(f string, a ...any) { errs = append(errs, fmt.Errorf(f, a...)) }
	if r.Version != 1 {
		add("unsupported version %d", r.Version)
	}
	if r.RetentionDays < 0 {
		add("retention_days must be zero (keep forever) or positive")
	}
	if !slices.Contains(constants.KEEP_AWAKE_MODES, r.KeepAwake) {
		add("keep_awake %q must be one of %s", r.KeepAwake, strings.Join(constants.KEEP_AWAKE_MODES, ", "))
	}
	if !slices.Contains(constants.DEFAULT_ROLES, r.DefaultRole) {
		add("default_role %q must be one of %s", r.DefaultRole, strings.Join(constants.DEFAULT_ROLES, ", "))
	}
	if r.Dashboard.Port < 1 || r.Dashboard.Port > 65535 {
		add("dashboard.port %d outside 1..65535", r.Dashboard.Port)
	}
	if t := r.Dashboard.Theme; t != "" && !slices.Contains(constants.DASHBOARD_THEMES, t) {
		add("dashboard.theme %q must be one of %s", t, strings.Join(constants.DASHBOARD_THEMES, ", "))
	}
	if d := r.Dashboard.Density; d != "" && !slices.Contains(constants.DASHBOARD_DENSITIES, d) {
		add("dashboard.density %q must be one of %s", d, strings.Join(constants.DASHBOARD_DENSITIES, ", "))
	}
	max := 0
	for k, v := range r.Scoring.Dimensions {
		if v <= 0 {
			add("scoring.dimensions.%s must be positive", k)
		}
		max += v
	}
	prev := -1
	for _, b := range bandOrder {
		rg, ok := r.Scoring.Bands[b]
		if !ok {
			add("scoring.bands.%s missing", b)
			continue
		}
		if rg[0] > rg[1] || rg[0] != prev+1 {
			add("scoring.bands.%s %v is not contiguous after %d", b, rg, prev)
		}
		prev = rg[1]
	}
	for b := range r.Scoring.Bands {
		if !slices.Contains(bandOrder, b) {
			add("scoring.bands.%s unknown band", b)
		}
	}
	if prev != max && max > 0 {
		add("scoring.bands end at %d but dimensions sum to %d", prev, max)
	}
	if r.Scoring.ComplexAtImpact < 0 || r.Scoring.ComplexAtImpact > r.Scoring.Dimensions["impact"] {
		add("scoring.complex_at_impact %d outside impact range", r.Scoring.ComplexAtImpact)
	}
	for _, n := range slices.Sorted(maps.Keys(r.Usage.Providers)) {
		if r.Usage.Providers[n].WindowTokens < 0 {
			add("usage.providers.%s.window_tokens must be non-negative", n)
		}
	}
	for _, n := range slices.Sorted(maps.Keys(r.Pricing)) {
		if n == "" {
			add("pricing key must not be empty")
			continue
		}
		pr := r.Pricing[n]
		if pr.Input < 0 {
			add("pricing.%s.input must not be negative", n)
		}
		if pr.Output < 0 {
			add("pricing.%s.output must not be negative", n)
		}
		if pr.CacheWrite < 0 {
			add("pricing.%s.cache_write must not be negative", n)
		}
		if pr.CacheRead < 0 {
			add("pricing.%s.cache_read must not be negative", n)
		}
	}
	for _, n := range slices.Sorted(maps.Keys(r.Providers)) {
		p := r.Providers[n]
		if !slices.Contains(constants.PROVIDER_ADAPTERS, p.Adapter) {
			add("providers.%s.adapter %q must be one of %s", n, p.Adapter, strings.Join(constants.PROVIDER_ADAPTERS, ", "))
		}
		if p.IsEnabled() && p.MaxSessions <= 0 {
			add("providers.%s.max_sessions must be positive when enabled", n)
		}
		if p.Adapter == "generic" && len(p.Command) == 0 {
			add("providers.%s: generic adapter requires command", n)
		}
		if p.QuotaSource != "" && p.QuotaSource != constants.QUOTA_ADAPTER_GROK {
			add("providers.%s.quota_source %q must be empty or %q", n, p.QuotaSource, constants.QUOTA_ADAPTER_GROK)
		}
		if p.StopCeilingPct < 0 || p.StopCeilingPct > 100 {
			add("providers.%s.stop_ceiling_pct %d outside 0..100", n, p.StopCeilingPct)
		}
		if p.QuotaCeilingPct < 0 || p.QuotaCeilingPct > 100 {
			add("providers.%s.quota_ceiling_pct %d outside 0..100", n, p.QuotaCeilingPct)
		}
	}
	for _, n := range slices.Sorted(maps.Keys(r.Profiles)) {
		p := r.Profiles[n]
		prov, ok := r.Providers[p.Provider]
		if !ok {
			add("profiles.%s references unknown provider %q (config keys are lowercase)", n, p.Provider)
		}
		if p.Model != "" && p.ModelRef != "" || p.Model == "" && p.ModelRef == "" && prov.Adapter != "codex" {
			add("profiles.%s needs exactly one of model or model_ref (an override merges into the default profile of that name: clear the other with \"\")", n)
		}
		if !accesses[p.Access] {
			add("profiles.%s.access %q must be read_only or scoped_write", n, p.Access)
		}
		if p.MaxMinutes < 0 {
			add("profiles.%s.max_minutes %d must not be negative", n, p.MaxMinutes)
		}
		if p.WeeklyCeilingPct < 0 || p.WeeklyCeilingPct > 100 {
			add("profiles.%s.weekly_ceiling_pct %d outside 0..100", n, p.WeeklyCeilingPct)
		}
		if p.Effort != "" && ok {
			if !efforts[prov.Adapter][p.Effort] {
				add("profiles.%s.effort %q unsupported by adapter %q", n, p.Effort, prov.Adapter)
			}
		}
	}
	for _, role := range slices.Sorted(maps.Keys(r.Routes)) {
		for band, list := range r.Routes[role] {
			if !slices.Contains(bandOrder, band) {
				add("routes.%s.%s unknown band", role, band)
			}
			if len(list) == 0 {
				add("routes.%s.%s has no candidates", role, band)
			}
			for _, p := range list {
				if _, ok := r.Profiles[p]; !ok {
					add("routes.%s.%s references unknown profile %q", role, band, p)
				}
			}
		}
	}
	return errors.Join(errs...)
}

func (r *Ruleset) Generation() string {
	b, _ := json.Marshal(r)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:12]
}

var bandOrder = []string{"small", "normal", "complex"}

var efforts = map[string]map[string]bool{
	"claude": {"low": true, "medium": true, "high": true},
	"codex":  {"low": true, "medium": true, "high": true},
}

var accesses = map[string]bool{"read_only": true, "scoped_write": true}

func strict(c *mapstructure.DecoderConfig) {
	c.WeaklyTypedInput = false
	c.DecodeHook = nil
}

func rejectMixedCaseKeys(data []byte) error {
	var root any
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil
	}
	return checkKeys(root, "")
}

func checkKeys(n any, path string) error {
	m, ok := n.(map[string]any)
	if !ok {
		return nil
	}
	for _, k := range slices.Sorted(maps.Keys(m)) {
		if k != strings.ToLower(k) {
			return fmt.Errorf("key %q at %q must be lowercase (config keys are case-insensitive)", k, strings.TrimPrefix(path, "."))
		}
		if err := checkKeys(m[k], path+"."+k); err != nil {
			return err
		}
	}
	return nil
}
