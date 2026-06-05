package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"aitest/internal/agentctx"
	"aitest/internal/distill"
	"aitest/internal/product"
	"aitest/internal/runflow"
	"aitest/internal/web"
)

func main() {
	// 直接拖需求文件: ./dbassist requirements/xx.md
	if len(os.Args) >= 2 && strings.HasSuffix(os.Args[1], ".md") {
		runRun(append([]string{"-requirement", os.Args[1]}, os.Args[2:]...))
		return
	}
	if len(os.Args) < 2 {
		printHelp()
		return
	}
	switch os.Args[1] {
	case "help", "-h", "--help":
		printHelp()
	case "run", "new":
		runRun(os.Args[2:])
	case "finish", "done":
		runFinish(os.Args[2:])
	case "distill":
		runDistill()
	case "build":
		runBuild(os.Args[2:])
	case "regress":
		runRegress(os.Args[2:])
	case "matrix":
		runMatrix(os.Args[2:])
	case "validate":
		runValidate(os.Args[2:])
	case "serve", "ui", "web":
		runServe(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n\n", os.Args[1])
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Print(`UDB AI测试助手（dbassist）— UDB 拨测场景 · 写 JSON 请用 Cursor

【新建自动化】
  ./dbassist run requirements/我的需求.md
  → 复制终端里的话到 Cursor，@db-automation

【Agent 写好 json 后】
  ./dbassist finish output/mysql/xxx.json

【网页】UDB AI测试助手（写需求 / 检查 / 覆盖矩阵）
  ./dbassist serve

其他: distill | matrix | regress | validate | help

`)
}

func runRun(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	prod := fs.String("product", "", "产品，不填则从需求 md 里读")
	name := fs.String("name", "", "Nuwa 场景名，不填则从需求标题读")
	req := fs.String("requirement", "", "需求 md 路径")
	_ = fs.Parse(args)
	path := *req
	if path == "" && len(fs.Args()) > 0 {
		path = fs.Args()[0]
	}
	if path == "" {
		fatal(fmt.Errorf("用法: ./dbassist run requirements/xx.md"))
	}
	cfg, err := runflow.ParseRequirement(path, *name, *prod)
	if err != nil {
		fatal(err)
	}
	if err := runflow.BuildAgentTask(cfg); err != nil {
		fatal(err)
	}
	runflow.PrintSummary(cfg)
}

func runFinish(args []string) {
	if len(args) < 1 {
		fatal(fmt.Errorf("用法: ./dbassist finish output/mysql/场景.json"))
	}
	if err := runflow.Finish(args[0]); err != nil {
		fatal(err)
	}
}

func runDistill() {
	fmt.Println("蒸馏 1.md + data/* …")
	if err := distill.Run("data", "1.md"); err != nil {
		fatal(err)
	}
	fmt.Println("完成。")
}

func runBuild(args []string) {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	prod := fs.String("product", "mysql", "")
	name := fs.String("name", "", "")
	_ = fs.Parse(args)
	if *name == "" || len(fs.Args()) < 1 {
		fatal(fmt.Errorf("用法: ./dbassist build -name 场景名 requirements/xx.md"))
	}
	cfg, err := runflow.ParseRequirement(fs.Args()[0], *name, *prod)
	if err != nil {
		fatal(err)
	}
	if err := runflow.BuildAgentTask(cfg); err != nil {
		fatal(err)
	}
	runflow.PrintSummary(cfg)
}

func runRegress(args []string) {
	fs := flag.NewFlagSet("regress", flag.ExitOnError)
	prod := fs.String("product", "", "")
	_ = fs.Parse(args)
	if len(fs.Args()) < 1 {
		fatal(fmt.Errorf("用法: ./dbassist regress requirements/发版.md"))
	}
	_ = runflow.DistillIfNeeded()
	p := *prod
	if p == "" {
		cfg, _ := runflow.ParseRequirement(fs.Args()[0], "", "")
		p = cfg.Product
	}
	body, err := agentctx.BuildRegress(p, fs.Args()[0], "prompts/regress-from-requirement.md")
	if err != nil {
		fatal(err)
	}
	out := filepath.Join("output", p, "regress.agent.md")
	cursor := filepath.Join("output", p, "regress.cursor.txt")
	_ = os.MkdirAll(filepath.Dir(out), 0o755)
	_ = os.WriteFile(out, []byte(body), 0o644)
	msg := fmt.Sprintf("@db-automation 请阅读 %s 和 skills/distilled/%s/matrix.md ，根据发版需求列出应回归的 Nuwa 场景名清单。", out, p)
	_ = os.WriteFile(cursor, []byte(msg), 0o644)
	fmt.Println("回归任务:", out)
	fmt.Println("Cursor 复制:", cursor)
	fmt.Println(msg)
}

func runMatrix(args []string) {
	fs := flag.NewFlagSet("matrix", flag.ExitOnError)
	prod := fs.String("product", "all", "")
	_ = fs.Parse(args)
	_ = runflow.DistillIfNeeded()
	if *prod == "all" {
		for _, p := range product.All {
			printMatrix(p.ID)
		}
		return
	}
	printMatrix(*prod)
}

func printMatrix(prod string) {
	path := filepath.Join("skills/distilled", prod, "matrix.md")
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("# %s: 无数据\n\n", prod)
		return
	}
	fmt.Printf("## %s\n\n", prod)
	fmt.Print(string(b))
}

func runValidate(args []string) {
	if len(args) < 1 {
		fatal(fmt.Errorf("用法: validate json路径"))
	}
	if err := runflow.Finish(args[0]); err != nil {
		fatal(err)
	}
}

func runServe(args []string) {
	addr := "127.0.0.1:8787"
	if len(args) > 0 {
		addr = args[0]
	}
	if err := web.Serve(addr); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "出错了: %v\n", err)
	os.Exit(1)
}
