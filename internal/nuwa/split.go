package nuwa

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const RulesSource = "1.md"

var footerRe = regexp.MustCompile(`© 2026 PPL_TPRDD`)

// Section 是从 1.md 切出的一段 Nuwa 文档。
type Section struct {
	Title   string
	Content string
}

// ResolveRulesPath 优先 1.md，空文件时尝试 Cursor 上传副本。
func ResolveRulesPath(path string) (string, error) {
	if st, err := os.Stat(path); err == nil && st.Size() > 100 {
		return path, nil
	}
	fallback := filepath.Join(os.Getenv("HOME"), ".cursor/projects/Users-linfeiwu-go-src-aitest/uploads/1-L1-L1792-0.md")
	if st, err := os.Stat(fallback); err == nil && st.Size() > 100 {
		return fallback, nil
	}
	return path, fmt.Errorf("请保存 1.md 到项目根（Nuwa 规则文档，约 1700+ 行）")
}

// SplitRulesDoc 将 1.md 按页脚/章节拆成 RAG 片段（供 distill 写入 md）。
func SplitRulesDoc(path string) ([]Section, error) {
	path, err := ResolveRulesPath(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var sections []Section
	var cur strings.Builder
	title := "nuwa-intro"
	sc := bufio.NewScanner(f)
	// 提高单行上限（文档含长 JSON）
	buf := make([]byte, 0, 1024*1024)
	sc.Buffer(buf, 1024*1024)

	flush := func() {
		body := strings.TrimSpace(cur.String())
		if body == "" {
			return
		}
		sections = append(sections, Section{Title: title, Content: body})
		cur.Reset()
	}

	for sc.Scan() {
		line := sc.Text()
		if footerRe.MatchString(line) {
			flush()
			title = "nuwa-section"
			continue
		}
		if isTitleLine(line) {
			flush()
			title = safeTitle(line)
		}
		cur.WriteString(line)
		cur.WriteByte('\n')
	}
	flush()
	if len(sections) <= 1 {
		return splitByLineBlocks(path, 180)
	}
	return sections, nil
}

// splitByLineBlocks 当 1.md 无页脚时的兜底分块。
func splitByLineBlocks(path string, linesPer int) ([]Section, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(b), "\n")
	var out []Section
	var buf strings.Builder
	title := "nuwa-block"
	for i, line := range lines {
		if i%linesPer == 0 && buf.Len() > 0 {
			out = append(out, Section{Title: title, Content: buf.String()})
			buf.Reset()
			title = fmt.Sprintf("nuwa-block-%d", i/linesPer)
		}
		buf.WriteString(line)
		buf.WriteByte('\n')
	}
	if buf.Len() > 0 {
		out = append(out, Section{Title: title, Content: buf.String()})
	}
	return out, nil
}

func isTitleLine(line string) bool {
	line = strings.TrimSpace(line)
	if line == "" || len(line) > 120 {
		return false
	}
	if strings.HasPrefix(line, "概览") {
		return true
	}
	if strings.Contains(line, "取样器") && !strings.Contains(line, "{") {
		return true
	}
	if line == "字段说明" || line == "描述" {
		return true
	}
	if strings.Contains(line, "内置函数") || strings.Contains(line, "响应断言") {
		return true
	}
	if strings.Contains(line, "场景引用") || strings.Contains(line, "JSON提取") {
		return true
	}
	if strings.Contains(line, "提取器") && len(line) < 30 {
		return true
	}
	return false
}

func safeChunkFile(title string, seq int) string {
	sum := sha256.Sum256([]byte(title + fmt.Sprint(seq)))
	return fmt.Sprintf("%03d_%s.md", seq, hex.EncodeToString(sum[:4]))
}

func safeTitle(line string) string {
	line = strings.TrimSpace(line)
	line = strings.ReplaceAll(line, "/", "-")
	if len(line) > 50 {
		line = line[:50]
	}
	return line
}

// WriteRuleChunks 写入 skills/distilled/nuwa-rules/*.md
func WriteRuleChunks(sections []Section, outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	// 必读摘要（每次 Agent 任务强制引用）
	summary := platformSummary()
	if err := os.WriteFile(filepath.Join(outDir, "00-PLATFORM-SUMMARY.md"), []byte(summary), 0o644); err != nil {
		return err
	}
	for i, sec := range sections {
		fname := safeChunkFile(sec.Title, i+1)
		path := filepath.Join(outDir, fname)
		body := "# " + sec.Title + "\n\n" + sec.Content + "\n"
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func platformSummary() string {
	return `# Nuwa 平台规则摘要（每次生成 JSON 前必读）

## 导入导出

- 导出/导入 JSON 顶层: ScenarioList, VariableGroupList, FileList
- 导入: 自动化测试 → 场景管理 → 导入场景
- 新建场景需新 UUID；覆盖导入时注意变量组 UUID

## 场景与步骤

- 步骤类型: http, sql, shell, if, for, 场景引用 等（以 1.md 为准）
- 并行模式用 DependencyUUID；串行模式依赖前一步
- 调试: 场景调试 → 任务总览 → 子任务报告

## HTTP 取样器

- IsPublicGateway: true（外部网关）
- Domain: "${Url}"；断言 RetCode eq 0 与 Action 响应名

## 实例内数据库取样器

- 团队 MySQL/PG 语料多为 Type=sql（文档有时写 mysql 取样器，以导出 JSON 为准）
- sql: TargetHost, CmdList, Proxy(SSH), Username/Password 变量

## 禁止

- 编造不存在的 Action/API
- JSON 里写真实密码
- 跳过 RetCode 断言

详细字段见本目录其他 nuwa-rules 片段（由 1.md 蒸馏）。
`
}
