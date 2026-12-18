package types

type MarketplaceSetup struct {
	Repo        string   `json:"repo"`
	Plugins     []string `json:"plugins"`
	Installed   []string `json:"installed"`
	Warnings    []string `json:"warnings"`
	Skipped     bool     `json:"skipped,omitempty"`
	ClaudeSkill string   `json:"claude_skill,omitempty"`
}
