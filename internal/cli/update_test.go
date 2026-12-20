package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestUpdateCommand(t *testing.T) {
	h := newHarness(t)
	target, newBin := fakeRelease(t, h)
	refreshed := stubUpdateSetup(t)
	if code, out, errs := h.run("update", "--check"); code != ExitOK || !strings.Contains(out, "v0.4.0 available") {
		t.Fatalf("check: %d %q %q", code, out, errs)
	}
	if b, _ := os.ReadFile(target); string(b) != "old" {
		t.Fatalf("--check modified binary: %q", b)
	}
	if code, out, errs := h.run("update"); code != ExitOK || !strings.Contains(out, "v0.3.0 -> v0.4.0") {
		t.Fatalf("update: %d %q %q", code, out, errs)
	}
	if b, _ := os.ReadFile(target); string(b) != string(newBin) {
		t.Fatalf("binary not replaced: %q", b)
	}
	if code, _, _ := h.run("update", "extra"); code != ExitUsage {
		t.Fatalf("extra arg: %d", code)
	}
	if len(*refreshed) != 0 {
		t.Fatalf("update ran setup without an install made by setup -g: %v", *refreshed)
	}
}

func TestUpdateRefreshesAnInstallMadeBySetup(t *testing.T) {
	h := newHarness(t)
	h.env["ACP_INSTALL_HOME"] = t.TempDir()
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := h.run("setup", "-g", "--binary", bin); code != ExitOK {
		t.Fatalf("setup %d %q", code, errs)
	}
	target, _ := fakeRelease(t, h)
	refreshed := stubUpdateSetup(t)
	if code, out, errs := h.run("update"); code != ExitOK {
		t.Fatalf("update: %d %q %q", code, out, errs)
	}
	if len(*refreshed) != 1 || (*refreshed)[0] != target {
		t.Fatalf("setup runs %v, want one run of the new binary %s", *refreshed, target)
	}
}

func stubUpdateSetup(t *testing.T) *[]string {
	t.Helper()
	var runs []string
	old := updateRunSetup
	updateRunSetup = func(bin string, _ bool, _ IO) error {
		runs = append(runs, bin)
		return nil
	}
	t.Cleanup(func() { updateRunSetup = old })
	return &runs
}

func fakeRelease(t *testing.T, h *harness) (string, []byte) {
	t.Helper()
	prev := Version
	Version = "v0.3.0"
	t.Cleanup(func() { Version = prev })

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	newBin := []byte("new-acp-binary")
	tw.WriteHeader(&tar.Header{Name: "acp", Mode: 0o755, Size: int64(len(newBin))})
	tw.Write(newBin)
	tw.Close()
	gz.Close()
	tgz := buf.Bytes()
	sum := sha256.Sum256(tgz)
	archive := fmt.Sprintf("acp_0.4.0_%s_%s.tar.gz", runtime.GOOS, runtime.GOARCH)
	sums := fmt.Sprintf("%s  %s\n", hex.EncodeToString(sum[:]), archive)

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/latest":
			http.Redirect(w, r, srv.URL+"/releases/tag/v0.4.0", http.StatusFound)
		case "/releases/tag/v0.4.0":
			w.WriteHeader(http.StatusOK)
		case "/dl/checksums.txt":
			w.Write([]byte(sums))
		case "/dl/" + archive:
			w.Write(tgz)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	h.env["ACP_UPDATE_LATEST_URL"] = srv.URL + "/releases/latest"
	h.env["ACP_UPDATE_BASE_URL"] = srv.URL + "/dl"
	target := filepath.Join(t.TempDir(), "acp")
	os.WriteFile(target, []byte("old"), 0o755)
	h.env["ACP_UPDATE_BIN"] = target

	return target, newBin
}
