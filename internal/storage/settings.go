package storage

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type userConfig struct {
	Difficulty string `yaml:"difficulty,omitempty"`
	HighScore  *int   `yaml:"high_score,omitempty"`
}

func userConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "loom-snake", "config.yaml"), nil
}

func loadUserConfig() (userConfig, error) {
	path, err := userConfigPath()
	if err != nil {
		return userConfig{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return userConfig{}, err
	}
	var config userConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return userConfig{}, err
	}
	return config, nil
}

func saveUserConfig(config userConfig) error {
	path, err := userConfigPath()
	if err != nil {
		return fmt.Errorf("storage: locate Snake config: %w", err)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("storage: create Snake config directory: %w", err)
	}
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("storage: encode Snake config: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".config-*.yaml")
	if err != nil {
		return fmt.Errorf("storage: create temporary Snake config: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("storage: write Snake config: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("storage: sync Snake config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("storage: close Snake config: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("storage: replace Snake config: %w", err)
	}
	return nil
}

// LoadDifficulty returns the saved option when it is valid, otherwise defaultValue.
func LoadDifficulty(defaultValue string, options []string) string {
	config, err := loadUserConfig()
	if err != nil || !contains(options, config.Difficulty) {
		return defaultValue
	}
	return config.Difficulty
}

// SaveDifficulty writes the confirmed selection while preserving other config values.
func SaveDifficulty(difficulty string) error {
	config, err := loadUserConfig()
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("storage: read Snake config: %w", err)
	}
	config.Difficulty = difficulty
	return saveUserConfig(config)
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
