package session

import (
	"acp/internal/constants"
	"errors"
	"strconv"
	"strings"

	"acp/internal/store"
	"acp/internal/terminal"
)

func Liveness(p Proc, obs []terminal.Observation, obsErr error, s store.Session) string {
	if rest, external := strings.CutPrefix(s.Locator, PID_LOCATOR_PREFIX); external {
		pid, err := strconv.Atoi(rest)
		if err != nil {
			return "ended"
		}
		b, err := p.Birth(pid)
		switch {
		case err == nil && b == s.Birth:
			return "live"
		case err == nil || errors.Is(err, constants.ERR_PROC_GONE):
			return "ended"
		}
		return "unknown"
	}
	if obsErr != nil {
		return "unknown"
	}
	for _, o := range obs {
		if o.Alive && o.Birth == s.Birth && o.AttemptID == s.Attempt {
			return "live"
		}
	}
	return "ended"
}
