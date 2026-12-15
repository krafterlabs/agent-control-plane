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

func TestPublicDeclarationsComeFirst(t *testing.T) {
	root := repoRoot(t)
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == ".git" || n == "testdata" || n == "bin" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || generated(path) {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			return err
		}
		var firstPrivate string
		for _, decl := range f.Decls {
			name, public, ok := classify(decl)
			if !ok {
				continue
			}
			switch {
			case !public && firstPrivate == "":
				firstPrivate = name
			case public && firstPrivate != "":
				rel, _ := filepath.Rel(root, path)
				t.Errorf("%s:%d: exported %s is declared after unexported %s", rel, fset.Position(decl.Pos()).Line, name, firstPrivate)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func classify(decl ast.Decl) (name string, public, ok bool) {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Recv != nil && len(d.Recv.List) > 0 {
			return recvName(d.Recv.List[0].Type) + "." + d.Name.Name, ast.IsExported(d.Name.Name) && ast.IsExported(recvName(d.Recv.List[0].Type)), true
		}
		return d.Name.Name, ast.IsExported(d.Name.Name), true
	case *ast.GenDecl:
		for _, s := range d.Specs {
			switch s := s.(type) {
			case *ast.TypeSpec:
				return s.Name.Name, s.Name.IsExported(), true
			case *ast.ValueSpec:
				return s.Names[0].Name, s.Names[0].IsExported(), true
			}
		}
	}
	return "", false, false
}

func recvName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.StarExpr:
		return recvName(e.X)
	case *ast.IndexExpr:
		return recvName(e.X)
	case *ast.Ident:
		return e.Name
	}
	return ""
}

func generated(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	head := string(b)
	if len(head) > 400 {
		head = head[:400]
	}
	return strings.Contains(head, "Code generated") || strings.Contains(head, "DO NOT EDIT")
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		if parent := filepath.Dir(dir); parent != dir {
			dir = parent
			continue
		}
		t.Fatal("go.mod not found")
	}
}
