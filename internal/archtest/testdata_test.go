package archtest

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTestDataLivesInTheRootFolder(t *testing.T) {
	root := repoRoot(t)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		switch {
		case rel == ".git" || rel == "bin" || rel == "dist" || rel == TESTDATA_ROOT:
			return filepath.SkipDir
		case d.Name() == TESTDATA_ROOT:
			t.Errorf("%s: test data belongs under %s/%s", rel, TESTDATA_ROOT, filepath.Dir(rel))
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTestDataFoldersMirrorAPackage(t *testing.T) {
	root := repoRoot(t)
	base := filepath.Join(root, TESTDATA_ROOT)
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	for _, top := range entries {
		if !top.IsDir() {
			t.Errorf("%s/%s: put files in the folder of the package that uses them", TESTDATA_ROOT, top.Name())
		}
	}
	filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(base, path)
		parts := strings.Split(filepath.ToSlash(rel), "/")
		for i := len(parts) - 1; i > 0; i-- {
			if fi, err := os.Stat(filepath.Join(root, filepath.Join(parts[:i]...))); err == nil && fi.IsDir() {
				return nil
			}
		}
		t.Errorf("%s/%s does not sit under the path of an existing package", TESTDATA_ROOT, rel)
		return nil
	})
}

const TESTDATA_ROOT = "testdata"
