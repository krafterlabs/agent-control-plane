package constants

import "time"

const (
	MARKETPLACE_REPO                  = "krafterlabs/skills"
	MARKETPLACE_NAME                  = "krafterlabs"
	CLAUDE_BIN                        = "claude"
	CLAUDE_PLUGIN                     = "plugin"
	CLAUDE_PLUGIN_MARKETPLACE         = "marketplace"
	CLAUDE_PLUGIN_MARKETPLACE_ADD     = "add"
	CLAUDE_PLUGIN_INSTALL             = "install"
	CLAUDE_PLUGIN_UPDATE              = "update"
	CLAUDE_PLUGIN_UNINSTALL           = "uninstall"
	MARKETPLACE_CMD_TIMEOUT           = 60 * time.Second
	MARKETPLACE_WOULD_RUN_PREFIX      = "would run: "
	CLAUDE_DIR                        = ".claude"
	CLAUDE_SETTINGS_FILE              = "settings.json"
	CLAUDE_SETTINGS_MARKETPLACES      = "extraKnownMarketplaces"
	CLAUDE_SETTINGS_AUTO_UPDATE       = "autoUpdate"
	CLAUDE_SETTINGS_SOURCE            = "source"
	CLAUDE_SETTINGS_REPO              = "repo"
	CLAUDE_SOURCE_GITHUB              = "github"
	MARKETPLACE_WARN_AUTO_UPDATE_FMT  = "warning: could not turn on plugin auto-update (%v): use /plugin, Marketplaces, %s"
	MARKETPLACE_WARN_INSTALL_FMT      = "warning: could not install %s: run: %s"
	MARKETPLACE_WARN_ADD_FMT          = "warning: could not add marketplace: run: %s"
	MARKETPLACE_WARN_UPDATE_FMT       = "warning: could not update %s: run: %s"
	MARKETPLACE_WARN_UNINSTALL_FMT    = "warning: could not uninstall %s: run: %s"
	MARKETPLACE_WARN_MISSING_FMT      = "warning: claude not found on PATH: run: %s"
	MARKETPLACE_WARN_ACP_FALLBACK_FMT = "warning: could not install acp: installed the embedded ACP skills instead; run: %s"
	MARKETPLACE_CLAUDE_SKILL_PLUGIN   = "plugin"
	MARKETPLACE_CLAUDE_SKILL_EMBEDDED = "embedded"
)

var MARKETPLACE_PLUGINS = []string{"acp", "krafterlabs-core"}
