package storage_test

import (
	"testing"

	"loom-games/internal/storage"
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
