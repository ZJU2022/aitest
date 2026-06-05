package web

// LLMConfig 用户自备大模型（仅本次请求，服务端不保存）。
type LLMConfig struct {
	APIKey  string `json:"apiKey"`
	BaseURL string `json:"baseURL"`
	Model   string `json:"model"`
}

// GenerateRequest 网页一键生成。
type GenerateRequest struct {
	Product         string    `json:"product"`
	SceneName       string    `json:"sceneName"`
	RequirementBody string    `json:"requirementBody"`
	LLM             LLMConfig `json:"llm"`
}

// ValidatePart 自动校验结果（步骤 ③）。
type ValidatePart struct {
	OK       bool     `json:"ok"`
	Messages []string `json:"messages"`
	JSONPath string   `json:"jsonPath"`
}

// GenerateResponse 完整流水线结果。
type GenerateResponse struct {
	OK              bool         `json:"ok"`
	Error           string       `json:"error,omitempty"`
	Product         string       `json:"product"`
	SceneName       string       `json:"sceneName"`
	RequirementPath string       `json:"requirementPath"`
	JSONPath        string       `json:"jsonPath"`
	Generated       bool         `json:"generated"`
	Validate        ValidatePart `json:"validate"`
}
