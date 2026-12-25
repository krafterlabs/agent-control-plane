package install

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"acp/internal/constants"
)

func TestEmbeddedRolesParse(t *testing.T) {
	rs, err := Roles()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, r := range rs {
		got[r.Name] = r.ReadOnly
	}
	for _, want := range []string{"arc-reviewer", "code-reviewer", "general", "implementer", "researcher", "ui-designer"} {
		if _, ok := got[want]; !ok {
			t.Errorf("role %s missing", want)
		}
	}
	if len(got) != 6 || !got["code-reviewer"] || !got["arc-reviewer"] || got["implementer"] {
		t.Errorf("roles or access wrong: %v", got)
	}
}

func TestParseRoleRejectsBadFiles(t *testing.T) {
	cases := map[string]string{
		"no frontmatter":  "just text",
		"missing desc":    "---\nname: x\naccess: read\n---\nbody",
		"bad access":      "---\nname: x\ndescription: d\naccess: root\n---\nbody",
		"name mismatch":   "---\nname: other\ndescription: d\naccess: read\n---\nbody",
		"empty body":      "---\nname: x\ndescription: d\naccess: read\n---\n",
		"unknown key":     "---\nname: x\ndescription: d\naccess: read\nmodel: z\n---\nbody",
		"bad name chars":  "---\nname: X Y\ndescription: d\naccess: read\n---\nbody",
		"description eol": "---\nname: x\ndescription: \"a\\nb\"\naccess: read\n---\nbody",
	}
	for name, src := range cases {
		file := "x.md"
		if name == "bad name chars" {
			file = "X Y.md"
		}
		if _, err := ParseRole(file, []byte(src)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := ParseRole("x.md", []byte("---\nname: x\ndescription: d\naccess: read\n---\nbody")); err != nil {
		t.Errorf("valid role rejected: %v", err)
	}
}

func TestEveryRoleIsInstalledForEveryHost(t *testing.T) {
	rs, _ := Roles()
	its := items(t, "bin")
	have := map[string]bool{}
	for _, it := range its {
		have[it.Rel] = true
	}
	for _, h := range Hosts {
		for _, r := range rs {
			if rel := h.AgentRel(r.Name); !have[rel] {
				t.Errorf("%s not installed", rel)
			}
		}
	}
}

func TestExtraRoleIsAddedAndOverridesBuiltin(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "security.md"), []byte("---\nname: security\ndescription: Audits for vulnerabilities.\naccess: read\n---\nYou audit."), 0o644)
	os.WriteFile(filepath.Join(dir, "writer.md"), []byte("---\nname: writer\ndescription: Custom writer.\naccess: write\n---\nCustom body."), 0o644)
	extra, err := LoadRoles(dir)
	if err != nil || len(extra) != 2 {
		t.Fatalf("load: %v %v", extra, err)
	}
	its, err := DesiredWithVersionOpts([]byte("bin"), "", DesiredOpts{}, extra...)
	if err != nil {
		t.Fatal(err)
	}
	var sec, writer string
	for _, it := range its {
		switch it.Rel {
		case ".claude/agents/acp-security.md":
			sec = string(it.Content)
		case ".claude/agents/acp-writer.md":
			writer = string(it.Content)
		}
	}
	if !strings.Contains(sec, "You audit.") || strings.Contains(sec, "Edit") {
		t.Errorf("security agent: %q", sec)
	}
	if !strings.Contains(writer, "Custom body.") {
		t.Errorf("override lost: %q", writer)
	}
	if missing, err := LoadRoles(filepath.Join(dir, "nope")); err != nil || len(missing) != 0 {
		t.Errorf("missing dir should be empty: %v %v", missing, err)
	}
	b, err := FormatRole("auditor", "Checks security rules.", "read", "Inspect code carefully.")
	if err != nil {
		t.Fatal(err)
	}
	if r, err := ParseRole("auditor.md", b); err != nil || r.Name != "auditor" || !r.ReadOnly {
		t.Fatalf("round trip formatted role: %+v %v", r, err)
	}
	if _, err := FormatRole("BadName", "desc", "read", "body"); err == nil {
		t.Fatal("expected invalid role name error")
	}
	if rm, err := ParseRole("tagged.md", []byte("---\nname: tagged\ndescription: Tagged role.\naccess: read\nversion: 1.0\ntags: [review, security]\n---\nCheck things.")); err != nil || rm.Version != "1.0" || len(rm.Tags) != 2 {
		t.Fatalf("role metadata parse: %+v %v", rm, err)
	}
	if len(AssetHookSet("cursor")) != 2 || len(AssetHookSet("codex")) != 3 {
		t.Fatal("asset hook sets missing")
	}
}

const TEST_ROLE_MAX_LINES = 40

func TestEmbeddedRolesKeepTheSameSections(t *testing.T) {
	want := []string{"## Use when", "## Steps", "## Must not", "## Report", "## Done when"}
	rs, err := Roles()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rs {
		var got []string
		for _, line := range strings.Split(r.Body, "\n") {
			if strings.HasPrefix(line, "## ") {
				got = append(got, line)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s sections: %q", r.Name, got)
		}
		if !strings.Contains(r.Body, "- [ ] ") {
			t.Errorf("%s: Done when is not a checklist", r.Name)
		}
		src, err := assetFS.ReadFile("assets/roles/" + r.Name + ".md")
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(strings.TrimRight(string(src), "\n"), "\n") + 1; n > TEST_ROLE_MAX_LINES {
			t.Errorf("%s has %d lines, limit %d", r.Name, n, TEST_ROLE_MAX_LINES)
		}
	}
}

func TestEmbeddedRoleTools(t *testing.T) {
	read := []string{"Read", "Grep", "Glob", "Bash"}
	write := []string{"Read", "Grep", "Glob", "Edit", "Write", "Bash"}
	want := map[string][]string{
		"code-reviewer": read, "arc-reviewer": read,
		"researcher":  {"Read", "Grep", "Glob", "Edit", "Write", "Bash", "WebFetch", "WebSearch"},
		"ui-designer": write, "implementer": write, "general": write,
	}
	rs, err := Roles()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rs {
		if !slices.Equal(r.Tools, want[r.Name]) {
			t.Errorf("%s tools: %v, want %v", r.Name, r.Tools, want[r.Name])
		}
		for _, tool := range r.Tools {
			if _, ok := constants.ROLE_GEMINI_TOOLS[tool]; !ok {
				t.Errorf("%s: tool %q is not allowlisted", r.Name, tool)
			}
			if r.ReadOnly && (tool == "Edit" || tool == "Write") {
				t.Errorf("%s is read-only but has %s", r.Name, tool)
			}
		}
	}
}

func TestParseRoleValidatesTools(t *testing.T) {
	role := func(access, tools string) error {
		_, err := ParseRole("x.md", []byte("---\nname: x\ndescription: d\naccess: "+access+"\n"+tools+"---\nbody"))
		return err
	}
	cases := []struct {
		name, access, tools string
		ok                  bool
	}{
		{"omitted", "read", "", true},
		{"known", "write", "tools: [Read, Edit, WebFetch]\n", true},
		{"unknown", "write", "tools: [Read, Delete]\n", false},
		{"pattern", "read", "tools: [Bash(acp *)]\n", false},
		{"empty list", "write", "tools: []\n", false},
		{"read with edit", "read", "tools: [Read, Edit]\n", false},
		{"read with write", "read", "tools: [Write]\n", false},
	}
	for _, c := range cases {
		if err := role(c.access, c.tools); (err == nil) != c.ok {
			t.Errorf("%s: err=%v, want ok=%v", c.name, err, c.ok)
		}
	}
}

func TestOrchestratorIsASessionRoleNotAJobRole(t *testing.T) {
	if _, ok := BuiltinRoleSource(constants.SESSION_ROLE_ORCHESTRATOR); ok {
		t.Fatal("orchestrator has no route, so it must not ship as a job role")
	}
}

func TestRemovedRoleIsNotInstalled(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "general.off"), nil, 0o600)
	removed, err := RemovedRoles(dir)
	if err != nil || !removed["general"] {
		t.Fatalf("removed: %v %v", removed, err)
	}
	its, err := DesiredWithVersionOpts(nil, "1", DesiredOpts{Removed: removed})
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range its {
		if strings.Contains(it.Rel, "acp-general") {
			t.Errorf("%s is still installed", it.Rel)
		}
	}
}
