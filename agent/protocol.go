package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func extractProtocolArg(args []string) string {
	for _, a := range args {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(a)), "pathtree:") {
			return strings.TrimSpace(a)
		}
	}
	return ""
}

func parsePathtreePath(rawURL string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", fmt.Errorf("пустая ссылка pathtree://")
	}

	// pathtree://?path=... → http://local/?path=...
	normalized := strings.Replace(rawURL, "pathtree://", "http://local/", 1)
	if normalized == rawURL {
		normalized = strings.Replace(rawURL, "pathtree:", "http://local/", 1)
	}

	u, err := url.Parse(normalized)
	if err != nil {
		return "", fmt.Errorf("некорректная ссылка pathtree://: %w", err)
	}

	path := strings.TrimSpace(u.Query().Get("path"))
	if path == "" {
		return "", fmt.Errorf("в ссылке pathtree:// нет параметра path")
	}

	return normalizePath(path)
}

func agentBaseURL(cfg *Config) string {
	return "http://" + cfg.Bind + ":" + cfg.Port
}

func isAgentRunning(cfg *Config) bool {
	client := &http.Client{Timeout: 700 * time.Millisecond}
	resp, err := client.Get(agentBaseURL(cfg) + "/ping")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}

	var ping PingResponse
	if err := json.NewDecoder(resp.Body).Decode(&ping); err != nil {
		return false
	}
	return ping.OK
}

func requestOpenHTTP(cfg *Config, path string) error {
	client := &http.Client{Timeout: 5 * time.Second}
	u := agentBaseURL(cfg) + "/open?path=" + url.QueryEscape(path)
	resp, err := client.Get(u)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var out OpenResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return fmt.Errorf("ответ агента: %s", strings.TrimSpace(string(body)))
	}
	if !out.OK {
		if out.Err != "" {
			return fmt.Errorf(out.Err)
		}
		return fmt.Errorf("не удалось открыть путь")
	}
	return nil
}

func openAllowedPath(cfg *Config, rawPath string) error {
	path, err := isAllowedPath(cfg, rawPath)
	if err != nil {
		return err
	}
	return openInFileManager(path)
}
