package install

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"acp/internal/constants"

	"gopkg.in/yaml.v3"
)

func Roles(extra ...Role) ([]Role, error) {
	ents, err := fs.ReadDir(assetFS, "assets/roles")
	if err != nil {
		return nil, err
	}
	byName := map[string]Role{}
	var errs []error
	for _, e := range ents {
		b, err := assetFS.ReadFile("assets/roles/" + e.Name())
		if err != nil {
			return nil, err
		}
		r, err := ParseRole(e.Name(), b)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		byName[r.Name] = r
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	for _, r := range extra {
		byName[r.Name] = r
	}
	out := make([]Role, 0, len(byName))
	for _, n := range slices.Sorted(maps.Keys(byName)) {
		out = append(out, byName[n])
	}
	return out, nil
}

func BuiltinRoleSource(name string) ([]byte, bool) {
	b, err := assetFS.ReadFile("assets/roles/" + name + ".md")
	return b, err == nil
}

func LoadRoles(dir string) ([]Role, error) {
	ents, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Role
	var errs []error
	for _, e := range ents {
		if e.IsDir() || filepath.Ext(e.Name()) != ".md" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		r, err := ParseRole(e.Name(), b)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, errors.Join(errs...)
}

func RemovedRoles(dir string) (map[string]bool, error) {
	ents, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, e := range ents {
		if name, ok := strings.CutSuffix(e.Name(), constants.ROLE_REMOVED_EXT); ok && !e.IsDir() {
			out[name] = true
		}
	}
	return out, nil
}

func ParseRole(file string, src []byte) (Role, error) {
	base := strings.TrimSuffix(file, ".md")
	fm, body, ok := splitFrontmatter(src)
	if !ok {
		return Role{}, fmt.Errorf("role %s: missing --- frontmatter", file)
	}
	var meta struct {
		Name        string   `yaml:"name"`
		Description string   `yaml:"description"`
		Access      string   `yaml:"access"`
		Version     string   `yaml:"version"`
		Tags        []string `yaml:"tags"`
		Tools       []string `yaml:"tools"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(fm))
	dec.KnownFields(true)
	if err := dec.Decode(&meta); err != nil {
		return Role{}, fmt.Errorf("role %s: %w", file, err)
	}
	switch {
	case !roleName.MatchString(base):
		return Role{}, fmt.Errorf("role %s: file name must be lowercase letters, digits and dashes", file)
	case meta.Name != base:
		return Role{}, fmt.Errorf("role %s: name %q must equal the file name", file, meta.Name)
	case strings.TrimSpace(meta.Description) == "" || strings.ContainsAny(meta.Description, "\r\n"):
		return Role{}, fmt.Errorf("role %s: description must be one non-empty line", file)
	case meta.Access != "read" && meta.Access != "write":
		return Role{}, fmt.Errorf("role %s: access must be read or write, got %q", file, meta.Access)
	case strings.TrimSpace(body) == "":
		return Role{}, fmt.Errorf("role %s: body is empty", file)
	}
	if err := checkTools(meta.Tools, meta.Access == "read"); err != nil {
		return Role{}, fmt.Errorf("role %s: %w", file, err)
	}
	return Role{Name: meta.Name, Description: strings.TrimSpace(meta.Description), ReadOnly: meta.Access == "read", Version: strings.TrimSpace(meta.Version), Tags: meta.Tags, Tools: meta.Tools, Body: strings.TrimSpace(body)}, nil
}

func FormatRole(name, description, access, body string) ([]byte, error) {
	meta := struct {
		Name        string `yaml:"name"`
		Description string `yaml:"description"`
		Access      string `yaml:"access"`
	}{Name: name, Description: strings.TrimSpace(description), Access: access}
	hdr, err := yaml.Marshal(meta)
	if err != nil {
		return nil, err
	}
	b := []byte("---\n" + string(hdr) + "---\n\n" + strings.TrimSpace(body) + "\n")
	if _, err := ParseRole(name+".md", b); err != nil {
		return nil, err
	}
	return b, nil
}

func ValidRoleName(name string) bool { return roleName.MatchString(name) }

func splitFrontmatter(src []byte) ([]byte, string, bool) {
	s := strings.ReplaceAll(string(src), "\r\n", "\n")
	rest, ok := strings.CutPrefix(s, "---\n")
	if !ok {
		return nil, "", false
	}
	fm, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		if fm, ok = strings.CutSuffix(rest, "\n---"); !ok {
			return nil, "", false
		}
	}
	return []byte(fm), body, true
}

func checkTools(tools []string, readOnly bool) error {
	if tools != nil && len(tools) == 0 {
		return errors.New("tools must not be empty; omit it for the defaults")
	}
	for _, t := range tools {
		if _, ok := constants.ROLE_GEMINI_TOOLS[t]; !ok {
			return fmt.Errorf("unknown tool %q", t)
		}
		if readOnly && (t == constants.ROLE_TOOL_EDIT || t == constants.ROLE_TOOL_WRITE) {
			return fmt.Errorf("a read role cannot have the %s tool", t)
		}
	}
	return nil
}

var roleName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
