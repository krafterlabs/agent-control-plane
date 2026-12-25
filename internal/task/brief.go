package task

import (
	"errors"
	"fmt"
	"strings"
)

func ParsePriority(s string) (Priority, error) {
	switch strings.ToLower(s) {
	case "low":
		return PriorityLow, nil
	case "", "normal":
		return PriorityNormal, nil
	case "high":
		return PriorityHigh, nil
	}
	return 0, fmt.Errorf("task: unknown priority %q", s)
}

func (p Priority) String() string {
	switch p {
	case PriorityLow:
		return "low"
	case PriorityHigh:
		return "high"
	}
	return "normal"
}

func (b Brief) Validate() error {
	var errs []error
	if strings.TrimSpace(b.Role) == "" {
		errs = append(errs, errors.New("role is required"))
	}
	if strings.TrimSpace(b.Text) == "" {
		errs = append(errs, errors.New("brief text is required"))
	}
	if len(b.Text) > MaxBriefBytes {
		errs = append(errs, fmt.Errorf("brief text is %d bytes; the limit is %d. Put long material in a file and reference its path", len(b.Text), MaxBriefBytes))
	}
	if len(b.Name) > MaxNameBytes {
		errs = append(errs, fmt.Errorf("name is %d bytes; the limit is %d", len(b.Name), MaxNameBytes))
	}
	vals := map[string]int{"scope": b.Scores.Scope, "uncertainty": b.Scores.Uncertainty, "impact": b.Scores.Impact, "coordination": b.Scores.Coordination}
	for k, v := range vals {
		if v < 0 || v > scoreMax[k] {
			errs = append(errs, fmt.Errorf("score %s=%d outside 0..%d", k, v, scoreMax[k]))
		} else if v > 0 && strings.TrimSpace(b.Scores.Reasons[k]) == "" {
			errs = append(errs, fmt.Errorf("score %s requires a reason", k))
		}
	}
	for _, p := range b.Scope.Paths {
		if _, err := normalizePattern(p); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s Scores) Total() int { return s.Scope + s.Uncertainty + s.Impact + s.Coordination }

var scoreMax = map[string]int{"scope": 3, "uncertainty": 3, "impact": 3, "coordination": 2}
