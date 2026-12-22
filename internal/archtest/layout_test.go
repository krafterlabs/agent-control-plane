package archtest

import (
	"go/ast"
	"go/token"
	"path"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const MODULE_PREFIX = "acp/"

var SCREAMING_SNAKE = regexp.MustCompile(`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)+$`)

var RESIDUAL_SERVICE_TYPES = map[string]bool{
	"internal/dashserver.execRunner": true,
	"internal/dashserver.streamProc": true,
	"internal/dashserver.watchHub":   true,
}

var SIBLING_TEST_EXEMPT = map[string]bool{"main.go": true, "wire.go": true, "wire_gen.go": true, "aliases.go": true}

var STRING_KEY_PREFIXES = []string{"ENV_", "CONFIG_KEY_", "HOOK_EVENT_"}

const (
	SIZE_FILE_LINES = 400
	SIZE_FUNC_LINES = 60
)

func TestImportDirections(t *testing.T) {
	for _, g := range goFiles(t) {
		if g.test || !strings.HasPrefix(g.dir, "internal/") && !strings.HasPrefix(g.dir, "cmd/") && g.dir != "configs" && g.dir != "web" {
			continue
		}
		for _, imp := range g.ast.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if why := importProblem(g.dir, p); why != "" {
				t.Errorf("%s:%d: imports %s: %s", g.rel, g.line(imp.Pos()), p, why)
			}
		}
	}
}

func TestConstantsLiveInConstantsPackage(t *testing.T) {
	for _, g := range goFiles(t) {
		if g.test || g.dir == "internal/constants" || !checkedDir(t, g.dir) {
			continue
		}
		for _, s := range constSpecs(g.ast) {
			t.Errorf("%s:%d: constant %s belongs in internal/constants/<domain>.go", g.rel, g.line(s.Pos()), s.Names[0].Name)
		}
		for _, d := range g.ast.Decls {
			if gd, ok := d.(*ast.GenDecl); ok && gd.Tok == token.VAR && isSentinelErrors(gd) {
				t.Errorf("%s:%d: sentinel errors belong in internal/constants/<domain>.go", g.rel, g.line(gd.Pos()))
			}
		}
	}
}

func TestTypesLiveInTypesPackage(t *testing.T) {
	for _, g := range goFiles(t) {
		if g.test || g.dir == "internal/types" || !checkedDir(t, g.dir) {
			continue
		}
		for _, d := range g.ast.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, s := range gd.Specs {
				name := s.(*ast.TypeSpec).Name.Name
				if path.Base(g.rel) == "types.go" && RESIDUAL_SERVICE_TYPES[g.dir+"."+name] {
					continue
				}
				t.Errorf("%s:%d: type %s belongs in internal/types/<domain>.go (service types: list them in the ADR 0024 residual note and RESIDUAL_SERVICE_TYPES)", g.rel, g.line(s.Pos()), name)
			}
		}
	}
}

func TestConstantsAreScreamingSnake(t *testing.T) {
	for _, g := range goFiles(t) {
		if !checkedDir(t, g.dir) {
			continue
		}
		for _, s := range constSpecs(g.ast) {
			for _, n := range s.Names {
				if n.Name != "_" && !SCREAMING_SNAKE.MatchString(n.Name) {
					t.Errorf("%s:%d: constant %s is not SCREAMING_SNAKE_CASE with a domain prefix", g.rel, g.line(n.Pos()), n.Name)
				}
			}
		}
		if g.dir != "internal/constants" || g.test {
			continue
		}
		for _, d := range g.ast.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, s := range gd.Specs {
				for _, n := range s.(*ast.ValueSpec).Names {
					if !SCREAMING_SNAKE.MatchString(n.Name) {
						t.Errorf("%s:%d: table or sentinel %s is not SCREAMING_SNAKE_CASE", g.rel, g.line(n.Pos()), n.Name)
					}
				}
			}
		}
	}
}

func TestStringKeysAreConstants(t *testing.T) {
	files := goFiles(t)
	keys := map[string]string{}
	for _, g := range files {
		if g.dir != "internal/constants" || g.test {
			continue
		}
		for _, s := range constSpecs(g.ast) {
			for i, n := range s.Names {
				if !keyName(n.Name) || i >= len(s.Values) {
					continue
				}
				if lit, ok := s.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					v, _ := strconv.Unquote(lit.Value)
					keys[v] = n.Name
				}
			}
		}
	}
	if len(keys) == 0 {
		t.Fatal("no ENV_, CONFIG_KEY_ or HOOK_EVENT_ constants found in internal/constants")
	}
	for _, g := range files {
		if g.test || g.dir == "internal/constants" {
			continue
		}
		tags := map[*ast.BasicLit]bool{}
		ast.Inspect(g.ast, func(n ast.Node) bool {
			if f, ok := n.(*ast.Field); ok && f.Tag != nil {
				tags[f.Tag] = true
			}
			return true
		})
		ast.Inspect(g.ast, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING || tags[lit] {
				return true
			}
			if _, isImport := importLit(g.ast, lit); isImport {
				return true
			}
			v, _ := strconv.Unquote(lit.Value)
			if name, hit := keys[v]; hit {
				t.Errorf("%s:%d: literal %q; use constants.%s", g.rel, g.line(lit.Pos()), v, name)
			}
			return true
		})
	}
}

func TestEveryGoFileHasSiblingTest(t *testing.T) {
	files := goFiles(t)
	have := map[string]bool{}
	for _, g := range files {
		have[g.rel] = true
	}
	for _, g := range files {
		base := path.Base(g.rel)
		if g.test || !checkedDir(t, g.dir) || SIBLING_TEST_EXEMPT[base] || migratedExemptions(t, g.dir)[base] {
			continue
		}
		hasFunc := false
		for _, d := range g.ast.Decls {
			if _, ok := d.(*ast.FuncDecl); ok {
				hasFunc = true
			}
		}
		if want := strings.TrimSuffix(g.rel, ".go") + "_test.go"; hasFunc && !have[want] {
			t.Errorf("%s: declares functions but %s does not exist", g.rel, want)
		}
	}
}

func TestSizeReport(t *testing.T) {
	for _, g := range goFiles(t) {
		if g.test {
			continue
		}
		if g.size > SIZE_FILE_LINES {
			t.Logf("split backlog: %s has %d lines (soft ceiling %d)", g.rel, g.size, SIZE_FILE_LINES)
		}
		for _, d := range g.ast.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
				if n := g.line(fn.End()) - g.line(fn.Pos()) + 1; n > SIZE_FUNC_LINES {
					t.Logf("split backlog: %s:%d %s has %d lines (soft ceiling %d)", g.rel, g.line(fn.Pos()), fn.Name.Name, n, SIZE_FUNC_LINES)
				}
			}
		}
	}
}

func importProblem(dir, p string) string {
	if !strings.HasPrefix(p, MODULE_PREFIX) {
		if (dir == "internal/types" || dir == "internal/constants") && strings.Contains(strings.SplitN(p, "/", 2)[0], ".") {
			return "foundation packages import the standard library only"
		}
		return ""
	}
	target := strings.TrimPrefix(p, MODULE_PREFIX)
	switch dir {
	case "internal/types":
		return "types imports the standard library only"
	case "internal/constants":
		if target != "internal/types" {
			return "constants imports only types"
		}
		return ""
	case "internal/utils":
		if target != "internal/types" && target != "internal/constants" {
			return "utils imports only types and constants"
		}
		return ""
	case "configs":
		return "configs imports nothing from this module"
	case "internal/tui":
		if !foundation(target) {
			return "tui imports foundation packages only"
		}
		return ""
	case "internal/dashserver":
		if !foundation(target) {
			return "dashserver imports foundation packages only"
		}
		return ""
	case "web":
		if strings.HasPrefix(p, MODULE_PREFIX) {
			return "web imports only the standard library embed"
		}
		return ""
	}
	if target == "internal/dashserver" || target == "web" {
		if dir != "internal/cli" {
			return "only internal/cli may import dashserver and web"
		}
		return ""
	}
	if (target == "internal/terminal/tmux" || target == "internal/terminal/fake") && dir != "internal/app" {
		return "concrete terminal adapters are imported only by internal/app and tests"
	}
	frontEnd := dir == "internal/cli" || dir == "internal/app" || strings.HasPrefix(dir, "cmd/") || dir == "internal/archtest"
	if !frontEnd && (target == "internal/cli" || target == "internal/tui" || target == "internal/app" || target == "internal/dashserver" || target == "web") {
		return "backend packages never import cli, tui or app"
	}
	return ""
}

func keyName(name string) bool {
	for _, p := range STRING_KEY_PREFIXES {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

func importLit(f *ast.File, lit *ast.BasicLit) (string, bool) {
	for _, imp := range f.Imports {
		if imp.Path == lit {
			return lit.Value, true
		}
	}
	return "", false
}

func TestImportProblemRules(t *testing.T) {
	cases := []struct {
		dir, imp string
		bad      bool
	}{
		{"internal/types", "time", false},
		{"internal/types", "acp/internal/constants", true},
		{"internal/types", "github.com/spf13/viper", true},
		{"internal/constants", "acp/internal/types", false},
		{"internal/constants", "acp/internal/utils", true},
		{"internal/utils", "acp/internal/constants", false},
		{"internal/utils", "acp/internal/task", true},
		{"internal/tui", "acp/internal/constants", false},
		{"internal/tui", "acp/internal/store", true},
		{"internal/dashserver", "acp/internal/constants", false},
		{"internal/dashserver", "acp/internal/store", true},
		{"web", "embed", false},
		{"web", "acp/internal/types", true},
		{"internal/app", "acp/internal/dashserver", true},
		{"internal/cli", MODULE_PREFIX + "web", false},
		{"internal/scheduler", "acp/web", true},
		{"internal/scheduler", "acp/internal/cli", true},
		{"internal/scheduler", "acp/internal/terminal/tmux", true},
		{"internal/app", "acp/internal/terminal/tmux", false},
		{"internal/cli", "acp/internal/terminal/fake", true},
		{"internal/cli", "acp/internal/app", false},
		{"configs", "acp/internal/types", true},
	}
	for _, c := range cases {
		if got := importProblem(c.dir, c.imp) != ""; got != c.bad {
			t.Errorf("importProblem(%q, %q) flagged=%v, want %v", c.dir, c.imp, got, c.bad)
		}
	}
}
