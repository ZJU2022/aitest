package export

import (
	"encoding/json"
	"fmt"
	"os"
)

func LoadBundle(path string) (*Bundle, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return LoadBundleBytes(b, path)
}

func LoadBundleBytes(b []byte, label string) (*Bundle, error) {
	var bundle Bundle
	if err := json.Unmarshal(b, &bundle); err != nil {
		if label == "" {
			label = "json"
		}
		return nil, fmt.Errorf("parse %s: %w", label, err)
	}
	return &bundle, nil
}

func WalkSteps(steps []Step, fn func(depth int, s Step) bool) {
	var walk func(depth int, list []Step) bool
	walk = func(depth int, list []Step) bool {
		for _, s := range list {
			if !fn(depth, s) {
				return false
			}
			if ch, ok := s["Children"].([]any); ok {
				children := make([]Step, 0, len(ch))
				for _, c := range ch {
					if m, ok := c.(map[string]any); ok {
						children = append(children, m)
					}
				}
				if len(children) > 0 && !walk(depth+1, children) {
					return false
				}
			}
		}
		return true
	}
	walk(0, steps)
}

func StepType(s Step) string {
	if t, _ := s["Type"].(string); t != "" {
		return t
	}
	return "?"
}

func StepName(s Step) string {
	if n, _ := s["Name"].(string); n != "" {
		return n
	}
	return ""
}

func HTTPAction(s Step) string {
	if a, _ := s["ApiName"].(string); a != "" {
		return a
	}
	if p, ok := s["Payload"].(map[string]any); ok {
		if a, _ := p["Action"].(string); a != "" {
			return a
		}
	}
	return ""
}

func HTTPProduct(s Step) string {
	if p, _ := s["Product"].(string); p != "" {
		return p
	}
	return ""
}
