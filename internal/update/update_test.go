package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"acp/internal/constants"
	"acp/internal/types"
)

func makeArchive(t *testing.T, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	hdr := &tar.Header{Name: "acp", Mode: 0o755, Size: int64(len(content))}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatal(err)
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func TestCheckAndApply(t *testing.T) {
	newBin := []byte("#!/bin/sh\necho acp v0.4.0\n")
	tgz := makeArchive(t, newBin)
	sum := sha256.Sum256(tgz)
	sumLine := fmt.Sprintf("%s  acp_0.4.0_linux_amd64.tar.gz\n", hex.EncodeToString(sum[:]))
	badSum := false
	var ua string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua = r.Header.Get("User-Agent")
		switch r.URL.Path {
		case "/releases/latest":
			http.Redirect(w, r, srv.URL+"/releases/tag/v0.4.0", http.StatusFound)
		case "/releases/tag/v0.4.0":
			w.WriteHeader(http.StatusOK)
		case "/dl/v0.4.0/checksums.txt":
			if badSum {
				w.Write([]byte("0000  acp_0.4.0_linux_amd64.tar.gz\n"))
				return
			}
			w.Write([]byte(sumLine))
		case "/dl/v0.4.0/acp_0.4.0_linux_amd64.tar.gz":
			w.Write(tgz)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	opt := types.UpdateOptions{Client: srv.Client(), LatestURL: srv.URL + "/releases/latest", BaseURL: srv.URL + "/dl/v0.4.0", OS: "linux", Arch: "amd64"}
	if dev, err := Check(context.Background(), "dev", opt); err != nil || dev.Skipped == "" {
		t.Fatalf("dev check: %+v %v", dev, err)
	}
	chk, err := Check(context.Background(), "v0.3.0", opt)
	if err != nil || !chk.Newer || chk.Latest != "v0.4.0" || ua != constants.UPDATE_USER_AGENT {
		t.Fatalf("check: %+v err=%v ua=%q", chk, err, ua)
	}

	dir := t.TempDir()
	exe := filepath.Join(dir, "acp")
	os.WriteFile(exe, []byte("old-binary"), 0o755)
	badSum = true
	if _, err := Apply(context.Background(), "v0.3.0", exe, opt); !errors.Is(err, constants.ERR_UPDATE_CHECKSUM_MISMATCH) {
		t.Fatalf("expected checksum mismatch, got %v", err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "old-binary" {
		t.Fatalf("binary modified on bad checksum: %q", b)
	}
	badSum = false
	res, err := Apply(context.Background(), "v0.3.0", exe, opt)
	if err != nil || res.To != "v0.4.0" {
		t.Fatalf("apply: %+v err=%v", res, err)
	}
	if b, _ := os.ReadFile(exe); string(b) != string(newBin) {
		t.Fatalf("updated binary mismatch: %q", b)
	}
	if bak, _ := os.ReadFile(res.Backup); string(bak) != "old-binary" {
		t.Fatalf("backup mismatch: %q", bak)
	}
	st := t.TempDir()
	if err := WriteCache(st, types.UpdateCache{CheckedAt: time.Now(), Latest: "v0.4.0"}); err != nil {
		t.Fatal(err)
	}
	if c, ok, err := ReadCache(st); err != nil || !ok || c.Latest != "v0.4.0" {
		t.Fatalf("cache: %+v ok=%v err=%v", c, ok, err)
	}
}

func TestArchiveDownloadOutlivesTheMetadataTimeout(t *testing.T) {
	tgz := makeArchive(t, []byte("new"))
	sum := sha256.Sum256(tgz)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/latest":
			http.Redirect(w, r, srv.URL+"/releases/tag/v0.4.0", http.StatusFound)
		case "/dl/checksums.txt":
			fmt.Fprintf(w, "%s  acp_0.4.0_linux_amd64.tar.gz\n", hex.EncodeToString(sum[:]))
		case "/dl/acp_0.4.0_linux_amd64.tar.gz":
			w.Write(tgz[:1])
			w.(http.Flusher).Flush()
			time.Sleep(500 * time.Millisecond)
			w.Write(tgz[1:])
		}
	}))
	defer srv.Close()
	cl := srv.Client()
	cl.Timeout = 200 * time.Millisecond
	exe := filepath.Join(t.TempDir(), "acp")
	opt := types.UpdateOptions{Client: cl, LatestURL: srv.URL + "/releases/latest", BaseURL: srv.URL + "/dl", OS: "linux", Arch: "amd64"}
	if _, err := Apply(context.Background(), "v0.3.0", exe, opt); err != nil {
		t.Fatalf("a slow download must not hit the metadata timeout: %v", err)
	}
}

func TestNewerOrdersPrereleaseBeforeRelease(t *testing.T) {
	cases := []struct {
		cur, latest string
		want        bool
	}{
		{"v0.4.0-rc1", "v0.4.0", true},
		{"v0.4.0", "v0.4.0-rc1", false},
		{"v0.4.0-rc1", "v0.4.0-rc2", true},
		{"v0.4.0", "v0.4.0", false},
		{"v0.4.0+build", "v0.4.0", false},
	}
	for _, c := range cases {
		if got := Newer(c.cur, c.latest); got != c.want {
			t.Errorf("Newer(%q,%q)=%v want %v", c.cur, c.latest, got, c.want)
		}
	}
}

func TestOverrideURLsMustBeHTTPSOrLoopback(t *testing.T) {
	ok := []string{"https://example.com/x", "http://127.0.0.1:8080/x", "http://localhost/x", "http://[::1]/x"}
	bad := []string{"http://example.com/x", "ftp://example.com/x", "file:///etc/passwd", "://x", "example.com"}
	for _, u := range ok {
		if err := checkURL(u); err != nil {
			t.Errorf("%s rejected: %v", u, err)
		}
	}
	for _, u := range bad {
		if err := checkURL(u); err == nil {
			t.Errorf("%s accepted", u)
		}
	}
	if _, err := Check(context.Background(), "v0.1.0", types.UpdateOptions{LatestURL: "http://example.com/releases/latest"}); err == nil {
		t.Fatal("Check must refuse plain http to a remote host")
	}
}

func TestRedirectsNeverDowngradeFromHTTPS(t *testing.T) {
	var plainHits int
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		plainHits++
		w.WriteHeader(http.StatusOK)
	}))
	defer plain.Close()
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL+"/releases/tag/v9.9.9", http.StatusFound)
	}))
	defer secure.Close()
	opt := types.UpdateOptions{Client: secure.Client(), LatestURL: secure.URL + "/releases/latest"}
	if _, err := Check(context.Background(), "v0.1.0", opt); err == nil {
		t.Fatal("an https request followed a redirect to plain http")
	}
	if plainHits != 0 {
		t.Fatalf("plain http target was contacted %d times", plainHits)
	}
}
