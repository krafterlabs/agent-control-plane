package dashserver

import (
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"acp/internal/constants"
	"acp/internal/types"
)

type fakeRun struct {
	lastArgs []string
	stdout   []byte
	stderr   string
	code     int
	err      error
}

func (f *fakeRun) Run(ctx context.Context, args ...string) ([]byte, string, int, error) {
	f.lastArgs = append([]string(nil), args...)
	if f.err != nil {
		return nil, "", 0, f.err
	}
	return f.stdout, f.stderr, f.code, nil
}

func (f *fakeRun) Stream(ctx context.Context, args ...string) (io.ReadCloser, error) {
	return nil, io.EOF
}

func testCfg() types.DashConfig {
	return types.DashConfig{Port: 6900, Token: "tok"}
}

func wantHostPort() string {
	return constants.DASHBOARD_WANT_HOST_PREFIX + ":6900"
}

func testAssetsFS() fs.FS {
	return fstest.MapFS{
		"assets/x.js": &fstest.MapFile{Data: []byte("js-body")},
	}
}

func TestHandlerIndex(t *testing.T) {
	page := []byte("<html>dash</html>")
	h := Handler(testCfg(), &fakeRun{}, page, nil)
	req := httptest.NewRequest(constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_INDEX, nil)
	req.Host = wantHostPort()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.EqualFold(rec.Header().Get("Content-Type"), constants.DASHBOARD_CONTENT_TYPE_HTML) {
		t.Fatalf("index status/ctype: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec.Body.String() != string(page) {
		t.Fatalf("body %q", rec.Body.Bytes())
	}
	for k, want := range map[string]string{
		"Cache-Control": constants.DASHBOARD_CACHE_CONTROL_NO_STORE,
		constants.DASHBOARD_HEADER_X_CONTENT_TYPE_OPTIONS:  constants.DASHBOARD_VALUE_NOSNIFF,
		constants.DASHBOARD_HEADER_REFERRER_POLICY:         constants.DASHBOARD_VALUE_REFERRER_NONE,
		constants.DASHBOARD_HEADER_X_FRAME_OPTIONS:         constants.DASHBOARD_VALUE_FRAME_DENY,
		constants.DASHBOARD_HEADER_CONTENT_SECURITY_POLICY: constants.DASHBOARD_VALUE_CSP,
	} {
		if got := rec.Header().Get(k); got != want {
			t.Fatalf("header %s = %q want %q", k, got, want)
		}
	}
}

func TestHandlerWantHostUsesThePort(t *testing.T) {
	cfg := types.DashConfig{Port: 6900, Token: "tok"}
	h := Handler(cfg, &fakeRun{}, []byte("x"), nil)
	req := httptest.NewRequest(constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_INDEX, nil)
	req.Host = wantHostPort()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d with loopback host", rec.Code)
	}
	req2 := httptest.NewRequest(constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_INDEX, nil)
	req2.Host = "0.0.0.0:6900"
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusForbidden {
		t.Fatalf("bind address must not widen host allowlist, status %d", rec2.Code)
	}
}

func TestHandlerIndexBadHost403(t *testing.T) {
	h := Handler(testCfg(), &fakeRun{}, []byte("x"), nil)
	req := httptest.NewRequest(constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_INDEX, nil)
	req.Host = "evil.example"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestHandlerAPIStateGraph(t *testing.T) {
	body := []byte(`{"schema":1}`)
	run := &fakeRun{stdout: body}
	h := Handler(testCfg(), run, nil, nil)

	for _, route := range []struct {
		path string
		want []string
	}{
		{constants.DASHBOARD_ROUTE_API_STATE, []string{constants.DASHBOARD_CMD_STATE, constants.DASHBOARD_FLAG_JSON}},
		{constants.DASHBOARD_ROUTE_API_GRAPH, []string{constants.DASHBOARD_CMD_GRAPH, constants.DASHBOARD_FLAG_JSON}},
	} {
		t.Run(route.path, func(t *testing.T) {
			run.lastArgs = nil
			req := httptest.NewRequest(constants.DASHBOARD_METHOD_GET, route.path, nil)
			req.Host = wantHostPort()
			req.Header.Set(constants.DASHBOARD_HEADER_X_ACP_TOKEN, "tok")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || rec.Body.Bytes() == nil || !bytesEqual(rec.Body.Bytes(), body) {
				t.Fatalf("status/body %d %q", rec.Code, rec.Body.Bytes())
			}
			if got := strings.Join(run.lastArgs, " "); got != strings.Join(route.want, " ") {
				t.Fatalf("argv %v want %v", run.lastArgs, route.want)
			}
			if rec.Header().Get("Content-Type") != constants.DASHBOARD_CONTENT_TYPE_JSON {
				t.Fatalf("ctype %q", rec.Header().Get("Content-Type"))
			}
		})
	}
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestHandlerAPIFail502(t *testing.T) {
	run := &fakeRun{stderr: "boom\nmore", code: 2}
	h := Handler(testCfg(), run, nil, nil)
	req := httptest.NewRequest(constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_STATE, nil)
	req.Host = wantHostPort()
	req.Header.Set(constants.DASHBOARD_HEADER_X_ACP_TOKEN, "tok")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status %d", rec.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["error"] != "boom" || int(payload["exit_code"].(float64)) != 2 {
		t.Fatalf("payload %v", payload)
	}
}

func TestHandlerAPI403Token(t *testing.T) {
	h := Handler(testCfg(), &fakeRun{}, nil, nil)
	req := httptest.NewRequest(constants.DASHBOARD_METHOD_GET, constants.DASHBOARD_ROUTE_API_STATE, nil)
	req.Host = wantHostPort()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestHandlerAPI405(t *testing.T) {
	h := Handler(testCfg(), &fakeRun{}, nil, nil)
	req := httptest.NewRequest(http.MethodPost, constants.DASHBOARD_ROUTE_API_STATE, nil)
	req.Host = wantHostPort()
	req.Header.Set(constants.DASHBOARD_HEADER_X_ACP_TOKEN, "tok")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != constants.DASHBOARD_METHOD_GET {
		t.Fatalf("post %d Allow=%q", rec.Code, rec.Header().Get("Allow"))
	}
}

func TestHandlerQuotaRefreshIsAGuardedPost(t *testing.T) {
	run := &fakeRun{stdout: []byte(`[]`)}
	h := Handler(testCfg(), run, nil, nil)
	send := func(method, token, origin string) *httptest.ResponseRecorder {
		run.lastArgs = nil
		req := httptest.NewRequest(method, constants.DASHBOARD_ROUTE_API_QUOTA, nil)
		req.Host = wantHostPort()
		if token != "" {
			req.Header.Set(constants.DASHBOARD_HEADER_X_ACP_TOKEN, token)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	rec := send(http.MethodPost, "tok", "http://"+wantHostPort())
	if rec.Code != http.StatusOK || strings.Join(run.lastArgs, " ") != constants.DASHBOARD_CMD_QUOTA+" "+constants.DASHBOARD_FLAG_JSON {
		t.Fatalf("post: %d argv %v", rec.Code, run.lastArgs)
	}
	for name, tc := range map[string]struct {
		method, token, origin string
		code                  int
	}{
		"get":          {http.MethodGet, "tok", "", http.StatusMethodNotAllowed},
		"no token":     {http.MethodPost, "", "", http.StatusForbidden},
		"bad token":    {http.MethodPost, "nope", "", http.StatusForbidden},
		"other origin": {http.MethodPost, "tok", "http://evil.example", http.StatusForbidden},
	} {
		if rec := send(tc.method, tc.token, tc.origin); rec.Code != tc.code || run.lastArgs != nil {
			t.Errorf("%s: status %d argv %v, want %d and nothing run", name, rec.Code, run.lastArgs, tc.code)
		}
	}
}

func TestHandlerNotFound(t *testing.T) {
	h := Handler(testCfg(), &fakeRun{}, nil, nil)
	req := httptest.NewRequest(constants.DASHBOARD_METHOD_GET, "/nope", nil)
	req.Host = wantHostPort()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestHandlerAssets(t *testing.T) {
	assets := testAssetsFS()
	h := Handler(testCfg(), &fakeRun{}, nil, assets)
	for _, tc := range []struct {
		name   string
		method string
		path   string
		host   string
		want   int
		ctype  string
		cache  string
		body   string
		allow  string
	}{
		{
			name:  "ok_js",
			path:  "/assets/x.js",
			host:  wantHostPort(),
			want:  http.StatusOK,
			ctype: constants.DASHBOARD_CONTENT_TYPE_JS,
			cache: constants.DASHBOARD_CACHE_CONTROL_IMMUTABLE,
			body:  "js-body",
		},
		{
			name: "bad_host",
			path: "/assets/x.js",
			host: "evil.example",
			want: http.StatusForbidden,
		},
		{
			name: "missing",
			path: "/assets/nope.js",
			host: wantHostPort(),
			want: http.StatusNotFound,
		},
		{
			name: "dotdot",
			path: "/assets/../index.html",
			host: wantHostPort(),
			want: http.StatusNotFound,
		},
		{
			name: "dotdot_encoded",
			path: "/assets/%2e%2e/x",
			host: wantHostPort(),
			want: http.StatusNotFound,
		},
		{
			name:   "post",
			method: http.MethodPost,
			path:   "/assets/x.js",
			host:   wantHostPort(),
			want:   http.StatusMethodNotAllowed,
			allow:  constants.DASHBOARD_METHOD_GET + ", " + constants.DASHBOARD_METHOD_HEAD,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			method := constants.DASHBOARD_METHOD_GET
			if tc.method != "" {
				method = tc.method
			}
			req := httptest.NewRequest(method, tc.path, nil)
			req.Host = tc.host
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status %d want %d", rec.Code, tc.want)
			}
			if tc.ctype != "" && rec.Header().Get("Content-Type") != tc.ctype {
				t.Fatalf("ctype %q", rec.Header().Get("Content-Type"))
			}
			if tc.cache != "" && rec.Header().Get("Cache-Control") != tc.cache {
				t.Fatalf("cache %q", rec.Header().Get("Cache-Control"))
			}
			if tc.body != "" && rec.Body.String() != tc.body {
				t.Fatalf("body %q", rec.Body.String())
			}
			if tc.allow != "" && rec.Header().Get("Allow") != tc.allow {
				t.Fatalf("Allow %q", rec.Header().Get("Allow"))
			}
			if tc.want == http.StatusOK && rec.Header().Get(constants.DASHBOARD_HEADER_X_CONTENT_TYPE_OPTIONS) != constants.DASHBOARD_VALUE_NOSNIFF {
				t.Fatalf("nosniff missing")
			}
		})
	}
}
