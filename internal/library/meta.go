package library

import (
	"encoding/json"
	"strings"
)

const (
	metaDurationKey = "duration_ms"
	metaSourceKey   = "source"
	metaPromptKey   = "prompt"
)

func parseMeta(raw string) map[string]any {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		raw = "{}"
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err != nil || obj == nil {
		return map[string]any{}
	}
	return obj
}

func encodeMeta(obj map[string]any) string {
	if obj == nil {
		obj = map[string]any{}
	}
	data, err := json.Marshal(obj)
	if err != nil {
		return "{}"
	}
	return string(data)
}

func metaInt(obj map[string]any, key string) int {
	switch v := obj[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case json.Number:
		n, _ := v.Int64()
		return int(n)
	default:
		return 0
	}
}

func metaString(obj map[string]any, key string) string {
	s, _ := obj[key].(string)
	return s
}

func metaBool(obj map[string]any, key string) bool {
	v, _ := obj[key].(bool)
	return v
}

// DurationMS reads the video duration stored in meta_json.
func (a Asset) DurationMS() int {
	return metaInt(parseMeta(a.MetaJSON), metaDurationKey)
}

// Source reads the optional origin stored in meta_json.
func (a Asset) Source() string {
	return metaString(parseMeta(a.MetaJSON), metaSourceKey)
}

// SetDurationMS writes duration into meta_json.
func (a *Asset) SetDurationMS(ms int) {
	if a == nil {
		return
	}
	obj := parseMeta(a.MetaJSON)
	if ms <= 0 {
		delete(obj, metaDurationKey)
	} else {
		obj[metaDurationKey] = ms
	}
	a.MetaJSON = encodeMeta(obj)
}

// SetSource writes an optional origin into meta_json.
func (a *Asset) SetSource(source string) {
	if a == nil {
		return
	}
	obj := parseMeta(a.MetaJSON)
	source = strings.TrimSpace(source)
	if source == "" {
		delete(obj, metaSourceKey)
	} else {
		obj[metaSourceKey] = source
	}
	a.MetaJSON = encodeMeta(obj)
}

func (a *Asset) markPrompt() {
	if a == nil {
		return
	}
	obj := parseMeta(a.MetaJSON)
	obj[metaPromptKey] = true
	a.MetaJSON = encodeMeta(obj)
}

// IsPromptAsset reports whether a text asset should use prompt helpers.
func IsPromptAsset(a Asset) bool {
	if a.Kind != KindText {
		return false
	}
	if metaBool(parseMeta(a.MetaJSON), metaPromptKey) {
		return true
	}
	if len(ParseVariables(a.Body)) > 0 {
		return true
	}
	for _, tag := range a.Tags {
		if tag.Name == "prompt" || tag.Name == "提示词" {
			return true
		}
	}
	return false
}
