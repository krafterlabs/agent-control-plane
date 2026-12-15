package utils

import (
	"reflect"
	"testing"
)

func TestSortedKeysAndContains(t *testing.T) {
	got := SortedKeys(map[string]int{"b": 2, "a": 1, "c": 3})
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SortedKeys = %v, want %v", got, want)
	}
	if !Contains(want, "b") || Contains(want, "z") {
		t.Fatal("Contains mismatch")
	}
}

func TestSafeStripsControlAndFlattensWhitespace(t *testing.T) {
	if got := Safe("a\x1b[31mb\nc\td\x07"); got != "a[31mb c d" {
		t.Fatalf("Safe = %q", got)
	}
}
