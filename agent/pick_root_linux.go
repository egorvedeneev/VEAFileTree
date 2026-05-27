//go:build linux

package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func pickRootFolder() (string, error) {
	pickers := []struct {
		cmd  string
		args []string
	}{
		{"zenity", []string{"--file-selection", "--directory", "--title=VEAPathTree — выберите корневую папку"}},
		{"kdialog", []string{"--getexistingdirectory", ".", "VEAPathTree — выберите корневую папку"}},
		{"yad", []string{"--file", "--directory", "--title=VEAPathTree — выберите корневую папку"}},
	}

	for _, picker := range pickers {
		if _, err := exec.LookPath(picker.cmd); err != nil {
			continue
		}
		out, err := exec.Command(picker.cmd, picker.args...).Output()
		if err != nil {
			return "", fmt.Errorf("выбор папки отменён")
		}
		path := strings.TrimSpace(string(out))
		if path == "" {
			return "", fmt.Errorf("выбор папки отменён")
		}
		return path, nil
	}

	return "", fmt.Errorf("не найден zenity, kdialog или yad — установите один из них или укажите -root")
}
