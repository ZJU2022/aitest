package web

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// UIVersion 控制台版本号（/api/health 可核对是否为新界面）。
const UIVersion = "udb-ai-test-assistant-autocheck"

func staticHandler(repoRoot string, embedSub fs.FS) http.Handler {
	embedFS := http.FileServer(http.FS(embedSub))
	diskDir := filepath.Join(repoRoot, "internal", "web", "static")
	diskOK := false
	if st, err := os.Stat(filepath.Join(diskDir, "index.html")); err == nil && !st.IsDir() {
		diskOK = true
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Pragma", "no-cache")

		if !diskOK {
			embedFS.ServeHTTP(w, r)
			return
		}

		urlPath := r.URL.Path
		if urlPath == "/" || urlPath == "" {
			urlPath = "/index.html"
		}
		clean := strings.TrimPrefix(filepath.Clean(urlPath), string(filepath.Separator))
		if clean == "." {
			clean = "index.html"
		}
		diskPath := filepath.Join(diskDir, clean)
		if info, err := os.Stat(diskPath); err == nil && !info.IsDir() {
			http.ServeFile(w, r, diskPath)
			return
		}
		embedFS.ServeHTTP(w, r)
	})
}
