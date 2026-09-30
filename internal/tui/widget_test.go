package tui_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"codeberg.org/ubunatic/loom"
	"loom-games/internal/snake"
	"loom-games/internal/spec"
	"loom-games/internal/storage"
	"loom-games/internal/tui"
)

func TestGameWidgetControls(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatalf("LoadSnakeSpec failed: %v", err)
	}
	t.Setenv("HOME", t.TempDir())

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
	widget.HandleKey(loom.KeyEvent{Text: s.Difficulty.Options[2].Key})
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

	// Toggle to half-block mode while the game is running. Rendering changes,
	// but the canonical game board and round state do not.
	invalidated = false
	widget.HandleKey(loom.KeyEvent{Text: "m"})
	snap := engine.Snapshot()
	if snap.State != snake.StateRunning || snap.Width != 70 || snap.Height != 36 {
		t.Errorf("mode toggle state = %v on %dx%d grid, want running on 70x36", snap.State, snap.Width, snap.Height)
	}
	if widget.TickInterval() != 60*time.Millisecond {
		t.Errorf("expected half-block Hard interval of 60ms, got %v", widget.TickInterval())
	}
	if !invalidated {
		t.Error("expected mode toggle to invalidate the view")
	}

	// Direction controls
	widget.HandleKey(loom.KeyEvent{Key: "down"})
	widget.Tick(time.Now())
	if widget.TickInterval() != 60*time.Millisecond {
		t.Errorf("expected 60ms tick interval moving vertically on Hard, got %v", widget.TickInterval())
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

func TestTitleArrowKeysNavigateDifficulty(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())

	engine := snake.NewEngine(s, 100)
	widget := tui.NewGameWidget(s, engine)

	widget.HandleKey(loom.KeyEvent{Key: "up"})
	if got := engine.Snapshot().Difficulty; got != snake.DifficultyEasy {
		t.Fatalf("difficulty after Up = %v, want Easy", got)
	}
	widget.HandleKey(loom.KeyEvent{Key: "right"})
	if got := engine.Snapshot().Difficulty; got != snake.DifficultyNormal {
		t.Fatalf("difficulty after Right = %v, want Normal", got)
	}
	widget.HandleKey(loom.KeyEvent{Key: "down"})
	if got := engine.Snapshot().Difficulty; got != snake.DifficultyHard {
		t.Fatalf("difficulty after Down = %v, want Hard", got)
	}
	widget.HandleKey(loom.KeyEvent{Key: "enter"})
	if snap := engine.Snapshot(); snap.State != snake.StateRunning || snap.Difficulty != snake.DifficultyHard {
		t.Fatalf("state after Enter = %v at %v, want running at Hard", snap.State, snap.Difficulty)
	}
	if got := storage.LoadDifficulty(s.Difficulty.Default, s.DifficultyNames()); got != "hard" {
		t.Fatalf("saved difficulty = %q, want hard", got)
	}
}

func TestSettingsDialogSelectionSaveCancelAndState(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	engine := snake.NewEngine(s, 0)
	engine.Start(snake.DifficultyNormal)
	widget := tui.NewGameWidget(s, engine)

	widget.HandleKey(loom.KeyEvent{Text: s.Controls.OpenSettings[0]})
	if widget.TickInterval() != 0 {
		t.Fatalf("tick interval while settings open = %v, want 0", widget.TickInterval())
	}
	before := engine.Snapshot().Body[0]
	widget.Tick(time.Now())
	if got := engine.Snapshot().Body[0]; got != before {
		t.Fatalf("snake moved while settings open: before %v, after %v", before, got)
	}
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsNext[0]})
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsConfirm[0]})
	if snap := engine.Snapshot(); snap.Difficulty != snake.DifficultyHard || snap.State != snake.StateRunning {
		t.Fatalf("confirmed setting changed state to %v and difficulty %v, want running/hard", snap.State, snap.Difficulty)
	}
	if got := widget.TickInterval(); got != 60*time.Millisecond {
		t.Fatalf("tick interval after setting save = %v, want 60ms", got)
	}
	if got := storage.LoadDifficulty(s.Difficulty.Default, s.DifficultyNames()); got != "hard" {
		t.Fatalf("persisted difficulty = %q, want hard", got)
	}

	widget.HandleKey(loom.KeyEvent{Text: s.Controls.OpenSettings[0]})
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsPrevious[0]})
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsCancel[0]})
	if snap := engine.Snapshot(); snap.Difficulty != snake.DifficultyHard || snap.State != snake.StateRunning {
		t.Fatalf("cancel changed state to %v and difficulty %v, want running/hard", snap.State, snap.Difficulty)
	}

	engine.Pause()
	widget.HandleKey(loom.KeyEvent{Text: s.Controls.OpenSettings[0]})
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsCancel[0]})
	if snap := engine.Snapshot(); snap.State != snake.StatePaused || snap.Difficulty != snake.DifficultyHard {
		t.Fatalf("cancel from paused state yielded %v/%v, want paused/hard", snap.State, snap.Difficulty)
	}
}

func TestDifficultySaveFailureIsVisibleAndDoesNotApply(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	configPath := filepath.Join(home, ".config", "loom-snake", "config.yaml")
	if err := os.MkdirAll(configPath, 0755); err != nil {
		t.Fatal(err)
	}
	engine := snake.NewEngine(s, 0)
	widget := tui.NewGameWidget(s, engine)
	widget.SetInvalidate(func() {})

	widget.HandleKey(loom.KeyEvent{Text: s.Difficulty.Options[2].Key})
	if got := engine.Snapshot().Difficulty; got != snake.DifficultyNormal {
		t.Fatalf("difficulty after failed numeric save = %v, want unchanged Normal", got)
	}
	canvas := loom.NewCanvas(72, 22)
	widget.Draw(canvas, canvas.Bounds())
	if row := canvas.Row(15); !strings.Contains(row, s.UI.SettingsSaveError) {
		t.Fatalf("numeric save error not visible on title screen: %s", row)
	}

	widget.HandleKey(loom.KeyEvent{Text: s.Controls.OpenSettings[0]})
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsNext[0]})
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsConfirm[0]})
	if got := engine.Snapshot().Difficulty; got != snake.DifficultyNormal {
		t.Fatalf("difficulty after failed dialog save = %v, want unchanged Normal", got)
	}
	canvas.Clear()
	widget.Draw(canvas, canvas.Bounds())
	foundError := false
	for y := 0; y < canvas.Rows(); y++ {
		foundError = foundError || strings.Contains(canvas.Row(y), s.UI.SettingsSaveError)
	}
	if !foundError {
		t.Fatal("dialog save error was not visible")
	}
	for height := 4; height <= 8; height++ {
		canvas := loom.NewCanvas(34, height)
		widget.Draw(canvas, canvas.Bounds())
		if row := canvas.Row(height - 2); !strings.Contains(row, s.UI.SettingsSaveError) {
			t.Errorf("save error hidden in a %d-row dialog: %s", height, row)
		}
		if widget.TickInterval() != 0 || engine.Snapshot().Difficulty != snake.DifficultyNormal {
			t.Fatal("failed save must keep settings open and difficulty unchanged")
		}
	}
}
