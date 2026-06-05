package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Config 用户自带的大模型（OpenAI 兼容接口）。
type Config struct {
	APIKey  string
	BaseURL string // 如 https://api.openai.com 或 https://api.deepseek.com
	Model   string
}

// Chat 调用 chat/completions，返回助手正文。
func Chat(ctx context.Context, cfg Config, system, user string) (string, error) {
	key := strings.TrimSpace(cfg.APIKey)
	if key == "" {
		return "", fmt.Errorf("请填写 API Key")
	}
	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		return "", fmt.Errorf("请填写模型名称")
	}
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		base = "https://api.openai.com"
	}
	url := base + "/v1/chat/completions"

	body := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"temperature": 0.2,
	}
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	client := &http.Client{Timeout: 18 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("调用大模型失败: %w", err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := string(b)
		if len(msg) > 500 {
			msg = msg[:500] + "…"
		}
		if resp.StatusCode == 401 {
			return "", fmt.Errorf("API Key 无效（401）: 请到 https://yq66.ai 控制台 → 令牌管理，复制 default 密钥，更新 config/llm.local.json 或网页「模型设置」后保存。原始信息: %s", msg)
		}
		return "", fmt.Errorf("大模型返回 %d: %s", resp.StatusCode, msg)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return "", fmt.Errorf("解析大模型响应失败: %w", err)
	}
	if out.Error != nil && out.Error.Message != "" {
		return "", fmt.Errorf("大模型错误: %s", out.Error.Message)
	}
	if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("大模型没有返回内容")
	}
	return out.Choices[0].Message.Content, nil
}
