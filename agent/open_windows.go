//go:build windows

package main

import (
	"os"
	"os/exec"
)

func openInFileManager(path string) error {
	info, err := os.Lstat(path)
	if err == nil && !info.IsDir() {
		return exec.Command("explorer.exe", "/select,"+path).Start()
	}
	return exec.Command("explorer.exe", path).Start()
}
