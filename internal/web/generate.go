package web

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"aitest/internal/agentctx"
	"aitest/internal/export"
	"aitest/internal/llm"
	"aitest/internal/runflow"
)

const llmSystemPrompt = `你是 UCloud 数据库 Nuwa 测试自动化专家。
根据用户给出的任务说明，编写可直接导入 Nuwa 的完整 JSON。
要求：
1. 顶层必须包含 ScenarioList、VariableGroupList、FileList（FileList 可为空数组）
2. 每个 HTTP 步骤 RetCode 断言为 0；步骤 ID 连续；UUID 使用新随机 UUID，不要克隆旧场景整包
3. 只输出 JSON 本体；若使用 markdown，仅用 ` + "```json" + ` 代码块包裹`

// GeneratePipeline 网页一键：写需求 → 调大模型 → 自动校验。
func GeneratePipeline(ctx context.Context, req GenerateRequest) (GenerateResponse, error) {
	out := GenerateResponse{}
	if err := runflow.DistillIfNeeded(); err != nil {
		out.Error = err.Error()
		return out, err
	}
	cfg, err := runflow.PrepareWebRequirement(req.Product, req.SceneName, req.RequirementBody)
	if err != nil {
		out.Error = err.Error()
		return out, err
	}
	out.Product = cfg.Product
	out.SceneName = cfg.SceneName
	out.RequirementPath = cfg.Requirement
	out.JSONPath = cfg.JSONPath

	prompt, err := agentctx.BuildScene(cfg.Product, cfg.Requirement, cfg.SceneName, cfg.JSONPath, "prompts/generate-from-requirement.md")
	if err != nil {
		out.Error = err.Error()
		return out, err
	}

	llmCfg := llm.Config{
		APIKey:  req.LLM.APIKey,
		BaseURL: req.LLM.BaseURL,
		Model:   req.LLM.Model,
	}
	text, err := llm.Chat(ctx, llmCfg, llmSystemPrompt, prompt)
	if err != nil {
		out.Error = err.Error()
		return out, err
	}
	raw, err := llm.ExtractJSONObject(text)
	if err != nil {
		out.Error = "从大模型回复中提取 JSON 失败: " + err.Error()
		return out, fmt.Errorf("%s", out.Error)
	}
	if _, err := export.LoadBundleBytes(raw, "preview"); err != nil {
		out.Error = "JSON 结构不对: " + err.Error()
		return out, err
	}
	if err := os.MkdirAll(filepath.Dir(cfg.JSONPath), 0o755); err != nil {
		out.Error = err.Error()
		return out, err
	}
	if err := os.WriteFile(cfg.JSONPath, raw, 0o644); err != nil {
		out.Error = err.Error()
		return out, err
	}
	out.Generated = true

	res, err := runflow.FinishCheck(cfg.JSONPath)
	out.Validate = ValidatePart{OK: res.OK, Messages: res.Messages, JSONPath: res.JSONPath}
	if err != nil {
		out.Error = err.Error()
		out.OK = false
		return out, err
	}
	out.OK = true
	return out, nil
}

// DefaultGenerateTimeout 大模型生成可能较慢。
const DefaultGenerateTimeout = 18 * time.Minute
