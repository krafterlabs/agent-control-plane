package config

import (
	"acp/internal/task"
	"acp/internal/types"
)

type RouteInput struct {
	Role     string
	Band     string
	Provider string
	Scores   task.Scores
	Quota    map[string]int
	Weekly   map[string]int
	Sonnet   map[string]int
	Live     map[string]int
	OptedIn  map[string]bool

	Launchable func(profile string) string
}

type Candidate struct {
	Profile string
	Skip    string
	Warning string
	Note    string
}

type Explanation struct {
	Role       string
	Inputs     task.Scores
	Total      int
	Band       string
	Matched    string
	Candidates []Candidate
	Chosen     string
	Generation string
}

type Dashboard struct {
	Port    int    `mapstructure:"port"`
	Theme   string `mapstructure:"theme"`
	Density string `mapstructure:"density"`
	Notify  *bool  `mapstructure:"notify"`
}

type Ruleset struct {
	Version        int                            `mapstructure:"version"`
	RetentionDays  int                            `mapstructure:"retention_days"`
	KeepAwake      string                         `mapstructure:"keep_awake"`
	DefaultRole    string                         `mapstructure:"default_role"`
	ReviewRequired []string                       `mapstructure:"review_required"`
	Dashboard      Dashboard                      `mapstructure:"dashboard"`
	Scoring        Scoring                        `mapstructure:"scoring"`
	Providers      map[string]Provider            `mapstructure:"providers"`
	Profiles       map[string]Profile             `mapstructure:"profiles"`
	Routes         map[string]map[string][]string `mapstructure:"routes"`

	Models  map[string]string           `mapstructure:"models"`
	Native  Native                      `mapstructure:"native"`
	Usage   UsageConfig                 `mapstructure:"usage"`
	Pricing map[string]types.UsagePrice `mapstructure:"pricing"`

	roles   map[string]bool
	removed map[string]bool
}

type UsageConfig struct {
	Enabled   bool                     `mapstructure:"enabled"`
	Providers map[string]UsageProvider `mapstructure:"providers"`
}

type UsageProvider struct {
	WindowTokens int64 `mapstructure:"window_tokens"`
}

type Scoring struct {
	Dimensions      map[string]int    `mapstructure:"dimensions"`
	Bands           map[string][2]int `mapstructure:"bands"`
	ComplexAtImpact int               `mapstructure:"complex_at_impact"`
}

type Provider struct {
	Adapter         string `mapstructure:"adapter"`
	Enabled         *bool  `mapstructure:"enabled"`
	OptIn           bool   `mapstructure:"opt_in"`
	MaxSessions     int    `mapstructure:"max_sessions"`
	QuotaCeilingPct int    `mapstructure:"quota_ceiling_pct"`
	StopCeilingPct  int    `mapstructure:"stop_ceiling_pct"`
	QuotaSource     string `mapstructure:"quota_source"`

	Command []string `mapstructure:"command"`
}

type Profile struct {
	Provider         string `mapstructure:"provider"`
	Model            string `mapstructure:"model"`
	ModelRef         string `mapstructure:"model_ref"`
	Effort           string `mapstructure:"effort"`
	Access           string `mapstructure:"access"`
	WeeklyCeilingPct int    `mapstructure:"weekly_ceiling_pct"`
	MaxMinutes       int    `mapstructure:"max_minutes"`
}

type Native struct {
	Subagents struct {
		Mode string `mapstructure:"mode"`
	} `mapstructure:"subagents"`
	Advisor struct {
		Enabled         bool `mapstructure:"enabled"`
		MaxCallsPerTask int  `mapstructure:"max_calls_per_task"`
	} `mapstructure:"advisor"`
}
