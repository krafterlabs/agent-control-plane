package dashserver

import (
	"strings"

	"acp/internal/constants"
)

func Allowed(method, host, origin, site, wantHost string) (ok bool, reason string) {
	ok, reason = hostAllowed(host, wantHost)
	if !ok {
		return false, reason
	}
	if site != "" && site != constants.DASHBOARD_SITE_SAME && site != constants.DASHBOARD_SITE_NONE {
		return false, constants.DASHBOARD_GUARD_REASON_ORIGIN
	}
	if origin == "" && method != constants.DASHBOARD_METHOD_POST {
		return true, ""
	}
	if origin != "http://"+host {
		return false, constants.DASHBOARD_GUARD_REASON_ORIGIN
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
