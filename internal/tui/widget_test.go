package tui_test

import (
	"testing"
	"time"

	"codeberg.org/ubunatic/loom"
	"loom-games/internal/snake"
	"loom-games/internal/spec"
	"loom-games/internal/tui"
)

func TestGameWidgetControls(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatalf("LoadSnakeSpec failed: %v", err)
	}

	engine := snake.NewEngine(s, 100)
	widget := tui.NewGameWidget(s, engine)

	invalidated := false
	widget.SetInvalidate(func() {
		invalidated = true
	})

	// Initial state is StateTitle
	if widget.TickInterval() != 0 {
		t.Errorf("expected 0 tick interval on title screen, got %v", widget.TickInterval())
	}

	// Change difficulty to Hard (3)
	widget.HandleKey(loom.KeyEvent{Text: "3"})
	if engine.Snapshot().Difficulty != snake.DifficultyHard {
		t.Errorf("expected Hard difficulty, got %v", engine.Snapshot().Difficulty)
	}

	// Start game via Space
	widget.HandleKey(loom.KeyEvent{Key: "space"})
	if engine.Snapshot().State != snake.StateRunning {
		t.Errorf("expected StateRunning after Space, got %v", engine.Snapshot().State)
	}

	if widget.TickInterval() != 60*time.Millisecond {
		t.Errorf("expected 60ms tick interval on Hard, got %v", widget.TickInterval())
	}

	// Direction controls
	widget.HandleKey(loom.KeyEvent{Key: "down"})
	widget.Tick(time.Now())
	if widget.TickInterval() != 120*time.Millisecond {
		t.Errorf("expected 120ms tick interval moving vertically on Hard, got %v", widget.TickInterval())
	}
	if !invalidated {
		t.Errorf("expected invalidate to be called on tick")
	}

	// Pause game
	widget.HandleKey(loom.KeyEvent{Key: "space"})
	if engine.Snapshot().State != snake.StatePaused {
		t.Errorf("expected StatePaused, got %v", engine.Snapshot().State)
	}
	if widget.TickInterval() != 0 {
		t.Errorf("expected 0 tick interval when paused")
	}

	// Resume game
	widget.HandleKey(loom.KeyEvent{Key: "space"})
	if engine.Snapshot().State != snake.StateRunning {
		t.Errorf("expected StateRunning when resumed")
	}

	// Quit
	quit := widget.HandleKey(loom.KeyEvent{Key: "q"})
	if !quit {
		t.Errorf("expected HandleKey('q') to return quit=true")
	}
}
