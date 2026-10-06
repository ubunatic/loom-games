package storage_test

import (
	"os"
	"path/filepath"
	"testing"

	"ubunatic.com/loom-games/internal/storage"
)

func TestStorageSaveAndLoad(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("HOME", tempDir)

	score := storage.LoadHighScore()
	if score != 0 {
		t.Fatalf("expected initial high score 0, got %d", score)
	}

	if err := storage.SaveHighScore(350); err != nil {
		t.Fatalf("failed to save high score: %v", err)
	}

	score = storage.LoadHighScore()
	if score != 350 {
		t.Fatalf("expected high score 350, got %d", score)
	}

	if err := storage.SaveIfHigher(200); err != nil {
		t.Fatalf("SaveIfHigher failed: %v", err)
	}
	if got := storage.LoadHighScore(); got != 350 {
		t.Fatalf("expected high score to remain 350, got %d", got)
	}

	if err := storage.SaveIfHigher(500); err != nil {
		t.Fatalf("SaveIfHigher failed: %v", err)
	}
	if got := storage.LoadHighScore(); got != 500 {
		t.Fatalf("expected high score 500, got %d", got)
	}
}

func TestDifficultyConfigRoundTrip(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	options := []string{"easy", "normal", "hard"}
	if got := storage.LoadDifficulty("normal", options); got != "normal" {
		t.Fatalf("missing config difficulty = %q, want spec default normal", got)
	}
	if err := storage.SaveDifficulty("hard"); err != nil {
		t.Fatalf("SaveDifficulty failed: %v", err)
	}
	path := filepath.Join(home, ".config", "loom-snake", "config.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read saved config: %v", err)
	}
	if got := string(data); got != "difficulty: hard\n" {
		t.Fatalf("saved config = %q, want only the selected difficulty", got)
	}
	if got := storage.LoadDifficulty("normal", options); got != "hard" {
		t.Fatalf("loaded difficulty = %q, want hard", got)
	}

	if got := storage.LoadHighScore(); got != 0 {
		t.Fatalf("initial high score = %d, want 0", got)
	}
	if err := storage.SaveHighScore(350); err != nil {
		t.Fatalf("SaveHighScore failed: %v", err)
	}
	if got := storage.LoadHighScore(); got != 350 {
		t.Fatalf("saved high score = %d, want 350", got)
	}
	if got := storage.LoadDifficulty("normal", options); got != "hard" {
		t.Fatalf("high score save changed difficulty, got %q", got)
	}
}

func TestDifficultyConfigMalformedFallback(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "invalid yaml", data: "difficulty: ["},
		{name: "unsupported value", data: "difficulty: impossible\n"},
		{name: "missing value", data: "other: value\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			path := filepath.Join(home, ".config", "loom-snake", "config.yaml")
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(test.data), 0644); err != nil {
				t.Fatal(err)
			}
			if got := storage.LoadDifficulty("easy", []string{"easy", "normal", "hard"}); got != "easy" {
				t.Fatalf("malformed config difficulty = %q, want spec default easy", got)
			}
		})
	}
}

func TestSaveDifficultyWriteFailure(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".config", "loom-snake", "config.yaml")
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
	if err := storage.SaveDifficulty("hard"); err == nil {
		t.Fatal("SaveDifficulty succeeded with a directory at the config path")
	}
}
