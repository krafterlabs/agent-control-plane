package cli

import (
	"strconv"
	"testing"
	"time"

	"acp/internal/config"
	"acp/internal/constants"
	"acp/internal/task"
)

func TestQuotaEvents(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	running := string(task.Running)
	closed := string(task.Closed)
	profiles := map[string]config.Profile{
		"deep": {Provider: "claude", WeeklyCeilingPct: 70},
		"fast": {Provider: "claude", WeeklyCeilingPct: 80},
	}
	read76 := map[string]int{"claude": 76}
	read69 := map[string]int{"claude": 69}
	read75 := map[string]int{"claude": 75}
	tk := func(id, name, state, profile string) watchQuotaTicket {
		return watchQuotaTicket{ID: id, Name: name, State: state, Profile: profile, Provider: "claude"}
	}
	wantMsg := func(reading, ceiling int, profile string) string {
		return constants.QUOTA_POOL_SEVEN_DAY + " " + strconv.Itoa(reading) + "% >= weekly ceiling " + strconv.Itoa(ceiling) + "% (profile " + profile + ")"
	}
	ev := func(id, name, to string) watchEvent {
		return watchEvent{Time: now, Ticket: id, Name: name, Kind: constants.WATCH_KIND_QUOTA, To: to}
	}
	type step struct {
		tickets  []watchQuotaTicket
		readings map[string]int
		flagged  map[string]bool
		want     []watchEvent
		wantFlag map[string]bool
	}
	tests := []struct {
		name  string
		steps []step
	}{
		{
			name: "below ceiling",
			steps: []step{{
				tickets:  []watchQuotaTicket{tk("1", "a", running, "deep")},
				readings: read69,
				wantFlag: map[string]bool{"1": false},
			}},
		},
		{
			name: "at ceiling",
			steps: []step{{
				tickets:  []watchQuotaTicket{tk("1", "a", running, "deep")},
				readings: map[string]int{"claude": 70},
				want:     []watchEvent{ev("1", "a", wantMsg(70, 70, "deep"))},
				wantFlag: map[string]bool{"1": true},
			}},
		},
		{
			name: "above ceiling",
			steps: []step{{
				tickets:  []watchQuotaTicket{tk("1", "a", running, "deep")},
				readings: read76,
				want:     []watchEvent{ev("1", "a", wantMsg(76, 70, "deep"))},
				wantFlag: map[string]bool{"1": true},
			}},
		},
		{
			name: "ceiling zero",
			steps: []step{{
				tickets:  []watchQuotaTicket{tk("1", "a", running, "deep")},
				readings: read76,
				flagged:  nil,
				wantFlag: map[string]bool{},
			}},
		},
		{
			name: "unknown reading",
			steps: []step{{
				tickets:  []watchQuotaTicket{tk("1", "a", running, "deep")},
				readings: map[string]int{},
				wantFlag: map[string]bool{"1": false},
			}},
		},
		{
			name: "fired once then silent",
			steps: []step{
				{
					tickets:  []watchQuotaTicket{tk("1", "a", running, "deep")},
					readings: read76,
					want:     []watchEvent{ev("1", "a", wantMsg(76, 70, "deep"))},
					wantFlag: map[string]bool{"1": true},
				},
				{
					tickets:  []watchQuotaTicket{tk("1", "a", running, "deep")},
					readings: read76,
					flagged:  map[string]bool{"1": true},
					wantFlag: map[string]bool{"1": true},
				},
			},
		},
		{
			name: "fires again after dropping below",
			steps: []step{
				{
					tickets:  []watchQuotaTicket{tk("1", "a", running, "deep")},
					readings: read76,
					want:     []watchEvent{ev("1", "a", wantMsg(76, 70, "deep"))},
					wantFlag: map[string]bool{"1": true},
				},
				{
					tickets:  []watchQuotaTicket{tk("1", "a", running, "deep")},
					readings: read69,
					flagged:  map[string]bool{"1": true},
					wantFlag: map[string]bool{"1": false},
				},
				{
					tickets:  []watchQuotaTicket{tk("1", "a", running, "deep")},
					readings: read76,
					flagged:  map[string]bool{"1": false},
					want:     []watchEvent{ev("1", "a", wantMsg(76, 70, "deep"))},
					wantFlag: map[string]bool{"1": true},
				},
			},
		},
		{
			name: "final state ignored",
			steps: []step{{
				tickets:  []watchQuotaTicket{tk("1", "a", closed, "deep")},
				readings: read76,
				wantFlag: map[string]bool{},
			}},
		},
		{
			name: "two profiles one provider",
			steps: []step{{
				tickets: []watchQuotaTicket{
					tk("1", "big", running, "deep"),
					tk("2", "lite", running, "fast"),
				},
				readings: read75,
				want: []watchEvent{
					ev("1", "big", wantMsg(75, 70, "deep")),
				},
				wantFlag: map[string]bool{"1": true, "2": false},
			}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			prof := profiles
			if tc.name == "ceiling zero" {
				prof = map[string]config.Profile{"none": {Provider: "claude", WeeklyCeilingPct: 0}}
			}
			flagged := map[string]bool{}
			for i, st := range tc.steps {
				tickets := st.tickets
				if tc.name == "ceiling zero" {
					tickets = []watchQuotaTicket{{ID: "1", Name: "a", State: running, Profile: "none", Provider: "claude"}}
				}
				inFlag := flagged
				if st.flagged != nil {
					inFlag = st.flagged
				}
				got, next := quotaEvents(tickets, st.readings, prof, inFlag, now)
				if !watchEventsEqual(got, st.want) {
					t.Fatalf("step %d events got %+v want %+v", i, got, st.want)
				}
				if !boolMapEqual(next, st.wantFlag) {
					t.Fatalf("step %d flagged got %+v want %+v", i, next, st.wantFlag)
				}
				flagged = next
			}
		})
	}
}

func watchEventsEqual(a, b []watchEvent) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func boolMapEqual(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
