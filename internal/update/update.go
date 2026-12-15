package update

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func Check(ctx context.Context, current string, opt Options) (CheckResult, error) {
	res := CheckResult{Current: current}
	if current == "" || current == "dev" {
		res.Skipped = "dev build"
		return res, nil
	}
	latestURL := opt.LatestURL
	if latestURL == "" {
		latestURL = UPDATE_LATEST_URL
	}
	if err := checkURL(latestURL); err != nil {
		return res, err
	}
	cl := client(opt)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return res, err
	}
	req.Header.Set("User-Agent", UPDATE_USER_AGENT)
	resp, err := cl.Do(req)
	if err != nil {
		return res, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return res, fmt.Errorf("update: latest returned %s", resp.Status)
	}
	tag := tagFromURL(resp.Request.URL.Path)
	if tag == "" {
		return res, fmt.Errorf("update: could not parse release tag from %q", resp.Request.URL.Path)
	}
	res.Latest = tag
	res.Newer = Newer(current, tag)
	return res, nil
}

func Apply(ctx context.Context, current, exePath string, opt Options) (ApplyResult, error) {
	var out ApplyResult
	chk, err := Check(ctx, current, opt)
	if err != nil {
		return out, err
	}
	if chk.Skipped != "" {
		return out, fmt.Errorf("update: cannot update %s", chk.Skipped)
	}
	if !chk.Newer {
		return ApplyResult{From: current, To: chk.Latest, Path: exePath}, nil
	}
	osName, archName := opt.OS, opt.Arch
	if osName == "" {
		osName = runtime.GOOS
	}
	if archName == "" {
		archName = runtime.GOARCH
	}
	ver := strings.TrimPrefix(chk.Latest, "v")
	archive := fmt.Sprintf("acp_%s_%s_%s.tar.gz", ver, osName, archName)
	base := opt.BaseURL
	if base == "" {
		base = UPDATE_DOWNLOAD_BASE + chk.Latest
	}
	base = strings.TrimRight(base, "/")
	if err := checkURL(base); err != nil {
		return out, err
	}
	cl := client(opt)
	sumsBytes, err := fetchBytes(ctx, cl, base+"/checksums.txt")
	if err != nil {
		return out, err
	}
	wantSum := lookupSum(sumsBytes, archive)
	if wantSum == "" {
		return out, fmt.Errorf("update: %s missing from checksums.txt", archive)
	}
	tgz, err := fetchBytes(ctx, cl, base+"/"+archive)
	if err != nil {
		return out, err
	}
	sum := sha256.Sum256(tgz)
	if got := hex.EncodeToString(sum[:]); got != wantSum {
		return out, fmt.Errorf("%w: got %s want %s", ERR_CHECKSUM_MISMATCH, got, wantSum)
	}
	bin, err := extractACP(tgz)
	if err != nil {
		return out, err
	}
	dir := filepath.Dir(exePath)
	bak := filepath.Join(dir, ".acp.prev")
	if err := writeTempAndReplace(exePath, bak, bin); err != nil {
		return out, err
	}
	return ApplyResult{From: current, To: chk.Latest, Path: exePath, Backup: bak}, nil
}

func Newer(cur, latest string) bool {
	c, cpre, cok := parseSemver(cur)
	l, lpre, lok := parseSemver(latest)
	if !cok || !lok {
		return false
	}
	for i := 0; i < 3; i++ {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	switch {
	case cpre == lpre:
		return false
	case cpre == "":
		return false
	case lpre == "":
		return true
	}
	return lpre > cpre
}

func ReadCache(stateDir string) (Cache, bool, error) {
	b, err := os.ReadFile(filepath.Join(stateDir, "update-check.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return Cache{}, false, nil
	}
	if err != nil {
		return Cache{}, false, err
	}
	var c Cache
	if err := json.Unmarshal(b, &c); err != nil {
		return Cache{}, false, err
	}
	return c, true, nil
}

func WriteCache(stateDir string, c Cache) error {
	if c.CheckedAt.IsZero() {
		c.CheckedAt = time.Now()
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return err
	}
	b, _ := json.Marshal(c)
	tmp, err := os.CreateTemp(stateDir, ".acp-upd-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(stateDir, "update-check.json"))
}

func client(opt Options) *http.Client {
	if opt.Client != nil {
		return opt.Client
	}
	return &http.Client{Timeout: 15 * time.Second}
}

func tagFromURL(p string) string {
	p = strings.TrimRight(p, "/")
	i := strings.LastIndex(p, "/")
	if i < 0 {
		return ""
	}
	tag := p[i+1:]
	if !strings.HasPrefix(tag, "v") {
		return ""
	}
	return tag
}

func fetchBytes(ctx context.Context, cl *http.Client, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UPDATE_USER_AGENT)
	resp, err := cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("update: GET %s returned %s", rawURL, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 128<<20))
}

func lookupSum(sums []byte, name string) string {
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && f[1] == name {
			return f[0]
		}
	}
	return ""
}

func extractACP(tgz []byte) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(tgz))
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		clean := filepath.ToSlash(filepath.Clean(hdr.Name))
		if strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
			return nil, fmt.Errorf("update: unsafe archive path %q", hdr.Name)
		}
		if (clean == "acp" || strings.HasSuffix(clean, "/acp")) && hdr.Typeflag == tar.TypeReg {
			return io.ReadAll(io.LimitReader(tr, 128<<20))
		}
	}
	return nil, errors.New("update: archive does not contain acp")
}

func writeTempAndReplace(dest, bak string, bin []byte) error {
	dir := filepath.Dir(dest)
	if cur, err := os.ReadFile(dest); err == nil {
		bTmp, err := os.CreateTemp(dir, ".acp-bak-*")
		if err != nil {
			return err
		}
		bName := bTmp.Name()
		if _, err := bTmp.Write(cur); err != nil {
			bTmp.Close()
			os.Remove(bName)
			return err
		}
		if err := bTmp.Chmod(0o755); err != nil {
			bTmp.Close()
			os.Remove(bName)
			return err
		}
		if err := bTmp.Close(); err != nil {
			os.Remove(bName)
			return err
		}
		if err := os.Rename(bName, bak); err != nil {
			os.Remove(bName)
			return err
		}
	}
	tmp, err := os.CreateTemp(dir, ".acp-new-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(bin); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o755); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dest)
}

func parseSemver(v string) ([3]int, string, bool) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	v, _, _ = strings.Cut(v, "+")
	v, pre, _ := strings.Cut(v, "-")
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return [3]int{}, "", false
	}
	var out [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [3]int{}, "", false
		}
		out[i] = n
	}
	return out, pre, true
}

func checkURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return fmt.Errorf("update: invalid URL %q", raw)
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		switch u.Hostname() {
		case "localhost", "127.0.0.1", "::1":
			return nil
		}
	}
	return fmt.Errorf("update: %q must be https (or http to localhost)", raw)
}
