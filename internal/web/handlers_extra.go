package web

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"aitest/internal/runflow"
)

type runBody struct {
	Product         string `json:"product"`
	SceneName       string `json:"sceneName"`
	RequirementBody string `json:"requirementBody"`
}

type regressBody struct {
	Product         string    `json:"product"`
	Title           string    `json:"title"`
	RequirementBody string    `json:"requirementBody"`
	UseLLM          bool      `json:"useLLM"`
	LLM             LLMConfig `json:"llm"`
}

func handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var req runBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, RunOnlyResponse{OK: false, Error: "请求格式错误"})
		return
	}
	task, err := runflow.RunTask(req.Product, req.SceneName, req.RequirementBody)
	if err != nil {
		writeJSON(w, http.StatusOK, RunOnlyResponse{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, RunOnlyResponse{OK: true, Task: task})
}

func handleRegress(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var req regressBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "请求格式错误"})
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "发版回归"
	}
	if req.UseLLM {
		if strings.TrimSpace(req.LLM.APIKey) == "" {
			writeJSON(w, http.StatusOK, RegressAIResponse{OK: false, Error: "请填写 API Key"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), DefaultGenerateTimeout)
		defer cancel()
		res, _ := RegressWithLLM(ctx, req.Product, title, req.RequirementBody, req.LLM)
		writeJSON(w, http.StatusOK, res)
		return
	}
	task, err := runflow.BuildRegressTask(req.Product, title, req.RequirementBody)
	if err != nil {
		writeJSON(w, http.StatusOK, RegressAIResponse{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, RegressAIResponse{
		OK: true, Task: task,
		Report: "已生成回归任务单。若要用大模型列出场景清单，请勾选「用大模型分析」并填写 API Key。\n\n可复制到 Cursor：\n" + task.CursorText,
	})
}

func handleMatrix(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	prod := r.URL.Query().Get("product")
	if prod == "" {
		prod = "mysql"
	}
	tables, err := runflow.LoadMatrixTables(prod)
	if err != nil {
		writeJSON(w, http.StatusOK, MatrixResponse{OK: false, Error: err.Error(), Product: prod})
		return
	}
	writeJSON(w, http.StatusOK, MatrixResponse{
		OK: true, Product: prod, Tables: tables,
	})
}

func handleJSONFiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	prod := r.URL.Query().Get("product")
	if prod == "" {
		prod = "mysql"
	}
	files, err := runflow.ListOutputJSON(prod)
	if err != nil {
		writeJSON(w, http.StatusOK, JSONFilesResponse{Product: prod, Files: []string{}})
		return
	}
	writeJSON(w, http.StatusOK, JSONFilesResponse{Product: prod, Files: files})
}

func handleJSONExists(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	path := strings.TrimSpace(r.URL.Query().Get("path"))
	if path == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"exists": false, "error": "缺少 path"})
		return
	}
	_, err := os.Stat(path)
	writeJSON(w, http.StatusOK, map[string]any{"exists": err == nil, "path": path})
}
