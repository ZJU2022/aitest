package distill

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"aitest/internal/dbdomain"
	"aitest/internal/export"
	"aitest/internal/nuwa"
	"aitest/internal/product"
)

const (
	SkillDir       = "skills/db-automation"
	SkillDirCursor = ".cursor/skills/db-automation"
	DistilledDir   = "skills/distilled"
	NuwaRulesDir   = DistilledDir + "/nuwa-rules"
)

// Run 蒸馏 1.md（Nuwa 规则） + data/<产品>/*.json（产品语料）。
func Run(dataRoot, rulesPath string) error {
	if rulesPath == "" {
		rulesPath = nuwa.RulesSource
	}
	if err := distillNuwaRules(rulesPath); err != nil {
		fmt.Fprintf(os.Stderr, "警告: Nuwa规则蒸馏失败（请保存 1.md）: %v\n", err)
	}
	byProduct, err := dbdomain.LoadAllProducts(dataRoot)
	if err != nil {
		return err
	}
	var allScenes []dbdomain.SceneProfile
	for _, p := range product.All {
		files, ok := byProduct[p.ID]
		if !ok {
			continue
		}
		flat := dbdomain.Flatten(map[string]map[string]*export.Bundle{p.ID: files})
		report := dbdomain.AnalyzeBundles(flat)
		if err := writeProductRAG(p.ID, flat, report.Scenes); err != nil {
			return err
		}
		if err := writeProductMatrix(p.ID, report); err != nil {
			return err
		}
		allScenes = append(allScenes, report.Scenes...)
	}
	if err := os.MkdirAll(DistilledDir, 0o755); err != nil {
		return err
	}
	sort.Slice(allScenes, func(i, j int) bool { return allScenes[i].Name < allScenes[j].Name })
	idx, _ := json.MarshalIndent(map[string]any{
		"products": productIDs(byProduct),
		"scenes":   allScenes,
	}, "", "  ")
	_ = os.WriteFile(filepath.Join(DistilledDir, "index.json"), idx, 0o644)
	return writeSkillDocs(byProduct, allScenes)
}

func distillNuwaRules(path string) error {
	resolved, err := nuwa.ResolveRulesPath(path)
	if err != nil {
		return err
	}
	fmt.Println("  Nuwa规则源:", resolved)
	sections, err := nuwa.SplitRulesDoc(resolved)
	if err != nil {
		return err
	}
	fmt.Printf("  Nuwa规则块: %d 段\n", len(sections))
	return nuwa.WriteRuleChunks(sections, NuwaRulesDir)
}

func productIDs(byProduct map[string]map[string]*export.Bundle) []string {
	var ids []string
	for id := range byProduct {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func writeSkillDocs(byProduct map[string]map[string]*export.Bundle, scenes []dbdomain.SceneProfile) error {
	body := skillMD(byProduct)
	files := map[string]string{
		"SKILL.md":      body,
		"nuwa-rules.md": "每次任务必须先读 skills/distilled/nuwa-rules/00-PLATFORM-SUMMARY.md，再读需求与产品 RAG。\n",
		"products.md":   productsMD(byProduct),
	}
	dirs := []string{SkillDir, SkillDirCursor}
	for _, dir := range dirs {
		_ = os.MkdirAll(dir, 0o755)
		for name, content := range files {
			_ = os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
		}
	}
	return nil
}

func productsMD(byProduct map[string]map[string]*export.Bundle) string {
	var s string
	s = "# 产品语料目录\n\n"
	for _, p := range product.All {
		n := 0
		if files, ok := byProduct[p.ID]; ok {
			for _, b := range files {
				n += len(b.ScenarioList)
			}
		}
		s += fmt.Sprintf("- **%s** (%s): data/%s/ , 场景约 %d 个\n", p.ID, p.Label, p.ID, n)
		s += fmt.Sprintf("  - RAG: skills/distilled/%s/chunks/\n", p.ID)
		s += fmt.Sprintf("  - 矩阵: skills/distilled/%s/matrix.md\n\n", p.ID)
	}
	return s
}

func skillMD(byProduct map[string]map[string]*export.Bundle) string {
	prods := productIDs(byProduct)
	return fmt.Sprintf(`---
name: db-automation
description: >-
  Writes Nuwa import JSON for UCloud database products (MySQL, PostgreSQL,
  SQL Server, MongoDB, Proxy). Uses distilled Nuwa rules from 1.md and per-product
  RAG under data/. Use for dbassist build, requirement docs, Nuwa automation.
---

# 数据库 Nuwa 自动化（Agent + RAG + Skill + Prompt）

## 每次任务顺序（必须）

1. **Nuwa 平台规则**：skills/distilled/nuwa-rules/00-PLATFORM-SUMMARY.md
2. **MySQL 语料指南**（product=mysql）：skills/distilled/mysql/CORPUS-GUIDE.md + matrix.md
3. **需求文档**：requirements/*.md
4. **检索 RAG**：skills/distilled/<product>/chunks/
5. **新写** JSON（禁止整包克隆旧 UUID）→ ./dbassist finish

## 产品

当前语料: %v（data/<产品>/*.json 更新后请 ./dbassist distill）

用户执行:

  ./dbassist build -product mysql -name 场景名 requirements/xx.md

## Go 工具不调用大模型

- distill: 1.md → nuwa-rules; data/<产品> → chunks + CORPUS-GUIDE（mysql）+ matrix
- build: 组装 .agent.md
- Agent: 写出 output/*.json

## MySQL 硬约束

config/nuwa-test-secrets.json、nuwa-mysql-preflight-steps.json、nuwa-mysql-variable-groups.json；场景 Variable + 双变量组；详见 CORPUS-GUIDE.md 与 nuwa-rules 摘要。
`, prods)
}
