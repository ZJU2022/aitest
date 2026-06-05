package rag

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	NuwaRulesDir = "skills/distilled/nuwa-rules"
)

// Chunk 是 RAG 最小检索单元。
type Chunk struct {
	Source  string `json:"source"` // nuwa | product
	Product string `json:"product,omitempty"`
	ID      string `json:"id"`
	Path    string `json:"path"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

func loadDir(dir, source, product string) ([]Chunk, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []Chunk
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		out = append(out, Chunk{
			Source: source, Product: product,
			ID: e.Name(), Path: path, Title: e.Name(), Content: string(b),
		})
	}
	return out, nil
}

// Retrieve 检索 Nuwa 规则（必选） + 指定产品语料。
func Retrieve(product, query string, productTopK int) ([]Chunk, error) {
	if productTopK <= 0 {
		productTopK = 8
	}
	tokens := tokenize(query)

	var all []Chunk
	nuwa, err := loadDir(NuwaRulesDir, "nuwa", "")
	if err == nil {
		all = append(all, nuwa...)
	}
	prodDir := filepath.Join("skills/distilled", product, "chunks")
	if prod, err := loadDir(prodDir, "product", product); err == nil {
		all = append(all, prod...)
	}

	var nuwaScored, prodScored []scored
	for _, c := range all {
		s := scoreTokens(tokens, strings.ToLower(c.Title+" "+c.Content))
		if c.Source == "nuwa" {
			nuwaScored = append(nuwaScored, scored{c, s})
		} else {
			prodScored = append(prodScored, scored{c, s})
		}
	}
	sortScored(nuwaScored)
	sortScored(prodScored)

	var out []Chunk
	// 平台规则：摘要必带 + 再带匹配最高的 4 段
	for _, c := range nuwa {
		if c.ID == "00-PLATFORM-SUMMARY.md" {
			out = append(out, c)
			break
		}
	}
	for i, s := range nuwaScored {
		if i >= 4 {
			break
		}
		if s.c.ID == "00-PLATFORM-SUMMARY.md" {
			continue
		}
		if s.score > 0 || i < 2 {
			out = append(out, s.c)
		}
	}
	for i, s := range prodScored {
		if i >= productTopK {
			break
		}
		if s.score > 0 {
			out = append(out, s.c)
		}
	}
	// 若产品无命中，仍给 2 个产品 chunk
	if len(prodScored) > 0 && !hasProduct(out) {
		for i := 0; i < 2 && i < len(prodScored); i++ {
			out = append(out, prodScored[i].c)
		}
	}
	return out, nil
}

func hasProduct(chunks []Chunk) bool {
	for _, c := range chunks {
		if c.Source == "product" {
			return true
		}
	}
	return false
}

type scored struct {
	c     Chunk
	score int
}

func sortScored(list []scored) {
	sort.Slice(list, func(i, j int) bool { return list[i].score > list[j].score })
}

func tokenize(s string) []string {
	s = strings.ToLower(s)
	for _, sep := range []string{"，", "。", "、", " ", "\n", "\t", "-", "（", "）"} {
		s = strings.ReplaceAll(s, sep, " ")
	}
	var tokens []string
	for _, w := range strings.Fields(s) {
		if len([]rune(w)) >= 2 {
			tokens = append(tokens, w)
		}
	}
	return tokens
}

func scoreTokens(tokens []string, blob string) int {
	n := 0
	for _, t := range tokens {
		if strings.Contains(blob, t) {
			n++
		}
	}
	return n
}

func FormatChunks(product string, chunks []Chunk) string {
	var b strings.Builder
	b.WriteString("产品: " + product + "\n\n")
	for i, c := range chunks {
		b.WriteString("### [")
		b.WriteString(c.Source)
		b.WriteString("] ")
		b.WriteString(strings.TrimSuffix(c.ID, ".md"))
		b.WriteString("\n\n")
		b.WriteString(c.Content)
		if i < len(chunks)-1 {
			b.WriteString("\n\n---\n\n")
		}
	}
	return b.String()
}
