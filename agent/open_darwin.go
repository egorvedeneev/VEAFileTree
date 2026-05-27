//go:build darwin

package main

import (
	"os"
	"os/exec"
)

func openInFileManager(path string) error {
	info, err := os.Lstat(path)
	if err == nil && !info.IsDir() {
		return exec.Command("open", "-R", path).Start()
	}
	return exec.Command("open", path).Start()
}
