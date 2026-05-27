package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const agentName = "VEAPathTree"
const agentVersion = "1.4"

type Config struct {
	Bind string `json:"bind"`
	Port string `json:"port"`
	Root string `json:"root"`
}

type configSource struct {
	path string
}

func (c *Config) applyDefaults() {
	if c.Bind == "" {
		c.Bind = "127.0.0.1"
	}
	if c.Port == "" {
		c.Port = "47842"
	}
}

func loadConfig() (*Config, *configSource, bool, bool, bool, bool, error) {
	cfg := &Config{}
	src := &configSource{}
	configFlag := flag.String("config", "", "путь к pathtree-agent.json")
	rootFlag := flag.String("root", "", "корневой путь — только он и вложенные доступны для scan/open")
	portFlag := flag.String("port", "", "порт HTTP-сервера (по умолчанию 47842)")
	bindFlag := flag.String("bind", "", "адрес привязки (по умолчанию 127.0.0.1)")
	pickFlag := flag.Bool("pick", false, "всегда показывать диалог выбора корневой папки")
	noPickFlag := flag.Bool("no-pick", false, "не показывать диалог — root обязателен в конфиге или через -root")
	noRegisterProtocolFlag := flag.Bool("no-register-protocol", false, "не регистрировать pathtree:// в реестре (Windows)")
	noAutostartFlag := flag.Bool("no-autostart", false, "не добавлять агент в автозагрузку (Windows)")
	flag.Parse()

	if *configFlag != "" {
		src.path = *configFlag
	} else if exe, err := os.Executable(); err == nil {
		src.path = filepath.Join(filepath.Dir(exe), "pathtree-agent.json")
	} else {
		src.path = "pathtree-agent.json"
	}

	for _, path := range configSearchPaths(*configFlag) {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, nil, false, false, false, false, fmt.Errorf("ошибка чтения %s: %w", path, err)
		}
		src.path = path
		break
	}

	if envRoot := strings.TrimSpace(os.Getenv("PATHTREE_ROOT")); envRoot != "" && cfg.Root == "" {
		cfg.Root = envRoot
	}
	if envPort := strings.TrimSpace(os.Getenv("PATHTREE_PORT")); envPort != "" && cfg.Port == "" {
		cfg.Port = envPort
	}
	if envBind := strings.TrimSpace(os.Getenv("PATHTREE_BIND")); envBind != "" && cfg.Bind == "" {
		cfg.Bind = envBind
	}

	if *rootFlag != "" {
		cfg.Root = *rootFlag
	}
	if *portFlag != "" {
		cfg.Port = *portFlag
	}
	if *bindFlag != "" {
		cfg.Bind = *bindFlag
	}

	cfg.applyDefaults()
	return cfg, src, *pickFlag, *noPickFlag, *noRegisterProtocolFlag, *noAutostartFlag, nil
}

func resolveRoot(cfg *Config, src *configSource, forcePick, noPick bool) error {
	if forcePick {
		cfg.Root = ""
	}

	if cfg.Root != "" && !forcePick {
		return validateRoot(cfg)
	}

	if noPick {
		return fmt.Errorf("root не задан — укажите -root, PATHTREE_ROOT или root в %s", src.path)
	}

	log.Printf("Выберите корневую папку в диалоге...")
	picked, err := pickRootFolder()
	if err != nil {
		return err
	}

	cfg.Root = picked
	if err := validateRoot(cfg); err != nil {
		return err
	}

	if err := saveRootToConfig(cfg, src.path); err != nil {
		log.Printf("Не удалось сохранить root в %s: %v", src.path, err)
	} else {
		log.Printf("Root сохранён в %s", src.path)
	}

	return nil
}

func validateRoot(cfg *Config) error {
	root, err := normalizePath(cfg.Root)
	if err != nil {
		return fmt.Errorf("некорректный root: %w", err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("root недоступен (%s): %w", root, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("root должен быть папкой: %s", root)
	}
	cfg.Root = root
	return nil
}

func saveRootToConfig(cfg *Config, configPath string) error {
	existing := &Config{}
	if data, err := os.ReadFile(configPath); err == nil {
		_ = json.Unmarshal(data, existing)
	}

	merged := *cfg
	if existing.Bind != "" && merged.Bind == "" {
		merged.Bind = existing.Bind
	}
	if existing.Port != "" && merged.Port == "" {
		merged.Port = existing.Port
	}
	merged.applyDefaults()

	data, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath, append(data, '\n'), 0644)
}

func configSearchPaths(explicit string) []string {
	paths := make([]string, 0, 4)
	if explicit != "" {
		paths = append(paths, explicit)
	}
	if exe, err := os.Executable(); err == nil {
		paths = append(paths, filepath.Join(filepath.Dir(exe), "pathtree-agent.json"))
	}
	paths = append(paths, "pathtree-agent.json")
	return paths
}
