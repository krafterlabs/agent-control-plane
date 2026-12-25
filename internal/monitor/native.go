package monitor

import (
	"acp/internal/types"
	"sort"
	"time"

	"acp/internal/constants"
	"acp/internal/store"
)

func Summarize(events []store.NativeEvent, now time.Time, staleAfter time.Duration) []types.NativeParent {
	type key struct{ prov, parent string }
	type subKey struct {
		k   key
		sub string
	}
	subs := map[subKey]*types.NativeSub{}
	acp := map[key]string{}
	var order []subKey
	for _, e := range events {
		if e.Kind != "start" && e.Kind != "stop" {
			continue
		}
		k := key{e.Provider, e.Parent}
		if e.ACPSession != "" {
			acp[k] = e.ACPSession
		}
		sk := subKey{k, e.Subagent}
		s, ok := subs[sk]
		if !ok {
			s = &types.NativeSub{ID: e.Subagent, State: constants.NATIVE_SUB_STATE_RUNNING, Since: e.TS}
			subs[sk] = s
			order = append(order, sk)
		}
		switch e.Kind {
		case "stop":
			s.State = constants.NATIVE_SUB_STATE_DONE
		case "start":
			if s.State != constants.NATIVE_SUB_STATE_DONE {
				s.Since = e.TS
			}
		}
	}
	byParent := map[key]*types.NativeParent{}
	var keys []key
	for _, sk := range order {
		s := subs[sk]
		if s.State == constants.NATIVE_SUB_STATE_RUNNING && now.Sub(s.Since) > staleAfter {
			s.State = constants.NATIVE_SUB_STATE_STALE
		}
		p, ok := byParent[sk.k]
		if !ok {
			p = &types.NativeParent{Provider: sk.k.prov, Parent: sk.k.parent, ACPSession: acp[sk.k], Source: "provider hook events"}
			byParent[sk.k] = p
			keys = append(keys, sk.k)
		}
		p.Subs = append(p.Subs, *s)
		switch s.State {
		case constants.NATIVE_SUB_STATE_RUNNING:
			p.Running++
		case constants.NATIVE_SUB_STATE_DONE:
			p.Done++
		case constants.NATIVE_SUB_STATE_STALE:
			p.Stale++
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].prov != keys[j].prov {
			return keys[i].prov < keys[j].prov
		}
		return keys[i].parent < keys[j].parent
	})
	out := make([]types.NativeParent, 0, len(keys))
	for _, k := range keys {
		out = append(out, *byParent[k])
	}
	return out
}

func Advisor(enabled bool, budget int, events []store.NativeEvent) types.NativeAdvisor {
	n := 0
	for _, e := range events {
		if e.Kind == constants.NATIVE_KIND_ADVISOR {
			n++
		}
	}
	st := types.NativeAdvisor{Observed: n, Budget: budget, Source: "provider hook events"}
	switch {
	case !enabled:
		st.State = "off"
	case n == 0:
		st.State = "configured-unobserved"
	default:
		st.State = "observed"
	}
	return st
}
