package utils

import (
	"testing"
)

func TestSafeStripsControlAndFlattensWhitespace(t *testing.T) {
	if got := Safe("a\x1b[31mb\nc\td\x07"); got != "a[31mb c d" {
		t.Fatalf("Safe = %q", got)
	}
}
