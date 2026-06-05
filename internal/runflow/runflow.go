package runflow

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"aitest/internal/agentctx"
	"aitest/internal/distill"
)

type Config struct {
	Product     string
	SceneName   string
	Requirement string
	JSONPath    string
	AgentPath   string
	CursorPath  string
}

var (
	productLine = regexp.MustCompile(`(?i)^\s*产品\s*[:：]\s*(\w+)`)
	prodEN      = regexp.MustCompile(`(?i)^\s*product\s*[:：]\s*(\w+)`)
	titleLine   = regexp.MustCompile(`^#\s*需求[：:]\s*(.+)`)
)

// ParseRequirement 从 md 读取产品与场景名（可覆盖 flag）。
func ParseRequirement(path, nameFlag, productFlag string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	text := string(b)
	cfg := Config{
		Product:     productFlag,
		SceneName:   strings.TrimSpace(nameFlag),
		Requirement: path,
	}
	if cfg.Product == "" || cfg.Product == "mysql" {
		for _, line := range strings.Split(text, "\n") {
			if m := productLine.FindStringSubmatch(line); len(m) > 1 {
				cfg.Product = strings.ToLower(m[1])
				break
			}
			if m := prodEN.FindStringSubmatch(line); len(m) > 1 {
				cfg.Product = strings.ToLower(m[1])
				break
			}
		}
	}
	if cfg.Product == "" {
		cfg.Product = "mysql"
	}
	if cfg.SceneName == "" {
		for _, line := range strings.Split(text, "\n") {
			if m := titleLine.FindStringSubmatch(strings.TrimSpace(line)); len(m) > 1 {
				cfg.SceneName = strings.TrimSpace(m[1])
				break
			}
		}
	}
	if cfg.SceneName == "" {
		base := filepath.Base(path)
		cfg.SceneName = strings.TrimSuffix(base, filepath.Ext(base))
	}
	safe := safeName(cfg.SceneName)
	cfg.JSONPath = filepath.Join("output", cfg.Product, safe+".json")
	cfg.AgentPath = filepath.Join("output", cfg.Product, safe+".agent.md")
	cfg.CursorPath = filepath.Join("output", cfg.Product, safe+".cursor.txt")
	return cfg, nil
}

func safeName(s string) string {
	s = strings.TrimSpace(s)
	for _, c := range []string{" ", "/"} {
		s = strings.ReplaceAll(s, c, "_")
	}
	return s
}

// NeedsDistill 语料或 1.md 比蒸馏结果新。
func NeedsDistill() bool {
	if _, err := os.Stat("skills/distilled/nuwa-rules/00-PLATFORM-SUMMARY.md"); os.IsNotExist(err) {
		return true
	}
	distillTime := latestMtime("skills/distilled")
	srcTime := latestMtime("data")
	if r, err := os.Stat("1.md"); err == nil && r.Size() > 100 {
		if t := r.ModTime(); t.After(distillTime) {
			return true
		}
	}
	return srcTime.After(distillTime)
}

func latestMtime(root string) time.Time {
	var max time.Time
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if info.ModTime().After(max) {
			max = info.ModTime()
		}
		return nil
	})
	return max
}

func DistillIfNeeded() error {
	if !NeedsDistill() {
		return nil
	}
	fmt.Println("→ 自动蒸馏语料（首次或 data/1.md 有更新）…")
	return distill.Run("data", "1.md")
}

// BuildAgentTask 生成 .agent.md 与给 Cursor 的一键复制文案。
func BuildAgentTask(cfg Config) error {
	if err := DistillIfNeeded(); err != nil {
		return err
	}
	body, err := agentctx.BuildScene(cfg.Product, cfg.Requirement, cfg.SceneName, cfg.JSONPath, "prompts/generate-from-requirement.md")
	if err != nil {
		return err
	}
	_ = os.MkdirAll(filepath.Dir(cfg.AgentPath), 0o755)
	if err := os.WriteFile(cfg.AgentPath, []byte(body), 0o644); err != nil {
		return err
	}
	prompt := fmt.Sprintf(`@db-automation 请阅读 %s ，理解 Nuwa 规则和我的需求后，新写自动化步骤（不要整包克隆旧场景），保存到 %s 。写完告诉我。`,
		cfg.AgentPath, cfg.JSONPath)
	return os.WriteFile(cfg.CursorPath, []byte(prompt), 0o644)
}

// Finish 若 JSON 已存在则校验。
func Finish(jsonPath string) error {
	if _, err := os.Stat(jsonPath); os.IsNotExist(err) {
		return fmt.Errorf("还没有 %s，请先在 Cursor 里让 Agent 生成", jsonPath)
	}
	res, err := FinishCheck(jsonPath)
	if err != nil {
		for _, m := range res.Messages {
			fmt.Println(" ", m)
		}
		return err
	}
	for _, m := range res.Messages {
		fmt.Println(" ", m)
	}
	fmt.Println("  文件:", jsonPath)
	return nil
}

// PrintSummary 跑完 run 后给用户看。
func PrintSummary(cfg Config) {
	fmt.Println()
	fmt.Println("══════════════════════════════════════")
	fmt.Println("  机器活已干完。剩下一步在 Cursor 里说一句话。")
	fmt.Println("══════════════════════════════════════")
	fmt.Println()
	fmt.Printf("  产品: %s\n  场景: %s\n\n", cfg.Product, cfg.SceneName)
	fmt.Println("  打开 Cursor，复制下面整段发送（已写入文件）:")
	fmt.Println("  " + cfg.CursorPath)
	fmt.Println()
	if b, err := os.ReadFile(cfg.CursorPath); err == nil {
		fmt.Println("  ┌────────────────────────────────────────")
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			fmt.Println("  │ " + line)
		}
		fmt.Println("  └────────────────────────────────────────")
	}
	fmt.Println()
	fmt.Printf("  Agent 生成 JSON 后执行: ./dbassist finish %s\n", cfg.JSONPath)
}
