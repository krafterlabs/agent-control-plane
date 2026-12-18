package dashserver

import (
	"testing"

	"acp/internal/constants"
)

func TestAllowedHostOriginToken(t *testing.T) {
	wantHost := "127.0.0.1:6900"
	token := "secret"

	cases := []struct {
		name     string
		host     string
		origin   string
		hdrToken string
		ok       bool
		reason   string
	}{
		{"correct loopback", "127.0.0.1:6900", "http://127.0.0.1:6900", token, true, ""},
		{"correct localhost", "localhost:6900", "http://localhost:6900", token, true, ""},
		{"empty origin ok", "127.0.0.1:6900", "", token, true, ""},
		{"evil host", "evil.example", "", token, false, constants.DASHBOARD_GUARD_REASON_HOST},
		{"host without port", "127.0.0.1", "", token, false, constants.DASHBOARD_GUARD_REASON_HOST},
		{"wrong port", "127.0.0.1:1", "", token, false, constants.DASHBOARD_GUARD_REASON_HOST},
		{"evil origin", "127.0.0.1:6900", "http://evil.example", token, false, constants.DASHBOARD_GUARD_REASON_ORIGIN},
		{"null origin", "127.0.0.1:6900", "null", token, false, constants.DASHBOARD_GUARD_REASON_ORIGIN},
		{"missing token", "127.0.0.1:6900", "", "", false, constants.DASHBOARD_GUARD_REASON_TOKEN_MISSING},
		{"wrong token", "127.0.0.1:6900", "", "nope", false, constants.DASHBOARD_GUARD_REASON_TOKEN_INVALID},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ok, reason := Allowed(c.host, c.origin, c.hdrToken, wantHost, token)
			if ok != c.ok || reason != c.reason {
				t.Fatalf("Allowed() = (%v, %q), want (%v, %q)", ok, reason, c.ok, c.reason)
			}
		})
	}
}

func TestHostAllowedIndex(t *testing.T) {
	wantHost := "127.0.0.1:6900"
	ok, reason := hostAllowed("127.0.0.1:6900", wantHost)
	if !ok || reason != "" {
		t.Fatalf("hostAllowed loopback = (%v, %q)", ok, reason)
	}
	ok, reason = hostAllowed("localhost:6900", wantHost)
	if !ok || reason != "" {
		t.Fatalf("hostAllowed localhost = (%v, %q)", ok, reason)
	}
	ok, reason = hostAllowed("evil.example", wantHost)
	if ok || reason != constants.DASHBOARD_GUARD_REASON_HOST {
		t.Fatalf("hostAllowed evil = (%v, %q)", ok, reason)
	}
}
