package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// SnakeData stores persisted data such as high score.
type SnakeData struct {
	HighScore int `json:"high_score"`
}

// DefaultConfigDir returns the default user config directory for loom-games.
func DefaultConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "loom-games"), nil
}

// LoadHighScore reads the high score from the user config directory.
func LoadHighScore() int {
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

// SaveHighScore writes the high score to the user config directory.
func SaveHighScore(score int) error {
	dir, err := DefaultConfigDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	path := filepath.Join(dir, "snake.json")
	sd := SnakeData{HighScore: score}
	data, err := json.MarshalIndent(sd, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// SaveIfHigher saves the score if it is higher than the currently persisted score.
func SaveIfHigher(score int) error {
	current := LoadHighScore()
	if score > current {
		return SaveHighScore(score)
	}
	return nil
}
