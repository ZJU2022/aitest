package runflow

import (
	"fmt"
	"os"
	"path/filepath"

	"aitest/internal/agentctx"
)

// RegressResult 发版回归任务单（等同 dbassist regress）。
type RegressResult struct {
	Product     string `json:"product"`
	AgentPath   string `json:"agentPath"`
	CursorPath  string `json:"cursorPath"`
	CursorText  string `json:"cursorText"`
	ReqPath     string `json:"requirementPath"`
}

// BuildRegressTask 根据发版说明生成回归任务（写 md + cursor 文案）。
func BuildRegressTask(product, sceneLabel, body string) (RegressResult, error) {
	cfg, err := PrepareWebRequirement(product, sceneLabel, body)
	if err != nil {
		return RegressResult{}, err
	}
	if err := DistillIfNeeded(); err != nil {
		return RegressResult{}, err
	}
	promptBody, err := agentctx.BuildRegress(cfg.Product, cfg.Requirement, "prompts/regress-from-requirement.md")
	if err != nil {
		return RegressResult{}, err
	}
	out := filepath.Join("output", cfg.Product, "regress.agent.md")
	cursor := filepath.Join("output", cfg.Product, "regress.cursor.txt")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return RegressResult{}, err
	}
	if err := os.WriteFile(out, []byte(promptBody), 0o644); err != nil {
		return RegressResult{}, err
	}
	msg := fmt.Sprintf("@db-automation 请阅读 %s 和 skills/distilled/%s/matrix.md ，根据发版需求列出应回归的 Nuwa 场景名清单。", out, cfg.Product)
	if err := os.WriteFile(cursor, []byte(msg), 0o644); err != nil {
		return RegressResult{}, err
	}
	return RegressResult{
		Product:    cfg.Product,
		AgentPath:  out,
		CursorPath: cursor,
		CursorText: msg,
		ReqPath:    cfg.Requirement,
	}, nil
}
