package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// SnakeData is the legacy JSON format used for existing high scores.
type SnakeData struct {
	HighScore int `json:"high_score"`
}

// DefaultConfigDir returns the legacy config directory used before config.yaml.
func DefaultConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "loom-games"), nil
}

// LoadHighScore reads config.yaml, falling back to the legacy JSON file when needed.
func LoadHighScore() int {
	config, err := loadUserConfig()
	if err == nil && config.HighScore != nil {
		if *config.HighScore < 0 {
			return 0
		}
		return *config.HighScore
	}
	return loadLegacyHighScore()
}

func loadLegacyHighScore() int {
	dir, err := DefaultConfigDir()
	if err != nil {
		return 0
	}
	path := filepath.Join(dir, "snake.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	var sd SnakeData
	if err := json.Unmarshal(data, &sd); err != nil {
		return 0
	}
	return sd.HighScore
}

// SaveHighScore writes the high score to config.yaml without discarding difficulty.
func SaveHighScore(score int) error {
	config, err := loadUserConfig()
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	config.HighScore = &score
	return saveUserConfig(config)
}

// SaveIfHigher saves the score if it is higher than the currently persisted score.
func SaveIfHigher(score int) error {
	current := LoadHighScore()
	if score > current {
		return SaveHighScore(score)
	}
	return nil
}
