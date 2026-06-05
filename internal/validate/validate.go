package validate

import (
	"fmt"
	"regexp"
	"strings"

	"aitest/internal/export"
	"aitest/internal/testsecrets"
)

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Issue struct {
	Path    string
	Message string
}

func Bundle(b *export.Bundle) []Issue {
	var issues []Issue
	if len(b.ScenarioList) == 0 {
		issues = append(issues, Issue{"ScenarioList", "empty"})
	}
	for i, sc := range b.ScenarioList {
		prefix := fmt.Sprintf("ScenarioList[%d]", i)
		if sc.UUID == "" {
			issues = append(issues, Issue{prefix + ".UUID", "missing"})
		} else if !uuidRe.MatchString(strings.ToLower(sc.UUID)) {
			issues = append(issues, Issue{prefix + ".UUID", "invalid format"})
		}
		if sc.Name == "" {
			issues = append(issues, Issue{prefix + ".Name", "missing"})
		}
		export.WalkSteps(sc.Stepper, func(depth int, s export.Step) bool {
			st := export.StepType(s)
			sp := fmt.Sprintf("%s.Stepper[%s]", prefix, export.StepName(s))
			if u, _ := s["UUID"].(string); u != "" && !uuidRe.MatchString(strings.ToLower(u)) {
				issues = append(issues, Issue{sp + ".UUID", "invalid"})
			}
			switch st {
			case "http":
				if export.HTTPAction(s) == "" {
					issues = append(issues, Issue{sp, "http step missing ApiName/Action"})
				}
				if d, _ := s["Domain"].(string); d == "" {
					issues = append(issues, Issue{sp, "http step missing Domain"})
				}
			case "sql":
				if _, ok := s["TargetHost"]; !ok {
					issues = append(issues, Issue{sp, "sql step missing TargetHost"})
				}
				if _, ok := s["CmdList"]; !ok {
					issues = append(issues, Issue{sp, "sql step missing CmdList"})
				}
			case "for":
				if _, ok := s["ArrayExpression"]; !ok {
					issues = append(issues, Issue{sp, "for step missing ArrayExpression"})
				}
			case "if":
				if _, ok := s["Condition"]; !ok {
					issues = append(issues, Issue{sp, "if step missing Condition"})
				}
			}
			return true
		})
	}
	for _, msg := range testsecrets.ValidateBundle(b) {
		issues = append(issues, Issue{"VariableGroupList", msg})
	}
	return issues
}
