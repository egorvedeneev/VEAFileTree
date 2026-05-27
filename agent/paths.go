package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

func normalizePath(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", fmt.Errorf("пустой путь")
	}

	if runtime.GOOS == "windows" {
		p = strings.ReplaceAll(p, "/", `\`)
	}

	cleaned := filepath.Clean(p)
	if strings.Contains(cleaned, "..") {
		return "", fmt.Errorf("path traversal запрещён")
	}
	return cleaned, nil
}

func isAllowedPath(cfg *Config, raw string) (string, error) {
	path, err := normalizePath(raw)
	if err != nil {
		return "", err
	}

	if cfg.Root == "" {
		return path, nil
	}

	if !isUnderRoot(path, cfg.Root) {
		return "", fmt.Errorf("путь вне разрешённого root: %s", cfg.Root)
	}

	return path, nil
}

func isUnderRoot(requested, root string) bool {
	req := requested
	rt := root

	if runtime.GOOS == "windows" {
		req = strings.ToLower(req)
		rt = strings.ToLower(rt)
	}

	if req == rt {
		return true
	}

	rel, err := filepath.Rel(rt, req)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func formatSharePath(path string) string {
	if runtime.GOOS == "windows" {
		p := strings.ReplaceAll(path, "/", `\`)
		if strings.HasPrefix(p, `\`) && !strings.HasPrefix(p, `\\`) {
			p = `\` + p
		}
		return filepath.Clean(p)
	}
	return filepath.ToSlash(filepath.Clean(path))
}
