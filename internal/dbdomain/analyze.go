package dbdomain

import (
	"fmt"
	"sort"
	"strings"

	"aitest/internal/export"
)

type SceneProfile struct {
	UUID       string
	Name       string
	SourceFile string
	Priority   string
	Features   []string
	UDBAPIs    []string
	SQLSteps   []SQLStepSummary
	Variables  []string
}

type SQLStepSummary struct {
	StepName string
	CmdList  []string
}

type CoverageReport struct {
	Scenes   []SceneProfile
	ByFeature map[string][]string // feature name -> scene names
	Gaps     []string
}

func AnalyzeBundles(bundles map[string]*export.Bundle) CoverageReport {
	var scenes []SceneProfile
	byFeat := map[string][]string{}

	for file, bundle := range bundles {
		for _, sc := range bundle.ScenarioList {
			p := profileScene(file, sc)
			scenes = append(scenes, p)
			for _, f := range p.Features {
				byFeat[f] = append(byFeat[f], p.Name)
			}
		}
	}
	sort.Slice(scenes, func(i, j int) bool { return scenes[i].Name < scenes[j].Name })

	for k := range byFeat {
		byFeat[k] = uniqueSorted(byFeat[k])
	}

	return CoverageReport{
		Scenes:    scenes,
		ByFeature: byFeat,
		Gaps:      suggestGaps(byFeat),
	}
}

func profileScene(file string, sc export.Scenario) SceneProfile {
	p := SceneProfile{
		UUID: sc.UUID, Name: sc.Name, SourceFile: file, Priority: sc.Priority,
	}
	var blob strings.Builder
	blob.WriteString(sc.Name)
	var apis []string
	export.WalkSteps(sc.Stepper, func(_ int, s export.Step) bool {
		blob.WriteString(" ")
		blob.WriteString(export.StepName(s))
		switch export.StepType(s) {
		case "http":
			a := export.HTTPAction(s)
			if a != "" {
				apis = append(apis, a)
				blob.WriteString(" ")
				blob.WriteString(a)
			}
		case "sql":
			var cmds []string
			if cl, ok := s["CmdList"].([]any); ok {
				for _, c := range cl {
					if str, ok := c.(string); ok {
						cmds = append(cmds, str)
						blob.WriteString(" ")
						blob.WriteString(str)
					}
				}
			}
			p.SQLSteps = append(p.SQLSteps, SQLStepSummary{
				StepName: export.StepName(s), CmdList: cmds,
			})
		}
		return true
	})
	p.UDBAPIs = uniqueSorted(apis)
	text := blob.String()
	for _, f := range Features {
		if matchesFeature(text, p.UDBAPIs, f) {
			p.Features = append(p.Features, f.Name)
		}
	}
	return p
}

func matchesFeature(blob string, apis []string, f Feature) bool {
	for _, k := range f.Keywords {
		if strings.Contains(blob, k) {
			return true
		}
	}
	for _, api := range f.APIs {
		for _, a := range apis {
			if a == api || strings.Contains(a, api) {
				return true
			}
		}
	}
	return false
}

func suggestGaps(byFeat map[string][]string) []string {
	// 数据库产品线常见必测项；语料中完全没有覆盖的标为缺口
	must := []string{"备份/恢复", "日志/日志包", "实例内 SQL 校验", "从库/HA", "升降级/规格/磁盘"}
	var gaps []string
	for _, m := range must {
		if len(byFeat[m]) == 0 {
			gaps = append(gaps, fmt.Sprintf("当前语料中未发现覆盖「%s」的场景，发版涉及该能力时需补自动化或手工用例", m))
		}
	}
	return gaps
}

func FindScenesForTopic(report CoverageReport, topic string) []SceneProfile {
	topic = strings.ToLower(topic)
	var out []SceneProfile
	for _, s := range report.Scenes {
		for _, f := range s.Features {
			if strings.Contains(strings.ToLower(f), topic) || strings.Contains(strings.ToLower(s.Name), topic) {
				out = append(out, s)
				break
			}
		}
		for _, api := range s.UDBAPIs {
			if strings.Contains(strings.ToLower(api), topic) {
				out = append(out, s)
				break
			}
		}
	}
	return out
}

func FormatCatalog(scenes []SceneProfile) string {
	var b strings.Builder
	for _, s := range scenes {
		b.WriteString(fmt.Sprintf("## %s\n", s.Name))
		b.WriteString(fmt.Sprintf("- 来源: %s | 优先级: %s | UUID: %s\n", s.SourceFile, s.Priority, s.UUID))
		if len(s.Features) > 0 {
			b.WriteString(fmt.Sprintf("- 覆盖能力: %s\n", strings.Join(s.Features, "、")))
		}
		if len(s.UDBAPIs) > 0 {
			b.WriteString(fmt.Sprintf("- 涉及 UDB API (%d): %s\n", len(s.UDBAPIs), strings.Join(limitSlice(s.UDBAPIs, 12), ", ")))
			if len(s.UDBAPIs) > 12 {
				b.WriteString(fmt.Sprintf("  - … 另有 %d 个\n", len(s.UDBAPIs)-12))
			}
		}
		for _, sql := range s.SQLSteps {
			b.WriteString(fmt.Sprintf("- SQL 步骤「%s」: %s\n", sql.StepName, strings.Join(sql.CmdList, " | ")))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func FormatCoverageMatrix(byFeat map[string][]string) string {
	var feats []string
	for _, f := range Features {
		feats = append(feats, f.Name)
	}
	var b strings.Builder
	b.WriteString("| 数据库能力 | 已有场景数 | 场景名 |\n|-----------|------------|--------|\n")
	for _, name := range feats {
		list := byFeat[name]
		names := strings.Join(limitSlice(list, 5), "；")
		if len(list) > 5 {
			names += fmt.Sprintf(" …共%d个", len(list))
		}
		if names == "" {
			names = "—"
		}
		b.WriteString(fmt.Sprintf("| %s | %d | %s |\n", name, len(list), names))
	}
	return b.String()
}

func BuildSQLStep(recipeID string) (export.Step, error) {
	for _, r := range SQLRecipes {
		if r.ID == recipeID || strings.Contains(r.Name, recipeID) {
			return export.Step{
				"Name":           r.Name,
				"Type":           "sql",
				"Timeout":        10,
				"RetryTime":      0,
				"IntervalTime":   0,
				"DelayTime":      0,
				"Recycle":        false,
				"Banned":         false,
				"Port":           "3306",
				"TargetHost":     "${VirtualIP}",
				"Username":       "${AdminUser}",
				"Password":       "${AdminPassword}",
				"Proxy": map[string]any{
					"Addr":       "${UhostEIP}:22",
					"Username":   "${Username}",
					"Password":   "${Passwd}",
					"PrivateRsa": "",
				},
				"CmdList": toAnySlice(r.CmdList),
			}, nil
		}
	}
	ids := make([]string, len(SQLRecipes))
	for i, r := range SQLRecipes {
		ids[i] = r.ID + "(" + r.Name + ")"
	}
	return nil, fmt.Errorf("未知校验类型 %q，可选: %s", recipeID, strings.Join(ids, ", "))
}

func FormatGapForRelease(topic string, report CoverageReport) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# 发版影响分析：%s\n\n", topic))
	matched := FindScenesForTopic(report, topic)
	if len(matched) == 0 {
		b.WriteString("## 结论\n\n")
		b.WriteString("**语料里没有明显覆盖该改动的自动化场景。**\n\n")
		b.WriteString("建议：\n")
		b.WriteString("1. 在 Nuwa **复制** 最接近的场景（如「基础01」或同类拨测）\n")
		b.WriteString("2. 用 `./dbassist build -name \"新场景\" \"...\"` 生成导入包，或复制最接近场景后手改\n")
		b.WriteString("3. 在测试用例系统记录手工补测范围\n")
		return b.String()
	}
	b.WriteString("## 建议优先回归的 Nuwa 场景\n\n")
	for _, s := range matched {
		b.WriteString(fmt.Sprintf("- **%s**（%s）\n", s.Name, s.SourceFile))
		b.WriteString(fmt.Sprintf("  - 能力标签: %s\n", strings.Join(s.Features, "、")))
		if len(s.UDBAPIs) > 0 {
			b.WriteString(fmt.Sprintf("  - 相关 API: %s\n", strings.Join(limitSlice(s.UDBAPIs, 8), ", ")))
		}
	}
	b.WriteString("\n## 复制后建议增加的实例内检查\n\n")
	b.WriteString("```bash\n./dbassist sql crud_db\n./dbassist sql version\n```\n")
	b.WriteString("将终端输出的 JSON **粘贴为 Nuwa 新步骤**（类型选 sql）。\n")
	return b.String()
}

func uniqueSorted(in []string) []string {
	m := map[string]bool{}
	for _, s := range in {
		if s != "" {
			m[s] = true
		}
	}
	out := make([]string, 0, len(m))
	for s := range m {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func limitSlice(in []string, n int) []string {
	if len(in) <= n {
		return in
	}
	return in[:n]
}

func toAnySlice(ss []string) []any {
	o := make([]any, len(ss))
	for i, s := range ss {
		o[i] = s
	}
	return o
}
