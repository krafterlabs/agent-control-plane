package utils

import "testing"

func TestWarnAtIsSevenTenthsOfTheCeiling(t *testing.T) {
	if got := WarnAt(90); got != 63 {
		t.Errorf("got %d", got)
	}
}
