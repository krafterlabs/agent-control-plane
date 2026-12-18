package dashserver

import (
	"crypto/subtle"
	"strings"

	"acp/internal/constants"
)

func Allowed(host, origin, token, wantHost, wantToken string) (ok bool, reason string) {
	ok, reason = hostAllowed(host, wantHost)
	if !ok {
		return false, reason
	}
	if origin != "" {
		wantOrigin := "http://" + host
		if origin != wantOrigin {
			return false, constants.DASHBOARD_GUARD_REASON_ORIGIN
		}
	}
	if token == "" {
		return false, constants.DASHBOARD_GUARD_REASON_TOKEN_MISSING
	}
	if subtle.ConstantTimeCompare([]byte(token), []byte(wantToken)) != 1 {
		return false, constants.DASHBOARD_GUARD_REASON_TOKEN_INVALID
	}
	return true, ""
}

func hostAllowed(host, wantHost string) (ok bool, reason string) {
	port := strings.TrimPrefix(wantHost, constants.DASHBOARD_WANT_HOST_PREFIX+":")
	if port == wantHost {
		return false, constants.DASHBOARD_GUARD_REASON_HOST
	}
	if host == wantHost {
		return true, ""
	}
	if host == constants.DASHBOARD_LOCALHOST+":"+port {
		return true, ""
	}
	return false, constants.DASHBOARD_GUARD_REASON_HOST
}
