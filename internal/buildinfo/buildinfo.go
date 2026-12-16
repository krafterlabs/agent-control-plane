package buildinfo

import (
	"runtime"
	"runtime/debug"

	"acp/internal/types"
)

func Current(version string) types.BuildInfo {
	if version == "" {
		version = "dev"
	}
	info := types.BuildInfo{
		Version:   version,
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
	}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return info
	}
	return withSettings(info, bi.Settings)
}

func withSettings(info types.BuildInfo, settings []debug.BuildSetting) types.BuildInfo {
	for _, s := range settings {
		switch s.Key {
		case "vcs.revision":
			info.Commit = s.Value
		case "vcs.time":
			info.Date = s.Value
		case "vcs.modified":
			info.Dirty = s.Value == "true"
		}
	}
	return info
}
