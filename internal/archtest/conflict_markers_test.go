package archtest

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const CONFLICT_MARKER_WIDTH = 7

func TestNoMergeConflictMarkersAreCommitted(t *testing.T) {
	root := repoRoot(t)
	open := strings.Repeat("<", CONFLICT_MARKER_WIDTH) + " "
	closing := strings.Repeat(">", CONFLICT_MARKER_WIDTH) + " "
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			switch rel {
			case ".git", "bin", "dist", TESTDATA_ROOT, "web/node_modules", "web/dist":
				return filepath.SkipDir
			}
			return nil
		}
		switch filepath.Ext(path) {
		case ".md", ".mdc", ".yml", ".yaml", ".go", ".sh", ".json":
		default:
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, open) || strings.HasPrefix(line, closing) {
				t.Errorf("%s:%d: merge conflict marker", rel, i+1)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
