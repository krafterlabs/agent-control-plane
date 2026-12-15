package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var FOUNDATION_DIRS = []string{"internal/constants", "internal/types", "internal/utils"}

const MIGRATED_MARKER = ".migrated"

type goFile struct {
	rel  string
	dir  string
	test bool
	fset *token.FileSet
	ast  *ast.File
	size int
}

func goFiles(t *testing.T) []goFile {
	t.Helper()
	root := repoRoot(t)
	fset := token.NewFileSet()
	var out []goFile
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == ".git" || n == "testdata" || n == "bin" || n == "dist" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || generated(path) {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		out = append(out, goFile{rel: rel, dir: filepath.ToSlash(filepath.Dir(rel)), test: strings.HasSuffix(path, "_test.go"), fset: fset, ast: f, size: strings.Count(string(src), "\n")})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func foundation(dir string) bool {
	for _, d := range FOUNDATION_DIRS {
		if dir == d {
			return true
		}
	}
	return false
}

func migratedDir(t *testing.T, dir string) bool {
	_, err := os.Stat(filepath.Join(repoRoot(t), dir, MIGRATED_MARKER))
	return err == nil
}

func checkedDir(t *testing.T, dir string) bool {
	return foundation(dir) || migratedDir(t, dir)
}

func migratedExemptions(t *testing.T, dir string) map[string]bool {
	out := map[string]bool{}
	b, err := os.ReadFile(filepath.Join(repoRoot(t), dir, MIGRATED_MARKER))
	if err != nil {
		return out
	}
	for _, line := range strings.Split(string(b), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out[line] = true
		}
	}
	return out
}

func (g goFile) line(p token.Pos) int { return g.fset.Position(p).Line }

func constSpecs(f *ast.File) []*ast.ValueSpec {
	var out []*ast.ValueSpec
	ast.Inspect(f, func(n ast.Node) bool {
		if g, ok := n.(*ast.GenDecl); ok && g.Tok == token.CONST {
			for _, s := range g.Specs {
				out = append(out, s.(*ast.ValueSpec))
			}
		}
		return true
	})
	return out
}
