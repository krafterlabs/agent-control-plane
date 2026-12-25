package proc

import (
	"encoding/binary"
	"slices"
	"testing"
)

func procArgs(argc int, path string, padding int, args ...string) []byte {
	b := binary.NativeEndian.AppendUint32(nil, uint32(argc))
	b = append(b, path...)
	b = append(b, make([]byte, 1+padding)...)
	for _, a := range args {
		b = append(append(b, a...), 0)
	}
	return append(b, "ENV=1\x00"...)
}

func TestParseProcArgs(t *testing.T) {
	got, err := parseProcArgs(procArgs(3, "/bin/sh", 3, "sh", "-c", "sleep 5"))
	if err != nil || !slices.Equal(got, []string{"sh", "-c", "sleep 5"}) {
		t.Fatalf("%q %v", got, err)
	}
	if got, err := parseProcArgs(procArgs(2, "/bin/x", 0, "x", "")); err != nil || !slices.Equal(got, []string{"x", ""}) {
		t.Fatalf("empty trailing argument: %q %v", got, err)
	}
	for name, b := range map[string][]byte{"short": {1}, "no path end": append(binary.NativeEndian.AppendUint32(nil, 1), "/bin/sh"...), "too few args": procArgs(5, "/bin/sh", 1, "sh")} {
		if _, err := parseProcArgs(b); err == nil {
			t.Errorf("%s: accepted a malformed record", name)
		}
	}
}
