//go:build linux

package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

func openInFileManager(path string) error {
	info, err := os.Lstat(path)
	target := path
	if err == nil && !info.IsDir() {
		target = filepath.Dir(path)
	}
	return exec.Command("xdg-open", target).Start()
}
