package config

import (
	"fmt"
	"strings"

	"acp/internal/constants"
	"acp/internal/utils"
)

func (r *Ruleset) Route(in RouteInput) (Explanation, error) {
	if err := r.Removed(in.Role); err != nil {
		return Explanation{}, err
	}
	total := in.Scores.Total()
	band := ""
	for _, b := range bandOrder {
		rg := r.Scoring.Bands[b]
		if total >= rg[0] && total <= rg[1] {
			band = b
		}
	}
	if band == "" {
		return Explanation{}, fmt.Errorf("score %d falls in no band", total)
	}
	if c := r.Scoring.ComplexAtImpact; c > 0 && in.Scores.Impact >= c && band != "complex" {
		band = "complex"
	}
	if in.Band != "" {
		band = in.Band
	}
	bands, ok := r.RouteFor(in.Role)
	if !ok {
		return Explanation{}, fmt.Errorf("no route configured for role %q", in.Role)
	}
	list, ok := bands[band]
	if !ok {
		return Explanation{}, fmt.Errorf("no route for role %q band %q", in.Role, band)
	}
	if in.Provider != "" {
		var err error
		if list, err = r.ofProvider(in.Role, in.Provider, list); err != nil {
			return Explanation{}, err
		}
	}
	ex := Explanation{Role: in.Role, Inputs: in.Scores, Total: total, Band: band,
		Matched: fmt.Sprintf("routes.%s.%s", in.Role, band), Generation: r.Generation()}
	for _, name := range list {
		c := Candidate{Profile: name}
		prof := r.Profiles[name]
		prov := r.Providers[prof.Provider]
		unlaunchable := ""
		if in.Launchable != nil {
			unlaunchable = in.Launchable(name)
		}
		switch {
		case !prov.IsEnabled():
			c.Skip = "provider " + prof.Provider + " disabled"
		case prov.OptIn && !in.OptedIn[prof.Provider] && in.Provider != prof.Provider:
			c.Skip = "provider " + prof.Provider + " requires explicit opt-in"
		case unlaunchable != "":
			c.Skip = "cannot launch: " + unlaunchable
		case in.Live[prof.Provider] >= prov.MaxSessions:
			c.Skip = fmt.Sprintf("waiting for a free slot (%d/%d %s workers running)", in.Live[prof.Provider], prov.MaxSessions, prof.Provider)
		default:
			week, weekKnown := in.Weekly[prof.Provider]
			used, known := in.Quota[prof.Provider]
			weekName, usedName := "weekly quota", "quota"
			if sonnet, ok := in.Sonnet[prof.Provider]; ok && r.RunsSonnet(prof) {
				if !weekKnown || sonnet > week {
					week, weekName = sonnet, "Sonnet week"
				}
				if !known || sonnet > used {
					used, usedName = sonnet, "Sonnet week"
				}
				weekKnown, known = true, true
			}
			if weekKnown && prof.AtWeeklyCeiling(week) {
				c.Skip = fmt.Sprintf("%s %d%% at or above ceiling %d%%", weekName, week, prof.WeeklyCeilingPct)
			} else if !known {
				c.Note = "quota Unknown"
			} else if prov.AtStopCeiling(used) {
				c.Skip = fmt.Sprintf("%s %d%% at or above stop ceiling %d%%", usedName, used, prov.StopCeilingPct)
			} else if prov.AtCeiling(used) {
				c.Skip = fmt.Sprintf("%s %d%% at or above ceiling %d%%", usedName, used, prov.QuotaCeilingPct)
			}
		}
		if in.Provider != "" {
			c.Warning = nearLimit(prof, prov, in)
		}
		if c.Skip == "" && ex.Chosen == "" {
			ex.Chosen = name
		}
		ex.Candidates = append(ex.Candidates, c)
	}
	return ex, nil
}

func (e Explanation) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "role %s\n", e.Role)
	fmt.Fprintf(&b, "scores scope=%d uncertainty=%d impact=%d coordination=%d total=%d\n",
		e.Inputs.Scope, e.Inputs.Uncertainty, e.Inputs.Impact, e.Inputs.Coordination, e.Total)
	fmt.Fprintf(&b, "band %s\nrule %s\ngeneration %s\n", e.Band, e.Matched, e.Generation)
	for i, c := range e.Candidates {
		switch {
		case c.Skip != "":
			fmt.Fprintf(&b, "%d. %s skip: %s\n", i+1, c.Profile, c.Skip)
		case c.Warning != "":
			fmt.Fprintf(&b, "%d. %s eligible (%s)\n", i+1, c.Profile, c.Warning)
		case c.Note != "":
			fmt.Fprintf(&b, "%d. %s eligible (%s)\n", i+1, c.Profile, c.Note)
		default:
			fmt.Fprintf(&b, "%d. %s eligible\n", i+1, c.Profile)
		}
	}
	if e.Chosen == "" {
		b.WriteString("result queued: no eligible candidate\n")
	} else {
		fmt.Fprintf(&b, "result %s\n", e.Chosen)
	}
	return b.String()
}

func (r *Ruleset) RunsSonnet(p Profile) bool {
	model := p.Model
	if p.ModelRef != "" {
		model = r.Models[p.ModelRef]
	}
	return strings.Contains(strings.ToLower(model), constants.QUOTA_MODEL_SONNET)
}

func (r *Ruleset) ofProvider(role, provider string, list []string) ([]string, error) {
	prov, ok := r.Providers[provider]
	if !ok {
		return nil, fmt.Errorf("unknown provider %q", provider)
	}
	if !prov.IsEnabled() {
		return nil, fmt.Errorf("provider %q is disabled", provider)
	}
	var out []string
	for _, name := range list {
		if r.Profiles[name].Provider == provider {
			out = append(out, name)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("role %q has no %s profile for this work; add one with acp config set routes.%s '[PROFILE, ...]'", role, provider, role)
	}
	return out, nil
}

func nearLimit(prof Profile, prov Provider, in RouteInput) string {
	if week, ok := in.Weekly[prof.Provider]; ok && prof.WeeklyCeilingPct > 0 && week >= utils.WarnAt(prof.WeeklyCeilingPct) {
		return fmt.Sprintf("%s weekly quota %d%%, ceiling %d%%", prof.Provider, week, prof.WeeklyCeilingPct)
	}
	if used, ok := in.Quota[prof.Provider]; ok && prov.QuotaCeilingPct > 0 && used >= utils.WarnAt(prov.QuotaCeilingPct) {
		return fmt.Sprintf("%s quota %d%%, ceiling %d%%", prof.Provider, used, prov.QuotaCeilingPct)
	}
	return ""
}
