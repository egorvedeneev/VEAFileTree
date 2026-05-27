//go:build windows

package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func pickRootFolder() (string, error) {
	script := `
Add-Type -AssemblyName System.Windows.Forms
[System.Windows.Forms.Application]::EnableVisualStyles()
$dialog = New-Object System.Windows.Forms.FolderBrowserDialog
$dialog.Description = 'VEAPathTree — выберите корневую папку'
$dialog.ShowNewFolderButton = $false
if ($dialog.ShowDialog() -ne [System.Windows.Forms.DialogResult]::OK) { exit 1 }
[Console]::Out.Write($dialog.SelectedPath)
`
	cmd := exec.Command("powershell.exe", "-NoProfile", "-STA", "-Command", script)
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "", fmt.Errorf("выбор папки отменён")
		}
		return "", fmt.Errorf("не удалось открыть диалог выбора папки: %w", err)
	}
	path := strings.TrimSpace(string(out))
	if path == "" {
		return "", fmt.Errorf("выбор папки отменён")
	}
	return path, nil
}
