package runflow

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// PrepareWebRequirement 把网页里写的需求存成 md，并算出输出路径。
func PrepareWebRequirement(product, sceneName, body string) (Config, error) {
	product = strings.ToLower(strings.TrimSpace(product))
	if product == "" {
		product = "mysql"
	}
	sceneName = strings.TrimSpace(sceneName)
	body = strings.TrimSpace(body)
	if sceneName == "" {
		return Config{}, fmt.Errorf("请填写场景名称")
	}
	if body == "" {
		return Config{}, fmt.Errorf("请填写需求内容")
	}
	if !strings.Contains(body, "产品") && !strings.Contains(strings.ToLower(body), "product") {
		body = fmt.Sprintf("产品: %s\n\n%s", product, body)
	}
	if !strings.Contains(body, "#") {
		body = fmt.Sprintf("# 需求：%s\n\n%s", sceneName, body)
	}
	name := fmt.Sprintf("web-%s-%s", time.Now().Format("20060102-150405"), safeName(sceneName))
	path := filepath.Join("requirements", name+".md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return Config{}, err
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		return Config{}, err
	}
	return ParseRequirement(path, sceneName, product)
}
