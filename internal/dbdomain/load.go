package dbdomain

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"aitest/internal/export"
	"aitest/internal/product"
)

// LoadGoldenDir loads all Nuwa export JSON in one directory (non-recursive).
func LoadGoldenDir(dir string) (map[string]*export.Bundle, error) {
	return loadJSONDir(dir, "")
}

// LoadAllProducts loads data/<product>/*.json for every known product.
func LoadAllProducts(dataRoot string) (map[string]map[string]*export.Bundle, error) {
	out := map[string]map[string]*export.Bundle{}
	for _, p := range product.All {
		dir := filepath.Join(dataRoot, p.ID)
		m, err := loadJSONDir(dir, p.ID+"/")
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		if len(m) > 0 {
			out[p.ID] = m
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("data/ 下未找到任何产品 JSON，目录示例: data/mysql/*.json")
	}
	return out, nil
}

func loadJSONDir(dir, keyPrefix string) (map[string]*export.Bundle, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := map[string]*export.Bundle{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		b, err := export.LoadBundle(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if len(b.ScenarioList) == 0 {
			continue
		}
		out[keyPrefix+e.Name()] = b
	}
	return out, nil
}

// Flatten 合并多产品 bundle 为单一 map（key 带产品前缀）。
func Flatten(byProduct map[string]map[string]*export.Bundle) map[string]*export.Bundle {
	flat := map[string]*export.Bundle{}
	for prod, files := range byProduct {
		for k, b := range files {
			flat[prod+"/"+k] = b
		}
	}
	return flat
}
