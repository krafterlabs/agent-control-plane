package update

import (
	"net/http"
	"time"
)

type Options struct {
	Client    *http.Client
	LatestURL string
	BaseURL   string
	OS        string
	Arch      string
}

type CheckResult struct {
	Current string `json:"current"`
	Latest  string `json:"latest"`
	Newer   bool   `json:"newer"`
	Skipped string `json:"skipped,omitempty"`
}

type ApplyResult struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Path   string `json:"path"`
	Backup string `json:"backup"`
}

type Cache struct {
	CheckedAt time.Time `json:"checked_at"`
	Latest    string    `json:"latest"`
}
