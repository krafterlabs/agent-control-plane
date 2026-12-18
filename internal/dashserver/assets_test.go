package dashserver

import (
	"testing"

	"acp/internal/constants"
)

func TestDashAssetContentType(t *testing.T) {
	for _, tc := range []struct {
		name string
		want string
	}{
		{"assets/x.js", constants.DASHBOARD_CONTENT_TYPE_JS},
		{"assets/x.css", constants.DASHBOARD_CONTENT_TYPE_CSS},
		{"fonts/a.woff2", constants.DASHBOARD_CONTENT_TYPE_WOFF2},
		{"icons/a.svg", constants.DASHBOARD_CONTENT_TYPE_SVG},
		{"assets/x.png", "image/png"},
	} {
		if got := dashAssetContentType(tc.name); got != tc.want {
			t.Fatalf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}

func TestDashAssetFilePath(t *testing.T) {
	for _, tc := range []struct {
		path string
		ok   bool
		want string
	}{
		{"/assets/x.js", true, "assets/x.js"},
		{"/assets/../index.html", false, ""},
		{"/assets/foo/../x", false, ""},
		{"/nope", false, ""},
	} {
		got, ok := dashAssetFilePath(tc.path)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("%q: got %q %v want %q %v", tc.path, got, ok, tc.want, tc.ok)
		}
	}
}
