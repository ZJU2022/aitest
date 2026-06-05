package dbdomain

import (
	"fmt"
	"strings"
)

type OverlapPair struct {
	A, B       string
	Similarity float64
	SharedAPIs []string
}

func FindOverlaps(scenes []SceneProfile, threshold float64) []OverlapPair {
	var pairs []OverlapPair
	for i := 0; i < len(scenes); i++ {
		for j := i + 1; j < len(scenes); j++ {
			sim, shared := apiSimilarity(scenes[i].UDBAPIs, scenes[j].UDBAPIs)
			if sim >= threshold {
				pairs = append(pairs, OverlapPair{
					A: scenes[i].Name, B: scenes[j].Name,
					Similarity: sim, SharedAPIs: shared,
				})
			}
		}
	}
	return pairs
}

func apiSimilarity(a, b []string) (float64, []string) {
	if len(a) == 0 || len(b) == 0 {
		return 0, nil
	}
	ma := map[string]bool{}
	for _, x := range a {
		ma[x] = true
	}
	var shared []string
	for _, x := range b {
		if ma[x] {
			shared = append(shared, x)
		}
	}
	denom := len(a)
	if len(b) > denom {
		denom = len(b)
	}
	return float64(len(shared)) / float64(denom), shared
}

func FormatOverlaps(pairs []OverlapPair) string {
	if len(pairs) == 0 {
		return "未发现 API 高度重复的场景对（阈值 0.6）。\n"
	}
	var b strings.Builder
	b.WriteString("以下场景对在 **UDB API 调用** 上高度相似，维护时可考虑合并或抽公共子场景：\n\n")
	for _, p := range pairs {
		b.WriteString(fmt.Sprintf("- **%s** ↔ **%s**（相似度 %.0f%%）\n", p.A, p.B, p.Similarity*100))
		b.WriteString(fmt.Sprintf("  共有 API: %s\n", strings.Join(limitSlice(p.SharedAPIs, 10), ", ")))
	}
	return b.String()
}
