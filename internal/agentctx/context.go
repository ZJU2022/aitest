package agentctx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"aitest/internal/product"
	"aitest/internal/rag"
)

// BuildScene 组装 Agent 任务（Prompt + Nuwa 规则 RAG + 产品 RAG + 需求）。
func BuildScene(prodID, requirementPath, sceneName, outJSON, templatePath string) (string, error) {
	reqBody, err := os.ReadFile(requirementPath)
	if err != nil {
		return "", err
	}
	return buildScene(prodID, string(reqBody), sceneName, outJSON, templatePath)
}

func buildScene(prodID, reqBody, sceneName, outJSON, templatePath string) (string, error) {
	if _, ok := product.ByID(prodID); !ok {
		return "", fmt.Errorf("未知产品 %q，可选: mysql, pgsql, sqlserver, mongo, proxy", prodID)
	}
	chunks, err := rag.Retrieve(prodID, reqBody, 10)
	if err != nil {
		return "", err
	}
	tpl, err := os.ReadFile(templatePath)
	if err != nil {
		return "", err
	}
	if outJSON == "" {
		outJSON = filepath.Join("output", prodID, safe(sceneName)+".json")
	}
	meta, _ := product.ByID(prodID)
	s := string(tpl)
	s = strings.ReplaceAll(s, "{{PRODUCT}}", prodID)
	s = strings.ReplaceAll(s, "{{PRODUCT_LABEL}}", meta.Label)
	s = strings.ReplaceAll(s, "{{SAMPLER_NOTE}}", meta.SamplerNote)
	s = strings.ReplaceAll(s, "{{SCENE_NAME}}", sceneName)
	s = strings.ReplaceAll(s, "{{OUTPUT_JSON}}", outJSON)
	s = strings.ReplaceAll(s, "{{REQUIREMENT_BODY}}", reqBody)
	s = strings.ReplaceAll(s, "{{RAG_CHUNKS}}", rag.FormatChunks(prodID, chunks))
	if prodID == "mysql" {
		if b, err := os.ReadFile(filepath.Join("skills/distilled", "mysql", "CORPUS-GUIDE.md")); err == nil {
			s += "\n\n## MySQL 语料指南（distill 归纳）\n\n" + string(b)
		}
	}
	return s, nil
}

func BuildRegress(prodID, requirementPath, templatePath string) (string, error) {
	reqBody, err := os.ReadFile(requirementPath)
	if err != nil {
		return "", err
	}
	tpl, err := os.ReadFile(templatePath)
	if err != nil {
		return "", err
	}
	s := string(tpl)
	s = strings.ReplaceAll(s, "{{REQUIREMENT_BODY}}", string(reqBody))
	s = strings.ReplaceAll(s, "{{PRODUCT}}", prodID)
	matrixPath := filepath.Join("skills/distilled", prodID, "matrix.md")
	if b, err := os.ReadFile(matrixPath); err == nil {
		s += "\n\n## 产品能力矩阵\n\n" + string(b)
	}
	if b, err := os.ReadFile("skills/distilled/nuwa-rules/00-PLATFORM-SUMMARY.md"); err == nil {
		s += "\n\n## Nuwa 平台规则摘要\n\n" + string(b)
	}
	return s, nil
}

func safe(name string) string {
	name = strings.TrimSpace(name)
	for _, c := range []string{" ", "/"} {
		name = strings.ReplaceAll(name, c, "_")
	}
	return name
}
