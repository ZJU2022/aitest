package runflow

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"aitest/internal/dbdomain"
	"aitest/internal/export"
	"aitest/internal/product"
)

// MatrixRow 单行能力覆盖（场景名完整列表）。
type MatrixRow struct {
	Capability string   `json:"capability"`
	Count      int      `json:"count"`
	Scenes     []string `json:"scenes"`
}

// MatrixTable 单个产品的覆盖表。
type MatrixTable struct {
	Product     string      `json:"product"`
	Label       string      `json:"label"`
	Rows        []MatrixRow `json:"rows"`
	TotalScenes int         `json:"totalScenes"`
	Found       bool        `json:"found"`
}

// MatrixSection 单个产品的覆盖矩阵。
type MatrixSection struct {
	Product string `json:"product"`
	Label   string `json:"label"`
	Content string `json:"content"`
	Found   bool   `json:"found"`
}

// LoadMatrix 读取 skills/distilled/{product}/matrix.md。
func LoadMatrix(prod string) (MatrixSection, error) {
	if err := DistillIfNeeded(); err != nil {
		return MatrixSection{}, err
	}
	meta, ok := product.ByID(prod)
	if !ok {
		return MatrixSection{}, fmt.Errorf("未知产品 %q", prod)
	}
	path := filepath.Join("skills/distilled", prod, "matrix.md")
	b, err := os.ReadFile(path)
	sec := MatrixSection{Product: prod, Label: meta.Label, Found: err == nil}
	if err != nil {
		sec.Content = fmt.Sprintf("# %s: 暂无覆盖矩阵（请先蒸馏 data/）\n", prod)
		return sec, nil
	}
	sec.Content = string(b)
	return sec, nil
}

// LoadMatrixAll 全部产品矩阵。
func LoadMatrixAll() ([]MatrixSection, error) {
	if err := DistillIfNeeded(); err != nil {
		return nil, err
	}
	var out []MatrixSection
	for _, p := range product.All {
		sec, _ := LoadMatrix(p.ID)
		out = append(out, sec)
	}
	return out, nil
}

// FormatMatrixMarkdown 合并为页面展示用文本。
func FormatMatrixMarkdown(sections []MatrixSection) string {
	var b strings.Builder
	for _, s := range sections {
		b.WriteString("## ")
		b.WriteString(s.Product)
		if s.Label != "" {
			b.WriteString(" (")
			b.WriteString(s.Label)
			b.WriteString(")")
		}
		b.WriteString("\n\n")
		b.WriteString(strings.TrimSpace(s.Content))
		b.WriteString("\n\n")
	}
	return strings.TrimSpace(b.String())
}

// LoadMatrixTables 从 data/ 语料实时分析，返回完整场景列表（不截断）。
func LoadMatrixTables(prod string) ([]MatrixTable, error) {
	if err := DistillIfNeeded(); err != nil {
		return nil, err
	}
	byProduct, err := dbdomain.LoadAllProducts("data")
	if err != nil {
		return nil, err
	}
	var products []string
	if prod == "all" {
		for _, p := range product.All {
			products = append(products, p.ID)
		}
	} else {
		if _, ok := product.ByID(prod); !ok {
			return nil, fmt.Errorf("未知产品 %q", prod)
		}
		products = []string{prod}
	}
	var tables []MatrixTable
	for _, pid := range products {
		tables = append(tables, buildMatrixTable(pid, byProduct[pid]))
	}
	return tables, nil
}

func buildMatrixTable(pid string, files map[string]*export.Bundle) MatrixTable {
	meta, _ := product.ByID(pid)
	tbl := MatrixTable{Product: pid, Label: meta.Label, Found: len(files) > 0}
	if len(files) == 0 {
		return tbl
	}
	flat := dbdomain.Flatten(map[string]map[string]*export.Bundle{pid: files})
	report := dbdomain.AnalyzeBundles(flat)
	seen := map[string]bool{}
	for _, f := range dbdomain.Features {
		list := report.ByFeature[f.Name]
		if list == nil {
			list = []string{}
		}
		tbl.Rows = append(tbl.Rows, MatrixRow{
			Capability: f.Name,
			Count:      len(list),
			Scenes:     list,
		})
		for _, n := range list {
			seen[n] = true
		}
	}
	tbl.TotalScenes = len(seen)
	return tbl
}
