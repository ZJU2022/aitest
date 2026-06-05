package distill

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"aitest/internal/dbdomain"
	"aitest/internal/export"
)

var nonSafeName = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

func writeProductRAG(product string, bundles map[string]*export.Bundle, scenes []dbdomain.SceneProfile) error {
	dir := filepath.Join(DistilledDir, product, "chunks")
	if err := resetProductChunks(dir); err != nil {
		return err
	}
	for _, p := range scenes {
		if !strings.HasPrefix(p.SourceFile, product+"/") && p.SourceFile != "" {
			// SourceFile from flatten uses product/filename
		}
		var b strings.Builder
		b.WriteString(fmt.Sprintf("# 场景: %s\n\n", p.Name))
		b.WriteString(fmt.Sprintf("- 产品: %s\n- UUID: %s\n- 来源: %s\n- 能力: %s\n\n",
			product, p.UUID, p.SourceFile, strings.Join(p.Features, "、")))
		b.WriteString("## API 流程\n\n")
		b.WriteString(strings.Join(p.UDBAPIs, " → "))
		b.WriteString("\n\n")
		for _, sql := range p.SQLSteps {
			b.WriteString(fmt.Sprintf("## SQL: %s\n\n", sql.StepName))
			for _, cmd := range sql.CmdList {
				b.WriteString("- " + cmd + "\n")
			}
		}
		if err := os.WriteFile(filepath.Join(dir, safeChunkName(p.Name)+".md"), []byte(b.String()), 0o644); err != nil {
			return err
		}
	}
	written := map[string]bool{}
	for file, bundle := range bundles {
		for _, sc := range bundle.ScenarioList {
			export.WalkSteps(sc.Stepper, func(_ int, s export.Step) bool {
				if export.StepType(s) != "http" {
					return true
				}
				key := export.HTTPProduct(s) + "|" + export.HTTPAction(s)
				if written[key] {
					return true
				}
				written[key] = true
				var body strings.Builder
				body.WriteString(fmt.Sprintf("# HTTP: %s\n\n", key))
				body.WriteString(fmt.Sprintf("产品: %s | 场景: %s (%s)\n\n", product, sc.Name, file))
				body.WriteString("```json\n")
				body.WriteString(stripStepJSON(s))
				body.WriteString("\n```\n")
				_ = os.WriteFile(filepath.Join(dir, safeChunkName(key)+".md"), []byte(body.String()), 0o644)
				return true
			})
		}
	}
	return nil
}

func writeProductMatrix(product string, report dbdomain.CoverageReport) error {
	var scenes []dbdomain.SceneProfile
	for _, s := range report.Scenes {
		if strings.HasPrefix(s.SourceFile, product+"/") {
			scenes = append(scenes, s)
		}
	}
	byFeat := map[string][]string{}
	for _, s := range scenes {
		for _, f := range s.Features {
			byFeat[f] = append(byFeat[f], s.Name)
		}
	}
	dir := filepath.Join(DistilledDir, product)
	_ = os.MkdirAll(dir, 0o755)
	body := fmt.Sprintf("# %s 能力覆盖矩阵\n\n", product) + dbdomain.FormatCoverageMatrix(byFeat)
	return os.WriteFile(filepath.Join(dir, "matrix.md"), []byte(body), 0o644)
}

func stripStepJSON(s export.Step) string {
	m := map[string]any{}
	for k, v := range s {
		if k == "UUID" || k == "ID" || k == "Children" || k == "DependencyUUID" {
			continue
		}
		m[k] = v
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	return string(b)
}

// resetProductChunks 删除旧 RAG 片段，避免语料删场景后 chunks 仍引用 data.json 等过期来源。
func resetProductChunks(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func safeChunkName(s string) string {
	sum := sha256.Sum256([]byte(s))
	hash := hex.EncodeToString(sum[:4])
	var b strings.Builder
	for _, r := range s {
		if r < 128 && ((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-') {
			b.WriteRune(r)
		}
	}
	head := nonSafeName.ReplaceAllString(b.String(), "_")
	if len(head) > 32 {
		head = head[:32]
	}
	if head == "" {
		head = "chunk"
	}
	return head + "_" + hash
}
