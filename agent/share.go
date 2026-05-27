package main

import (
	"net/http"
	"net/url"
	"runtime"
)

type ShareResponse struct {
	OK       bool   `json:"ok"`
	Path     string `json:"path"`
	URL      string `json:"url"`
	Platform string `json:"platform"`
	Err      string `json:"error,omitempty"`
}

func handleShare(cfg *Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		path, err := isAllowedPath(cfg, r.URL.Query().Get("path"))
		if err != nil {
			writeJSON(w, ShareResponse{OK: false, Err: err.Error()})
			return
		}

		sharePath := formatSharePath(path)
		writeJSON(w, ShareResponse{
			OK:       true,
			Path:     sharePath,
			URL:      "pathtree://?path=" + url.QueryEscape(sharePath),
			Platform: runtime.GOOS,
		})
	}
}
