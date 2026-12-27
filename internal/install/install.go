package install

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"acp/internal/constants"
)

func DesiredWithVersionOpts(binary []byte, version string, opt DesiredOpts, extra ...Role) ([]Item, error) {
	var items []Item
	if len(binary) > 0 {
		items = append(items, Item{Rel: binaryRel, Content: binary, Mode: 0o755})
	}
	skills, err := skillFiles()
	if err != nil {
		return nil, err
	}
	rs, err := Roles(extra...)
	if err != nil {
		return nil, err
	}
	done := map[string]bool{}
	for _, h := range Hosts {
		if !done[h.SkillsDir] {
			done[h.SkillsDir] = true
			hostSkills := skills
			if opt.OmitClaudeEmbeddedSkill && h.SkillsDir == ".claude/skills" {
				hostSkills = nil
			}
			for _, p := range slices.Sorted(maps.Keys(hostSkills)) {
				content := hostSkills[p]
				if version != "" && strings.HasSuffix(p, ".md") {
					content = stampFrontmatter(content, version)
				}
				items = append(items, Item{Rel: h.SkillsDir + "/" + p, Content: content, Mode: 0o644})
			}
		}
		if h.RulesFile != "" {
			items = append(items, Item{Rel: h.RulesFile, Content: codexRules, Mode: 0o644})
		}
		for _, r := range rs {
			if opt.Removed[r.Name] {
				continue
			}
			content := h.Render(r)
			if version != "" {
				if h.Ext == ".toml" {
					content = append([]byte("# acp_version: "+version+"\n"), content...)
				} else {
					content = stampFrontmatter(content, version)
				}
			}
			items = append(items, Item{Rel: h.AgentRel(r.Name), Content: content, Mode: 0o644})
		}
	}
	for _, h := range Hosts {
		if h.HooksFile != "" {
			items = append(items, Item{Rel: h.HooksFile, IsHooks: true, Hooks: h.Hooks, Mode: 0o600})
		}
	}
	if opt.ClaudeDir != "" {
		for i := range items {
			if rest, ok := strings.CutPrefix(items[i].Rel, constants.CLAUDE_DIR+"/"); ok {
				items[i].Rel = filepath.ToSlash(filepath.Join(opt.ClaudeDir, rest))
			}
		}
	}
	return items, nil
}

func (l Layout) Plan(items []Item) ([]Action, error) {
	m, err := l.loadManifest()
	if err != nil {
		return nil, err
	}
	var acts []Action
	want := map[string]bool{}
	for i := range items {
		it := &items[i]
		want[it.Rel] = true
		a := Action{Rel: it.Rel, item: it}
		if s := l.symlinkedAncestor(it.Rel); s != "" {
			a.Op, a.Reason = "conflict", "parent directory is a symlink"
			acts = append(acts, a)
			continue
		}
		fi, lerr := os.Lstat(l.abs(it.Rel))
		if lerr == nil && fi.Mode()&fs.ModeSymlink != 0 {
			a.Op, a.Reason = "conflict", "target is a symlink"
			acts = append(acts, a)
			continue
		}
		disk, rerr := os.ReadFile(l.abs(it.Rel))
		exists := rerr == nil
		if rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {
			return nil, rerr
		}
		if it.IsHooks {
			acts = append(acts, l.planHooks(a, it, disk, exists, m))
			continue
		}
		prev, owned := m.Files[it.Rel]
		switch {
		case !exists:
			a.Op = "create"
		case sha(disk) == sha(it.Content):
			a.Op = "noop"
		case !owned:
			a.Op, a.Reason = "conflict", "file exists and is not owned by acp"
		case sha(disk) != prev.SHA && it.Rel != binaryRel:
			a.Op, a.Reason = "conflict", "owned file was modified on disk"
		default:
			a.Op = "update"
		}
		a.next = it.Content
		acts = append(acts, a)
	}
	var stale []string
	for rel := range m.Files {
		if !want[rel] {
			stale = append(stale, rel)
		}
	}
	sort.Strings(stale)
	for _, rel := range stale {
		a := Action{Rel: rel, Op: "remove"}
		if l.behindSymlink(rel) {
			a.Op, a.Reason = "noop", "behind a symlink, left alone"
		} else if disk, err := os.ReadFile(l.abs(rel)); err == nil && sha(disk) != m.Files[rel].SHA && rel != binaryRel {
			a.Op, a.Reason = "conflict", "owned file was modified on disk"
		} else if err != nil {
			a.Op = "noop"
		}
		acts = append(acts, a)
	}
	return acts, nil
}

func Conflicts(acts []Action) []Action {
	var out []Action
	for _, a := range acts {
		if a.Op == "conflict" {
			out = append(out, a)
		}
	}
	return out
}

func (l Layout) Status(currentVersion string) (InstalledInfo, error) {
	m, err := l.loadManifest()
	if err != nil {
		return InstalledInfo{}, err
	}
	stale := m.Generation > 0 && currentVersion != "" && m.ACPVersion != "" && m.ACPVersion != currentVersion
	return InstalledInfo{
		Generation: m.Generation,
		Version:    m.ACPVersion,
		Files:      len(m.Files),
		Stale:      stale,
	}, nil
}

func stampFrontmatter(b []byte, version string) []byte {
	s := string(b)
	rest, ok := strings.CutPrefix(s, "---\n")
	if !ok {
		return b
	}
	fm, tail, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return b
	}
	return []byte("---\n" + fm + "\nacp_version: " + version + "\n---\n" + tail)
}

func newManifest() *Manifest {
	return &Manifest{Version: 1, Files: map[string]fileEntry{}, Hooks: map[string]map[string]string{}}
}

func sha(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func (l Layout) abs(rel string) string {
	if path.IsAbs(rel) {
		return filepath.FromSlash(rel)
	}
	return filepath.Join(l.Home, filepath.FromSlash(rel))
}

func (l Layout) loadManifest() (*Manifest, error) {
	b, err := os.ReadFile(filepath.Join(l.StateDir, "manifest.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return newManifest(), nil
	}
	if err != nil {
		return nil, err
	}
	m := newManifest()
	if err := json.Unmarshal(b, m); err != nil {
		return nil, fmt.Errorf("install: corrupt manifest: %w", err)
	}
	if m.Version != 1 {
		return nil, fmt.Errorf("install: unsupported manifest version %d", m.Version)
	}
	return m, nil
}

func (l Layout) symlinkedAncestor(rel string) string {
	parts := strings.Split(rel, "/")
	cur := l.Home
	if path.IsAbs(rel) {
		cur = "/"
	}
	for _, p := range parts[:len(parts)-1] {
		cur = filepath.Join(cur, p)
		if fi, err := os.Lstat(cur); err == nil && fi.Mode()&fs.ModeSymlink != 0 {
			return cur
		}
	}
	return ""
}

func (l Layout) behindSymlink(rel string) bool {
	if l.symlinkedAncestor(rel) != "" {
		return true
	}
	fi, err := os.Lstat(l.abs(rel))
	return err == nil && fi.Mode()&fs.ModeSymlink != 0
}

func (l Layout) planHooks(a Action, it *Item, disk []byte, exists bool, m *Manifest) Action {
	merged, err := mergeHooks(it.Rel, disk, it.Hooks)
	if err != nil {
		a.Op, a.Reason = "conflict", err.Error()
		return a
	}
	if exists {
		owned := ownedHooks(it.Rel, disk)
		if prev := m.Hooks[it.Rel]; len(owned) > 0 && !sameMap(owned, prev) && !sameMap(owned, it.Hooks) {
			a.Op, a.Reason = "conflict", "acp-owned hook entries were modified"
			return a
		}
	}
	a.next = merged
	switch {
	case exists && bytes.Equal(merged, disk):
		a.Op = "noop"
	case !exists:
		a.Op = "create"
	default:
		a.Op = "update"
	}
	return a
}

func sameMap(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func conflictErr(acts []Action) error {
	var b strings.Builder
	for _, a := range Conflicts(acts) {
		fmt.Fprintf(&b, "\n  %s: %s", a.Rel, a.Reason)
	}
	return fmt.Errorf("%w:%s", ErrConflict, b.String())
}
