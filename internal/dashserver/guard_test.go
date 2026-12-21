package dashserver

import (
	"testing"

	"acp/internal/constants"
)

func TestAllowedMethodHostOrigin(t *testing.T) {
	wantHost := "127.0.0.1:6900"
	get, post := constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_METHOD_POST

	cases := []struct {
		name   string
		method string
		host   string
		origin string
		site   string
		ok     bool
		reason string
	}{
		{"correct loopback", get, "127.0.0.1:6900", "http://127.0.0.1:6900", "", true, ""},
		{"correct localhost", post, "localhost:6900", "http://localhost:6900", "", true, ""},
		{"get without origin", get, "127.0.0.1:6900", "", "", true, ""},
		{"post without origin", post, "127.0.0.1:6900", "", "", false, constants.DASHBOARD_GUARD_REASON_ORIGIN},
		{"evil host", get, "evil.example", "", "", false, constants.DASHBOARD_GUARD_REASON_HOST},
		{"evil host and matching origin", post, "evil.example:6900", "http://evil.example:6900", "", false, constants.DASHBOARD_GUARD_REASON_HOST},
		{"host without port", get, "127.0.0.1", "", "", false, constants.DASHBOARD_GUARD_REASON_HOST},
		{"wrong port", get, "127.0.0.1:1", "", "", false, constants.DASHBOARD_GUARD_REASON_HOST},
		{"evil origin", get, "127.0.0.1:6900", "http://evil.example", "", false, constants.DASHBOARD_GUARD_REASON_ORIGIN},
		{"null origin", get, "127.0.0.1:6900", "null", "", false, constants.DASHBOARD_GUARD_REASON_ORIGIN},
		{"wrong origin port", post, "127.0.0.1:6900", "http://127.0.0.1:1", "", false, constants.DASHBOARD_GUARD_REASON_ORIGIN},
		{"cross-site get", get, "127.0.0.1:6900", "", "cross-site", false, constants.DASHBOARD_GUARD_REASON_ORIGIN},
		{"same-site get", get, "127.0.0.1:6900", "", "same-site", false, constants.DASHBOARD_GUARD_REASON_ORIGIN},
		{"same-origin get", get, "127.0.0.1:6900", "", "same-origin", true, ""},
		{"typed address", get, "127.0.0.1:6900", "", "none", true, ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ok, reason := Allowed(c.method, c.host, c.origin, c.site, wantHost)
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
