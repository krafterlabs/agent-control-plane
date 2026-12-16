package monitor

import (
	"sort"
	"time"

	"acp/internal/constants"
	"acp/internal/store"
)

func Summarize(events []store.NativeEvent, now time.Time, staleAfter time.Duration) []Parent {
	type key struct{ prov, parent string }
	type subKey struct {
		k   key
		sub string
	}
	subs := map[subKey]*Sub{}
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
			s = &Sub{ID: e.Subagent, State: SubRunning, Since: e.TS}
			subs[sk] = s
			order = append(order, sk)
		}
		switch e.Kind {
		case "stop":
			s.State = SubDone
		case "start":
			if s.State != SubDone {
				s.Since = e.TS
			}
		}
	}
	byParent := map[key]*Parent{}
	var keys []key
	for _, sk := range order {
		s := subs[sk]
		if s.State == SubRunning && now.Sub(s.Since) > staleAfter {
			s.State = SubStale
		}
		p, ok := byParent[sk.k]
		if !ok {
			p = &Parent{Provider: sk.k.prov, Parent: sk.k.parent, ACPSession: acp[sk.k], Source: "provider hook events"}
			byParent[sk.k] = p
			keys = append(keys, sk.k)
		}
		p.Subs = append(p.Subs, *s)
		switch s.State {
		case SubRunning:
			p.Running++
		case SubDone:
			p.Done++
		case SubStale:
			p.Stale++
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].prov != keys[j].prov {
			return keys[i].prov < keys[j].prov
		}
		return keys[i].parent < keys[j].parent
	})
	out := make([]Parent, 0, len(keys))
	for _, k := range keys {
		out = append(out, *byParent[k])
	}
	return out
}

func Advisor(enabled bool, budget int, events []store.NativeEvent) AdvisorStatus {
	n := 0
	for _, e := range events {
		if e.Kind == constants.NATIVE_KIND_ADVISOR {
			n++
		}
	}
	st := AdvisorStatus{Observed: n, Budget: budget, Source: "provider hook events"}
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
