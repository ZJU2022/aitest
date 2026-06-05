package runflow

import (
	"os"
	"path/filepath"
	"strings"
)

// ListOutputJSON 列出 output/{product}/*.json。
func ListOutputJSON(product string) ([]string, error) {
	product = strings.TrimSpace(product)
	if product == "" {
		product = "mysql"
	}
	dir := filepath.Join("output", product)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	if files == nil {
		files = []string{}
	}
	return files, nil
}
