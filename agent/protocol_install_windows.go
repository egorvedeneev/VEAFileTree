//go:build windows

package main

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	protocolName     = "pathtree"
	protocolBaseKey  = `Software\Classes\` + protocolName
	protocolCmdKey   = protocolBaseKey + `\shell\open\command`
	protocolIconKey  = protocolBaseKey + `\DefaultIcon`
	autostartRunKey  = `Software\Microsoft\Windows\CurrentVersion\Run`
	autostartValue   = "PathTreeAgent"
)

func ensureOSIntegration(exePath string, noProtocol, noAutostart bool) {
	exePath = filepath.Clean(exePath)
	if !noProtocol {
		if err := registerPathtreeProtocol(exePath); err != nil {
			log.Printf("Регистрация pathtree://: %v", err)
		} else {
			log.Printf("Протокол pathtree:// зарегистрирован для текущего пользователя")
		}
	}
	if !noAutostart {
		if err := registerAutostart(exePath); err != nil {
			log.Printf("Автозагрузка: %v", err)
		}
	}
}

func registerPathtreeProtocol(exePath string) error {
	wantCmd := quoteExe(exePath) + ` "%1"`
	if current, err := readDefaultValue(registry.CURRENT_USER, protocolCmdKey); err == nil {
		if regCommandMatches(current, wantCmd) {
			return nil
		}
	}

	classesKey, _, err := registry.CreateKey(registry.CURRENT_USER, protocolBaseKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("создание ключа протокола: %w", err)
	}
	defer classesKey.Close()
	if err := classesKey.SetStringValue("", "PathTree Protocol"); err != nil {
		return err
	}
	if err := classesKey.SetStringValue("URL Protocol", ""); err != nil {
		return err
	}

	iconKey, _, err := registry.CreateKey(registry.CURRENT_USER, protocolIconKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("создание DefaultIcon: %w", err)
	}
	defer iconKey.Close()
	if err := iconKey.SetStringValue("", exePath+",0"); err != nil {
		return err
	}

	cmdKey, _, err := registry.CreateKey(registry.CURRENT_USER, protocolCmdKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("создание command: %w", err)
	}
	defer cmdKey.Close()
	if err := cmdKey.SetStringValue("", wantCmd); err != nil {
		return err
	}

	return nil
}

func registerAutostart(exePath string) error {
	want := quoteExe(exePath)
	if current, err := readDefaultValue(registry.CURRENT_USER, autostartRunKey, autostartValue); err == nil {
		if strings.EqualFold(strings.TrimSpace(current), want) {
			return nil
		}
	}

	runKey, _, err := registry.CreateKey(registry.CURRENT_USER, autostartRunKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("ключ Run: %w", err)
	}
	defer runKey.Close()
	return runKey.SetStringValue(autostartValue, want)
}

func readDefaultValue(root registry.Key, path string, valueName ...string) (string, error) {
	name := ""
	if len(valueName) > 0 {
		name = valueName[0]
	}
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer k.Close()
	val, _, err := k.GetStringValue(name)
	return val, err
}

func quoteExe(exePath string) string {
	return `"` + exePath + `"`
}

func regCommandMatches(current, want string) bool {
	return strings.EqualFold(normalizeRegCommand(current), normalizeRegCommand(want))
}

func normalizeRegCommand(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
