package web

import (
	"context"
	"strings"

	"aitest/internal/agentctx"
	"aitest/internal/llm"
	"aitest/internal/runflow"
)

const regressSystem = `你是 UCloud 数据库测试负责人。
根据发版说明和产品覆盖矩阵，输出应执行的「已有 Nuwa 场景名」清单。
要求：
- 每条：场景名、与本次改动的关系、优先级 P0/P1
- 语料无覆盖时写「需新建自动化」并说明缺什么
- 不要生成 JSON，用清晰的中文列表即可`

// RegressWithLLM 发版回归 + 大模型出清单。
func RegressWithLLM(ctx context.Context, product, title, body string, llmCfg LLMConfig) (RegressAIResponse, error) {
	out := RegressAIResponse{}
	task, err := runflow.BuildRegressTask(product, title, body)
	if err != nil {
		out.Error = err.Error()
		return out, err
	}
	out.Task = task

	prompt, err := agentctx.BuildRegress(task.Product, task.ReqPath, "prompts/regress-from-requirement.md")
	if err != nil {
		out.Error = err.Error()
		return out, err
	}
	if sec, _ := runflow.LoadMatrix(task.Product); sec.Found {
		prompt += "\n\n## 产品覆盖矩阵\n\n" + sec.Content
	}

	text, err := llm.Chat(ctx, llm.Config{
		APIKey:  llmCfg.APIKey,
		BaseURL: llmCfg.BaseURL,
		Model:   llmCfg.Model,
	}, regressSystem, prompt)
	if err != nil {
		out.Error = err.Error()
		return out, err
	}
	out.OK = true
	out.Report = strings.TrimSpace(text)
	return out, nil
}

// RegressAIResponse 回归 AI 结果。
type RegressAIResponse struct {
	OK     bool                  `json:"ok"`
	Error  string                `json:"error,omitempty"`
	Task   runflow.RegressResult `json:"task"`
	Report string                `json:"report"`
}

// RunOnlyResponse 仅 run 任务单。
type RunOnlyResponse struct {
	OK    bool                  `json:"ok"`
	Error string                `json:"error,omitempty"`
	Task  runflow.RunTaskResult `json:"task"`
}

// MatrixResponse 覆盖矩阵。
type MatrixResponse struct {
	OK       bool                  `json:"ok"`
	Error    string                `json:"error,omitempty"`
	Product  string                `json:"product"`
	Sections []runflow.MatrixSection `json:"sections,omitempty"`
	Markdown string                `json:"markdown,omitempty"`
	Tables   []runflow.MatrixTable `json:"tables"`
}

// JSONFilesResponse output json 列表。
type JSONFilesResponse struct {
	Product string   `json:"product"`
	Files   []string `json:"files"`
}
