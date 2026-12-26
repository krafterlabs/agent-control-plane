package dashserver

import (
	"compress/gzip"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"acp/internal/constants"
)

func dashWriteAssets(w http.ResponseWriter, r *http.Request, assets fs.FS, wantHost string) {
	if r.Method != constants.DASHBOARD_METHOD_GET && r.Method != constants.DASHBOARD_METHOD_HEAD {
		dashMethodNotAllowed(w, constants.DASHBOARD_METHOD_GET+", "+constants.DASHBOARD_METHOD_HEAD)
		return
	}
	if ok, _ := hostAllowed(r.Host, wantHost); !ok {
		http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
		return
	}
	filePath, ok := dashAssetFilePath(r.URL.Path)
	if !ok || assets == nil {
		http.NotFound(w, r)
		return
	}
	info, err := fs.Stat(assets, filePath)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(assets, filePath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", dashAssetContentType(filePath))
	w.Header().Set("Cache-Control", constants.DASHBOARD_CACHE_CONTROL_IMMUTABLE)
	w.Header().Set(constants.DASHBOARD_HEADER_X_CONTENT_TYPE_OPTIONS, constants.DASHBOARD_VALUE_NOSNIFF)
	w.Header().Set("Vary", "Accept-Encoding")
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.WriteHeader(http.StatusOK)
		if r.Method == constants.DASHBOARD_METHOD_GET {
			_, _ = w.Write(data)
		}
		return
	}
	w.Header().Set("Content-Encoding", "gzip")
	w.WriteHeader(http.StatusOK)
	if r.Method == constants.DASHBOARD_METHOD_GET {
		zw := gzip.NewWriter(w)
		_, _ = zw.Write(data)
		_ = zw.Close()
	}
}

func dashAssetFilePath(urlPath string) (string, bool) {
	if !strings.HasPrefix(urlPath, constants.DASHBOARD_ROUTE_ASSETS_PREFIX) {
		return "", false
	}
	if strings.Contains(urlPath, "..") {
		return "", false
	}
	rel := strings.TrimPrefix(urlPath, "/")
	if rel == "" {
		return "", false
	}
	if path.Clean("/" + rel)[1:] != rel {
		return "", false
	}
	return rel, true
}

func dashAssetContentType(name string) string {
	ext := strings.ToLower(path.Ext(name))
	switch ext {
	case ".js":
		return constants.DASHBOARD_CONTENT_TYPE_JS
	case ".css":
		return constants.DASHBOARD_CONTENT_TYPE_CSS
	case ".woff2":
		return constants.DASHBOARD_CONTENT_TYPE_WOFF2
	case ".svg":
		return constants.DASHBOARD_CONTENT_TYPE_SVG
	default:
		if ct := mime.TypeByExtension(ext); ct != "" {
			return ct
		}
		return "application/octet-stream"
	}
}
