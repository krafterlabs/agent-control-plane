package config

import (
	"acp/internal/constants"
	"fmt"

	"gopkg.in/yaml.v3"
)

func (r *Ruleset) KnowRoles(readOnly map[string]bool) { r.roles = readOnly }

func (r *Ruleset) CheckReviewRoles() error {
	for _, role := range r.ReviewRequired {
		_, known := r.roles[role]
		if _, routed := r.Routes[role]; !known && !routed {
			return fmt.Errorf("review_required: unknown role %q", role)
		}
	}
	return nil
}

func (r *Ruleset) Remove(roles map[string]bool) { r.removed = roles }

func (r *Ruleset) Removed(role string) error {
	if r.removed[role] {
		return fmt.Errorf("role %q is removed; run acp roles restore %s", role, role)
	}
	return nil
}

func (r *Ruleset) RouteFor(role string) (map[string][]string, bool) {
	if role == constants.ROUTE_DEFAULT || role == constants.ROUTE_DEFAULT_READ {
		return nil, false
	}
	if bands, ok := r.Routes[role]; ok {
		return bands, true
	}
	read, known := r.roles[role]
	if !known {
		return nil, false
	}
	from := constants.ROUTE_DEFAULT
	if read {
		from = constants.ROUTE_DEFAULT_READ
	}
	bands, ok := r.Routes[from]
	return bands, ok
}

func expandRouteLists(data []byte) []byte {
	var root map[string]any
	if yaml.Unmarshal(data, &root) != nil {
		return data
	}
	routes, _ := root["routes"].(map[string]any)
	expanded := false
	for role, v := range routes {
		list, ok := v.([]any)
		if !ok {
			continue
		}
		bands := map[string]any{}
		for _, band := range bandOrder {
			bands[band] = list
		}
		routes[role], expanded = bands, true
	}
	if !expanded {
		return data
	}
	out, err := yaml.Marshal(root)
	if err != nil {
		return data
	}
	return out
}
