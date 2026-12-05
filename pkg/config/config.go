package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/adrg/xdg"
	"gopkg.in/ini.v1"
)

// CreateConfigFolder creates the app config directory if missing.
func CreateConfigFolder(appName string) error {
	configPath, err := xdg.ConfigFile(appName)
	if err != nil {
		return fmt.Errorf("error getting config file path: %w", err)
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		if err := os.MkdirAll(configPath, 0o750); err != nil {
			return fmt.Errorf("error creating config directory: %w", err)
		}
	}

	return nil
}

// GetConfigFilePath returns the config file path.
func GetConfigFilePath(appName, configFileName string) (string, error) {
	configPath, err := xdg.ConfigFile(appName + "/" + configFileName)
	if err != nil {
		return "", fmt.Errorf("error getting config file path: %w", err)
	}
	return configPath, nil
}

// SaveStructToFile saves the struct atomically (temp file + rename).
func SaveStructToFile(configFilePath string, config any) error {
	if configFilePath == "" {
		return errors.New("config file path is empty")
	}

	dir := filepath.Dir(configFilePath)
	if _, err := os.Stat(dir); err != nil {
		return fmt.Errorf("config directory does not exist: %w", err)
	}

	cfg := ini.Empty()
	if err := ini.ReflectFrom(cfg, config); err != nil {
		return fmt.Errorf("error reflecting config struct: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("error creating temp config file: %w", err)
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := cfg.WriteTo(tmp); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("error writing config to temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("error closing temp config file: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return fmt.Errorf("error setting temp config file permissions: %w", err)
	}
	if err := os.Rename(tmpPath, configFilePath); err != nil {
		return fmt.Errorf("error replacing config file: %w", err)
	}

	return nil
}

// LoadFileToStruct loads the config file into the struct.
// A missing file yields an error matching os.ErrNotExist.
func LoadFileToStruct(configFilePath string, config any) error {
	if configFilePath == "" {
		return errors.New("config file path is empty")
	}

	cfg, err := ini.Load(configFilePath)
	if err != nil {
		return fmt.Errorf("error loading config file: %w", err)
	}

	if err := cfg.MapTo(config); err != nil {
		return fmt.Errorf("error mapping INI to config struct: %w", err)
	}

	return nil
}
