package install

import "io/fs"

type Role struct {
	Name        string
	Description string
	ReadOnly    bool
	Version     string
	Tags        []string
	Tools       []string
	Body        string
}

type Host struct {
	Name      string
	Dir       string
	Ext       string
	SkillsDir string
	HooksFile string
	RulesFile string
	Hooks     map[string]string
	Render    func(Role) []byte
}

type Options struct {
	FailAfter int
	Version   string
}

type DesiredOpts struct {
	OmitClaudeEmbeddedSkill bool
	Removed                 map[string]bool
	ClaudeDir               string
}

type Layout struct {
	Home     string
	StateDir string
}

type Item struct {
	Rel     string
	Content []byte
	Mode    fs.FileMode
	Hooks   map[string]string
	IsHooks bool
}

type Manifest struct {
	Version    int                          `json:"version"`
	ACPVersion string                       `json:"acp_version,omitempty"`
	Generation int                          `json:"generation"`
	Files      map[string]fileEntry         `json:"files"`
	Hooks      map[string]map[string]string `json:"hooks"`
}

type InstalledInfo struct {
	Generation int
	Version    string
	Files      int
	Stale      bool
}

type AppInfo struct {
	Name, Roles, Skills, Hooks string
}

type Action struct {
	Op     string
	Rel    string
	Reason string

	item *Item
	next []byte
}

type change struct {
	Rel    string `json:"rel"`
	Had    bool   `json:"had"`
	Hooked bool   `json:"hooked"`
	Kept   bool   `json:"kept,omitempty"`
}

type genRecord struct {
	Generation int      `json:"generation"`
	Changes    []change `json:"changes"`
}

type fileEntry struct {
	SHA  string      `json:"sha256"`
	Mode fs.FileMode `json:"mode"`
}
