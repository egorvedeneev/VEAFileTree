//go:build darwin

package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func pickRootFolder() (string, error) {
	script := `POSIX path of (choose folder with prompt "VEAPathTree — выберите корневую папку")`
	cmd := exec.Command("osascript", "-e", script)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("выбор папки отменён")
	}
	path := strings.TrimSpace(string(out))
	if path == "" {
		return "", fmt.Errorf("выбор папки отменён")
	}
	return path, nil
}
