package llm

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var fenceRE = regexp.MustCompile("(?is)```(?:json)?\\s*([\\s\\S]*?)```")

// ExtractJSONObject 从模型输出里取出 Nuwa Bundle JSON。
func ExtractJSONObject(text string) ([]byte, error) {
	text = strings.TrimSpace(text)
	if m := fenceRE.FindStringSubmatch(text); len(m) > 1 {
		if b, err := tryParseJSON(strings.TrimSpace(m[1])); err == nil {
			return b, nil
		}
	}
	if b, err := tryParseJSON(text); err == nil {
		return b, nil
	}
	start := strings.Index(text, "{")
	if start < 0 {
		return nil, fmt.Errorf("回复里没有找到 JSON")
	}
	depth := 0
	for i := start; i < len(text); i++ {
		switch text[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				candidate := text[start : i+1]
				if b, err := tryParseJSON(candidate); err == nil {
					return b, nil
				}
			}
		}
	}
	return nil, fmt.Errorf("无法解析为 Nuwa 导入 JSON（需含 ScenarioList）")
}

func tryParseJSON(s string) ([]byte, error) {
	var bundle struct {
		ScenarioList []any `json:"ScenarioList"`
	}
	if err := json.Unmarshal([]byte(s), &bundle); err != nil {
		return nil, err
	}
	if len(bundle.ScenarioList) == 0 {
		return nil, fmt.Errorf("缺少 ScenarioList")
	}
	var pretty any
	if err := json.Unmarshal([]byte(s), &pretty); err != nil {
		return nil, err
	}
	out, err := json.MarshalIndent(pretty, "", "  ")
	if err != nil {
		return nil, err
	}
	return out, nil
}
