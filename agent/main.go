package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

type FileNode struct {
	Name     string      `json:"name"`
	Path     string      `json:"path"`
	Type     string      `json:"type"`
	Children []*FileNode `json:"children,omitempty"`
}

type ScanResponse struct {
	OK   bool      `json:"ok"`
	Tree *FileNode `json:"tree,omitempty"`
	Err  string    `json:"error,omitempty"`
}

type OpenResponse struct {
	OK  bool   `json:"ok"`
	Err string `json:"error,omitempty"`
}

type PingResponse struct {
	OK       bool   `json:"ok"`
	Agent    string `json:"agent"`
	Version  string `json:"version"`
	Platform string `json:"platform"`
	Root     string `json:"root,omitempty"`
}

func scanDir(root string, depth, maxDepth int) (*FileNode, error) {
	info, err := os.Lstat(root)
	if err != nil {
		return nil, err
	}

	node := &FileNode{
		Name: info.Name(),
		Path: root,
		Type: "file",
	}

	if info.IsDir() {
		node.Type = "folder"
		if depth < maxDepth {
			entries, err := os.ReadDir(root)
			if err != nil {
				return node, nil
			}
			for _, entry := range entries {
				childPath := filepath.Join(root, entry.Name())
				child, err := scanDir(childPath, depth+1, maxDepth)
				if err != nil {
					continue
				}
				node.Children = append(node.Children, child)
			}
		}
	}

	return node, nil
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(v)
}

func handleScan(cfg *Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		path, err := isAllowedPath(cfg, r.URL.Query().Get("path"))
		if err != nil {
			writeJSON(w, ScanResponse{OK: false, Err: err.Error()})
			return
		}

		maxDepth := 6
		if d := r.URL.Query().Get("depth"); d != "" {
			fmt.Sscanf(d, "%d", &maxDepth)
			if maxDepth > 10 {
				maxDepth = 10
			}
		}

		tree, err := scanDir(path, 0, maxDepth)
		if err != nil {
			writeJSON(w, ScanResponse{OK: false, Err: err.Error()})
			return
		}

		writeJSON(w, ScanResponse{OK: true, Tree: tree})
	}
}

func handleOpen(cfg *Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		path, err := isAllowedPath(cfg, r.URL.Query().Get("path"))
		if err != nil {
			writeJSON(w, OpenResponse{OK: false, Err: err.Error()})
			return
		}

		if err := openInFileManager(path); err != nil {
			writeJSON(w, OpenResponse{OK: false, Err: err.Error()})
			return
		}

		writeJSON(w, OpenResponse{OK: true})
	}
}

func handlePing(cfg *Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, PingResponse{
			OK:       true,
			Agent:    agentName,
			Version:  agentVersion,
			Platform: runtime.GOOS,
			Root:     cfg.Root,
		})
	}
}

func main() {
	cfg, src, forcePick, noPick, err := loadConfig()
	if err != nil {
		log.Fatalf("Конфигурация: %v", err)
	}

	if err := resolveRoot(cfg, src, forcePick, noPick); err != nil {
		log.Fatalf("Root: %v", err)
	}

	addr := cfg.Bind + ":" + cfg.Port
	mux := http.NewServeMux()
	mux.HandleFunc("/scan", handleScan(cfg))
	mux.HandleFunc("/open", handleOpen(cfg))
	mux.HandleFunc("/share", handleShare(cfg))
	mux.HandleFunc("/ping", handlePing(cfg))

	log.Printf("%s Agent %s (%s) запущен на %s", agentName, agentVersion, runtime.GOOS, addr)
	log.Printf("Root: %s", cfg.Root)
	log.Printf("  GET http://%s/ping", addr)
	log.Printf("  GET http://%s/scan?path=...", addr)
	log.Printf("  GET http://%s/open?path=...", addr)
	log.Printf("  GET http://%s/share?path=...", addr)
	log.Printf("Режим READ-ONLY")

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Ошибка запуска: %v", err)
	}
}
