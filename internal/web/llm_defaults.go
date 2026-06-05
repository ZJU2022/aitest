package web

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// LLMDefaults 本地默认大模型配置（config/llm.local.json，不提交 git）。
type LLMDefaults struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"baseURL"`
	Model    string `json:"model"`
	APIKey   string `json:"apiKey"`
	Doc      string `json:"doc,omitempty"`
}

// LoadLLMDefaults 读取 config/llm.local.json；不存在则返回空结构。
func LoadLLMDefaults() LLMDefaults {
	path := filepath.Join("config", "llm.local.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return LLMDefaults{}
	}
	var d LLMDefaults
	if json.Unmarshal(b, &d) != nil {
		return LLMDefaults{}
	}
	return d
}

// SaveLLMDefaults 写入 config/llm.local.json（本机配置，不提交 git）。
func SaveLLMDefaults(d LLMDefaults) error {
	if d.Doc == "" {
		d.Doc = "https://riuwkzrplh.apifox.cn/doc-8758638"
	}
	if d.Provider == "" {
		d.Provider = "yq66"
	}
	path := filepath.Join("config", "llm.local.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}
