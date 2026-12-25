package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"

	"acp/configs"
)

func DefaultYAML() []byte {
	return append([]byte(nil), configs.DefaultYAML...)
}

func SetKey(data []byte, key, rawVal string) ([]byte, error) {
	parts := splitKey(key)
	for _, p := range parts {
		if p == "" {
			return nil, fmt.Errorf("invalid key %q", key)
		}
		if p != strings.ToLower(p) {
			return nil, fmt.Errorf("key %q must be lowercase", key)
		}
	}
	var root map[string]any
	if len(bytes.TrimSpace(data)) == 0 {
		root = map[string]any{"version": 1}
	} else {
		if err := yaml.Unmarshal(data, &root); err != nil {
			return nil, fmt.Errorf("ruleset: %w", err)
		}
		if root == nil {
			root = map[string]any{"version": 1}
		}
	}
	var val any
	if err := yaml.Unmarshal([]byte(rawVal), &val); err != nil {
		return nil, fmt.Errorf("invalid value %q: %w", rawVal, err)
	}
	cur := root
	for _, p := range parts[:len(parts)-1] {
		next, ok := cur[p]
		if !ok {
			child := map[string]any{}
			cur[p] = child
			cur = child
			continue
		}
		m, ok := next.(map[string]any)
		if list, isList := next.([]any); isList && parts[0] == "routes" {
			m, ok = map[string]any{}, true
			for _, band := range bandOrder {
				m[band] = list
			}
			cur[p] = m
		}
		if !ok {
			return nil, fmt.Errorf("key %q cannot descend through %s", key, p)
		}
		cur = m
	}
	cur[parts[len(parts)-1]] = val
	out, err := yaml.Marshal(root)
	if err != nil {
		return nil, err
	}
	if _, err := Parse(out); err != nil {
		return nil, err
	}
	return out, nil
}

func UnsetKey(data []byte, key string) ([]byte, error) {
	var root map[string]any
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("ruleset: %w", err)
	}
	parts := splitKey(key)
	cur := root
	for _, p := range parts[:len(parts)-1] {
		cur, _ = cur[p].(map[string]any)
	}
	last := parts[len(parts)-1]
	if _, ok := cur[last]; !ok {
		return nil, fmt.Errorf("%s is built in or not set: it can be changed but not removed", key)
	}
	delete(cur, last)
	out, err := yaml.Marshal(root)
	if err != nil {
		return nil, err
	}
	if _, err := Parse(out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Ruleset) EffectiveYAML() ([]byte, error) {
	return yaml.Marshal(tagged(reflect.ValueOf(r)))
}

func ReadOrEmpty(path string) ([]byte, bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return b, true, nil
}

func tagged(v reflect.Value) any {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return tagged(v.Elem())
	case reflect.Struct:
		out := map[string]any{}
		for i := 0; i < v.NumField(); i++ {
			f := v.Type().Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("mapstructure"), ",")
			if !f.IsExported() || name == "-" {
				continue
			}
			if name == "" {
				name = strings.ToLower(f.Name)
			}
			out[name] = tagged(v.Field(i))
		}
		return out
	case reflect.Map:
		if v.IsNil() {
			return nil
		}
		out := map[string]any{}
		for _, k := range v.MapKeys() {
			out[fmt.Sprint(k.Interface())] = tagged(v.MapIndex(k))
		}
		return out
	case reflect.Slice:
		if v.IsNil() {
			return nil
		}
		out := make([]any, v.Len())
		for i := range out {
			out[i] = tagged(v.Index(i))
		}
		return out
	}
	return v.Interface()
}

func splitKey(key string) []string {
	if strings.Contains(key, "::") {
		return strings.Split(key, "::")
	}
	return strings.Split(key, ".")
}
