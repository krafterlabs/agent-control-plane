package install

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"acp/internal/constants"
)

func HookSet(provider, start, stop string) map[string]string {
	return map[string]string{
		start: installedHookPrefix + provider + " subagent-start",
		stop:  installedHookPrefix + provider + " subagent-stop",
	}
}

func AssetHookSet(provider string) map[string]string {
	b, err := assetFS.ReadFile("assets/hooks.json")
	if err != nil {
		panic("install: embedded hooks.json missing: " + err.Error())
	}
	var all map[string]map[string]string
	if err := json.Unmarshal(b, &all); err != nil {
		panic("install: embedded hooks.json invalid: " + err.Error())
	}
	events := all[provider]
	if len(events) == 0 {
		return nil
	}
	out := make(map[string]string, len(events))
	for ev, kind := range events {
		out[ev] = installedHookPrefix + provider + " " + kind
		if _, turn := constants.HOOK_ACTIVITY[kind]; turn || kind == constants.HOOK_EVENT_SESSION_START {
			out[ev] += hookNeverBlocks
		}
	}
	return out
}

func mergeHooks(rel string, existing []byte, want map[string]string) ([]byte, error) {
	flat := isFlatHooks(rel)
	root := map[string]any{}
	if len(strings.TrimSpace(string(existing))) > 0 {
		if err := json.Unmarshal(existing, &root); err != nil {
			return nil, fmt.Errorf("%s is not valid JSON: %w", rel, err)
		}
	}
	hooks, _ := root["hooks"].(map[string]any)
	if root["hooks"] != nil && hooks == nil {
		return nil, fmt.Errorf("%s: hooks is not an object", rel)
	}
	if hooks == nil {
		hooks = map[string]any{}
	}
	for ev, v := range hooks {
		list, ok := v.([]any)
		if !ok {
			return nil, fmt.Errorf("%s: hooks.%s is not a list", rel, ev)
		}
		var kept []any
		for _, g := range list {
			if g, keep := withoutACP(flat, g); keep {
				kept = append(kept, g)
			}
		}
		if len(kept) == 0 {
			delete(hooks, ev)
		} else {
			hooks[ev] = kept
		}
	}
	for _, ev := range sortedKeys(want) {
		entry := map[string]any{"hooks": []any{map[string]any{"type": "command", "command": want[ev]}}}
		if flat {
			entry = map[string]any{"command": want[ev]}
		}
		list, _ := hooks[ev].([]any)
		hooks[ev] = append(list, entry)
	}
	if len(hooks) == 0 {
		delete(root, "hooks")
	} else {
		root["hooks"] = hooks
	}
	if flat {
		if len(hooks) > 0 && root["version"] == nil {
			root["version"] = 1
		}
		if len(hooks) == 0 && len(root) == 1 && root["version"] != nil {
			delete(root, "version")
		}
	}
	if len(root) == 0 && len(want) == 0 {
		return []byte("{}\n"), nil
	}
	b, err := json.MarshalIndent(root, "", "  ")
	return append(b, '\n'), err
}

func ownedHooks(rel string, settings []byte) map[string]string {
	flat := isFlatHooks(rel)
	out := map[string]string{}
	var root struct {
		Hooks map[string][]any `json:"hooks"`
	}
	if json.Unmarshal(settings, &root) != nil {
		return out
	}
	for ev, list := range root.Hooks {
		for _, g := range list {
			if !isACPEntry(flat, g) {
				continue
			}
			m := g.(map[string]any)
			if flat {
				out[ev], _ = m["command"].(string)
				continue
			}
			hs := m["hooks"].([]any)
			out[ev] = hs[0].(map[string]any)["command"].(string)
		}
	}
	return out
}

func isFlatHooks(rel string) bool { return strings.HasPrefix(rel, ".cursor/") }

func isACPEntry(flat bool, g any) bool {
	m, ok := g.(map[string]any)
	if !ok {
		return false
	}
	if flat {
		c, _ := m["command"].(string)
		return isACPCommand(c)
	}
	hs, _ := m["hooks"].([]any)
	if len(hs) == 0 {
		return false
	}
	for _, h := range hs {
		hm, _ := h.(map[string]any)
		c, _ := hm["command"].(string)
		if !isACPCommand(c) {
			return false
		}
	}
	return true
}

func withoutACP(flat bool, g any) (any, bool) {
	m, ok := g.(map[string]any)
	if flat || !ok {
		return g, !isACPEntry(flat, g)
	}
	hs, _ := m["hooks"].([]any)
	var kept []any
	for _, h := range hs {
		hm, _ := h.(map[string]any)
		if c, _ := hm["command"].(string); !isACPCommand(c) {
			kept = append(kept, h)
		}
	}
	switch {
	case len(kept) == len(hs):
		return g, true
	case len(kept) == 0:
		return nil, false
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	out["hooks"] = kept
	return out, true
}

func isACPCommand(c string) bool {
	c = strings.TrimSpace(c)
	var bin, rest string
	if strings.HasPrefix(c, `"`) {
		end := strings.IndexByte(c[1:], '"')
		if end < 0 {
			return false
		}
		bin, rest = c[1:1+end], c[2+end:]
	} else {
		i := strings.IndexByte(c, ' ')
		if i < 0 {
			return false
		}
		bin, rest = c[:i], c[i:]
	}
	return path.Base(bin) == "acp" && strings.HasPrefix(rest, " hook ")
}
