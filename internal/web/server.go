package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aitest/internal/product"
	"aitest/internal/runflow"
)

//go:embed static/*
var staticFS embed.FS

// Serve 启动内网 Web 控制台（需在 aitest 仓库根目录执行）。
func Serve(addr string) error {
	root, err := repoRoot()
	if err != nil {
		return err
	}
	if err := os.Chdir(root); err != nil {
		return err
	}
	ln, actual, err := listenTCP(addr)
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	sub, _ := fs.Sub(staticFS, "static")
	mux.Handle("/", staticHandler(root, sub))
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/products", handleProducts)
	mux.HandleFunc("/api/run", handleRun)
	mux.HandleFunc("/api/finish", handleFinish)
	mux.HandleFunc("/api/regress", handleRegress)
	mux.HandleFunc("/api/matrix", handleMatrix)
	mux.HandleFunc("/api/json-files", handleJSONFiles)
	mux.HandleFunc("/api/json-exists", handleJSONExists)

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 15 * time.Second,
		ReadTimeout:       20 * time.Minute,
		WriteTimeout:      20 * time.Minute,
	}
	fmt.Printf("dbassist 控制台: http://%s\n", actual)
	if actual != addr {
		fmt.Printf("（端口 %s 已被占用，已改用 %s）\n", addr, actual)
	}
	diskUI := filepath.Join(root, "internal", "web", "static", "index.html")
	if _, err := os.Stat(diskUI); err == nil {
		fmt.Println("静态页面: 从源码目录加载（改 HTML 后刷新浏览器即可）")
	} else {
		fmt.Println("静态页面: 使用编译时嵌入（改 HTML 后需重新 go build）")
	}
	fmt.Println("UDB AI测试助手 — 写需求 / 自动检查 JSON / 覆盖矩阵（写 JSON 请用 Cursor）")
	fmt.Printf("界面版本: %s\n", UIVersion)
	return srv.Serve(ln)
}

func listenTCP(preferred string) (net.Listener, string, error) {
	try := []string{preferred}
	if host, portStr, err := net.SplitHostPort(preferred); err == nil {
		if p, err := strconv.Atoi(portStr); err == nil {
			for i := 1; i <= 8; i++ {
				try = append(try, net.JoinHostPort(host, strconv.Itoa(p+i)))
			}
		}
	}
	try = append(try, "127.0.0.1:0")
	var last error
	for _, a := range try {
		ln, err := net.Listen("tcp", a)
		if err == nil {
			return ln, ln.Addr().String(), nil
		}
		last = err
	}
	return nil, "", fmt.Errorf("无法监听端口: %w", last)
}

func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for i := 0; i < 10; i++ {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			if _, err := os.Stat(filepath.Join(dir, "cmd", "dbassist")); err == nil {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("请在 aitest 仓库根目录执行 ./dbassist serve")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"ui":     UIVersion,
	})
}

func handleProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	type item struct {
		ID    string `json:"id"`
		Label string `json:"label"`
	}
	var list []item
	for _, p := range product.All {
		list = append(list, item{ID: p.ID, Label: p.Label})
	}
	writeJSON(w, http.StatusOK, map[string]any{"products": list})
}

// FinishRequest 单独校验（可选）。
type FinishRequest struct {
	JSONPath string `json:"jsonPath"`
}

// FinishResponse 校验结果。
type FinishResponse struct {
	OK       bool     `json:"ok"`
	Error    string   `json:"error,omitempty"`
	Messages []string `json:"messages"`
	JSONPath string   `json:"jsonPath"`
}

func handleFinish(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var req FinishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, FinishResponse{OK: false, Error: "请求格式错误"})
		return
	}
	req.JSONPath = strings.TrimSpace(req.JSONPath)
	if req.JSONPath == "" {
		writeJSON(w, http.StatusBadRequest, FinishResponse{OK: false, Error: "缺少 json 路径"})
		return
	}
	res, err := runflow.FinishCheck(req.JSONPath)
	out := FinishResponse{OK: res.OK, Messages: res.Messages, JSONPath: res.JSONPath}
	if err != nil {
		out.Error = err.Error()
	}
	writeJSON(w, http.StatusOK, out)
}
