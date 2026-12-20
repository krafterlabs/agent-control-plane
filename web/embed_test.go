package web

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

const WEB_TESTDATA = "../testdata/web"

const DIST_SIZE_LIMIT_RAW = 1_500_000

func requireBuiltDist(t *testing.T) {
	t.Helper()
	if _, err := fs.Stat(DistFS, "dist/index.html"); err == nil {
		return
	}
	if os.Getenv("CI") != "" {
		t.Fatal("web/dist is not built: run make web before the tests")
	}
	t.Skip("web/dist is not built: run make web")
}

func TestIndexFallsBackWhenTheConsoleIsNotBuilt(t *testing.T) {
	got := string(indexFrom(fstest.MapFS{}))
	if !strings.Contains(got, "make web") || !strings.HasPrefix(strings.ToLower(got), "<!doctype html>") {
		t.Fatalf("fallback page %q", got)
	}
	built := fstest.MapFS{"dist/index.html": {Data: []byte("<!doctype html><p>built")}}
	if string(indexFrom(built)) != "<!doctype html><p>built" {
		t.Fatal("a built index must be served as is")
	}
}

func TestIndexDoctype(t *testing.T) {
	requireBuiltDist(t)
	b := Index()
	if len(b) == 0 {
		t.Fatal("empty index")
	}
	lower := strings.ToLower(string(b))
	if !strings.HasPrefix(lower, "<!doctype html>") {
		t.Fatalf("bad prefix %q", b[:min(60, len(b))])
	}
}

func TestIndexNoExternalURLs(t *testing.T) {
	requireBuiltDist(t)
	s := string(Index())
	lower := strings.ToLower(s)
	for i := 0; i < len(lower)-7; i++ {
		if lower[i:i+7] == "http://" || (i+8 <= len(lower) && lower[i:i+8] == "https://") {
			snip := s[max(0, i-20):min(len(s), i+80)]
			if !strings.Contains(snip, "www.w3.org") {
				t.Fatalf("external URL at %d: %q", i, snip)
			}
		}
	}
}

func TestIndexNoInlineScriptsWithoutSrc(t *testing.T) {
	requireBuiltDist(t)
	s := string(Index())
	re := regexp.MustCompile(`(?is)<script(\s[^>]*)?>`)
	matches := re.FindAllStringSubmatch(s, -1)
	for _, m := range matches {
		tag := m[0]
		lower := strings.ToLower(tag)
		if strings.Contains(lower, `type="module"`) && strings.Contains(lower, `src=`) {
			continue
		}
		if strings.Contains(lower, "src=") {
			continue
		}
		t.Fatalf("inline script without src: %q", tag)
	}
}

func TestDistRawSizeUnderLimit(t *testing.T) {
	requireBuiltDist(t)
	var total int64
	err := filepath.Walk("dist", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		total += info.Size()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if total > DIST_SIZE_LIMIT_RAW {
		t.Fatalf("dist raw size %d over %d", total, DIST_SIZE_LIMIT_RAW)
	}
}

func TestAssetsOpensReferencedFiles(t *testing.T) {
	requireBuiltDist(t)
	root := Assets()
	html := string(Index())
	refRe := regexp.MustCompile(`(?:src|href)=["']([^"']+)["']`)
	seen := map[string]bool{}
	for _, m := range refRe.FindAllStringSubmatch(html, -1) {
		ref := m[1]
		if strings.HasPrefix(ref, "data:") || strings.HasPrefix(ref, "#") {
			continue
		}
		path := strings.TrimPrefix(ref, "/")
		if seen[path] {
			continue
		}
		seen[path] = true
		f, err := root.Open(path)
		if err != nil {
			t.Fatalf("open %q: %v", path, err)
		}
		_ = f.Close()
	}
	_ = fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		return err
	})
}

func TestStateFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(WEB_TESTDATA, "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Tickets []struct {
			State string `json:"state"`
		} `json:"tickets"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	states := map[string]bool{}
	for _, tk := range doc.Tickets {
		states[tk.State] = true
	}
	if len(states) < 4 {
		t.Fatalf("need 4 states got %v", states)
	}
}

func TestEmbedTestUsesTestdataConstant(t *testing.T) {
	src, err := os.ReadFile("embed_test.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), `const WEB_TESTDATA = "../testdata/web"`) {
		t.Fatal("missing WEB_TESTDATA constant")
	}
	if strings.Contains(string(src), `"../testdata/web"`) && !strings.Contains(string(src), "WEB_TESTDATA") {
		t.Fatal("fixture path must use WEB_TESTDATA")
	}
}
