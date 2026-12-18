package cli

import (
	"sort"
	"strconv"
	"time"

	"acp/internal/config"
	"acp/internal/constants"
	"acp/internal/task"
)

func quotaEvents(tickets []watchQuotaTicket, readings map[string]int, profiles map[string]config.Profile, flagged map[string]bool, now time.Time) (events []watchEvent, next map[string]bool) {
	next = map[string]bool{}
	for _, tk := range tickets {
		st := task.State(tk.State)
		if st.Terminal() || !watchQuotaLive(st) {
			continue
		}
		prof, ok := profiles[tk.Profile]
		if !ok || prof.WeeklyCeilingPct == 0 {
			continue
		}
		reading, known := readings[tk.Provider]
		if !known {
			next[tk.ID] = false
			continue
		}
		if prof.AtWeeklyCeiling(reading) {
			next[tk.ID] = true
			if !flagged[tk.ID] {
				detail := constants.QUOTA_POOL_SEVEN_DAY + " " + strconv.Itoa(reading) + "% >= weekly ceiling " + strconv.Itoa(prof.WeeklyCeilingPct) + "% (profile " + tk.Profile + ")"
				events = append(events, watchEvent{Time: now, Ticket: tk.ID, Name: tk.Name, Kind: constants.WATCH_KIND_QUOTA, To: detail})
			}
			continue
		}
		next[tk.ID] = false
	}
	sort.Slice(events, func(i, j int) bool {
		if events[i].Name != events[j].Name {
			return events[i].Name < events[j].Name
		}
		return events[i].Ticket < events[j].Ticket
	})
	return events, next
}

func watchQuotaLive(st task.State) bool {
	switch st {
	case task.Running, task.Reserved, task.Reported, task.Blocked, task.Uncertain:
		return true
	}
	return false
}
