package runflow

import (
	"fmt"

	"aitest/internal/export"
	"aitest/internal/validate"
)

// FinishResult 供 CLI 与 Web 共用。
type FinishResult struct {
	OK       bool     `json:"ok"`
	Messages []string `json:"messages"`
	JSONPath string   `json:"jsonPath"`
}

// FinishCheck 校验 Nuwa JSON，不打印到终端。
func FinishCheck(jsonPath string) (FinishResult, error) {
	res := FinishResult{JSONPath: jsonPath}
	bundle, err := export.LoadBundle(jsonPath)
	if err != nil {
		return res, err
	}
	issues := validate.Bundle(bundle)
	if len(issues) == 0 {
		res.OK = true
		res.Messages = []string{
			"✓ JSON 可导入 Nuwa",
			"网页: 自动化测试 → 场景管理 → 导入场景",
			"覆盖导入时请勾选「覆盖变量组」",
			"然后: 场景调试",
		}
		return res, nil
	}
	for _, i := range issues {
		res.Messages = append(res.Messages, fmt.Sprintf("✗ %s: %s", i.Path, i.Message))
	}
	return res, fmt.Errorf("校验未通过")
}
