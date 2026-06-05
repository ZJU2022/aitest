package runflow

import "os"

// RunTaskResult 等同 dbassist run（只生成任务单，不调大模型）。
type RunTaskResult struct {
	Product        string `json:"product"`
	SceneName      string `json:"sceneName"`
	RequirementPath string `json:"requirementPath"`
	AgentPath      string `json:"agentPath"`
	CursorPath     string `json:"cursorPath"`
	CursorText     string `json:"cursorText"`
	JSONPath       string `json:"jsonPath"`
}

// RunTask 保存需求并生成 Cursor 任务单（不生成 JSON）。
func RunTask(product, sceneName, body string) (RunTaskResult, error) {
	cfg, err := PrepareWebRequirement(product, sceneName, body)
	if err != nil {
		return RunTaskResult{}, err
	}
	if err := BuildAgentTask(cfg); err != nil {
		return RunTaskResult{}, err
	}
	cursor, err := os.ReadFile(cfg.CursorPath)
	if err != nil {
		return RunTaskResult{}, err
	}
	return RunTaskResult{
		Product:         cfg.Product,
		SceneName:       cfg.SceneName,
		RequirementPath: cfg.Requirement,
		AgentPath:       cfg.AgentPath,
		CursorPath:      cfg.CursorPath,
		CursorText:      string(cursor),
		JSONPath:        cfg.JSONPath,
	}, nil
}
