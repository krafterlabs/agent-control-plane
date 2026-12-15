package proc

import (
	"bytes"
	"encoding/binary"
)

func parseProcArgs(b []byte) ([]string, error) {
	if len(b) < 4 {
		return nil, errMalformed
	}
	argc := int(binary.NativeEndian.Uint32(b[:4]))
	rest := b[4:]
	end := bytes.IndexByte(rest, 0)
	if end < 0 {
		return nil, errMalformed
	}
	rest = bytes.TrimLeft(rest[end:], "\x00")
	out := make([]string, 0, argc)
	for len(out) < argc {
		i := bytes.IndexByte(rest, 0)
		if i < 0 {
			if len(rest) == 0 {
				break
			}
			i = len(rest)
		}
		out = append(out, string(rest[:i]))
		if i == len(rest) {
			break
		}
		rest = rest[i+1:]
	}
	if len(out) != argc {
		return nil, errMalformed
	}
	return out, nil
}
