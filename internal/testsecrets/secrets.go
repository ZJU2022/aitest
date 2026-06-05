package testsecrets

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"aitest/internal/export"
)

// ConfigPath 相对仓库根目录的凭据文件（唯一来源）。
const ConfigPath = "config/nuwa-test-secrets.json"

// Secrets Nuwa 测试环境统一变量值。
type Secrets struct {
	Version       int    `json:"version"`
	Description   string `json:"description,omitempty"`
	Passwd        string `json:"Passwd"`
	AdminPassword string `json:"AdminPassword"`
	Username      string `json:"Username"`
	AdminUser     string `json:"AdminUser"`
}

// Load 读取 config/nuwa-test-secrets.json（从当前工作目录或向上查找仓库根）。
func Load() (Secrets, error) {
	path, err := resolveConfigPath()
	if err != nil {
		return Secrets{}, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Secrets{}, fmt.Errorf("read %s: %w", path, err)
	}
	var s Secrets
	if err := json.Unmarshal(b, &s); err != nil {
		return Secrets{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if s.Passwd == "" || s.AdminPassword == "" {
		return Secrets{}, fmt.Errorf("%s: Passwd and AdminPassword required", path)
	}
	return s, nil
}

func resolveConfigPath() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for i := 0; i < 8; i++ {
		p := filepath.Join(dir, ConfigPath)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("cannot find %s from cwd", ConfigPath)
}

// ValidateBundle 检查变量组凭据与 config 一致，且非中文占位符。
func ValidateBundle(b *export.Bundle) []string {
	sec, err := Load()
	if err != nil {
		return []string{err.Error()}
	}
	required := map[string]string{
		"Passwd":        sec.Passwd,
		"AdminPassword": sec.AdminPassword,
		"Username":      sec.Username,
		"AdminUser":     sec.AdminUser,
	}
	var issues []string
	for gi, g := range b.VariableGroupList {
		for _, v := range g.Variable {
			want, ok := required[v.Name]
			if !ok {
				continue
			}
			got := fmt.Sprint(v.Value)
			if hasPlaceholder(got) {
				issues = append(issues, fmt.Sprintf("VariableGroupList[%d].%s: placeholder or invalid password %q (use config/%s)", gi, v.Name, got, filepath.Base(ConfigPath)))
				continue
			}
			if want != "" && got != want {
				issues = append(issues, fmt.Sprintf("VariableGroupList[%d].%s: got %q want %q from %s", gi, v.Name, got, want, ConfigPath))
			}
		}
	}
	for _, sc := range b.ScenarioList {
		if sc.ProductID != "UDB MySQL" {
			continue
		}
		if len(b.VariableGroupList) < 2 {
			issues = append(issues, fmt.Sprintf("scenario %q: 需要至少 2 个变量组（国内 + 海外）", sc.Name))
		}
		if !scenarioVarSet(sc.Variable, "MachineType") {
			issues = append(issues, fmt.Sprintf("scenario %q: ScenarioList[].Variable 缺少 MachineType（语料要求场景级默认变量，避免 CreateUDBInstance 7257）", sc.Name))
		}
		break
	}
	return issues
}

func scenarioVarSet(vars []export.Variable, name string) bool {
	for _, v := range vars {
		if v.Name != name {
			continue
		}
		return strings.TrimSpace(fmt.Sprint(v.Value)) != ""
	}
	return false
}

func hasPlaceholder(s string) bool {
	if strings.Contains(s, "请填写") {
		return true
	}
	for _, r := range s {
		if r > unicode.MaxASCII && !unicode.IsDigit(r) {
			return true
		}
	}
	return false
}
