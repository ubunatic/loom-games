package tui_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"loom-games/internal/snake"
	"loom-games/internal/spec"
	"loom-games/internal/storage"
	"loom-games/internal/tui"
	"ubunatic.com/loom"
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
	if engine.Snapshot().Difficulty != snake.Difficulty(s.Difficulty.Options[2].Name) {
		t.Errorf("expected Hard difficulty, got %v", engine.Snapshot().Difficulty)
	}

	// Start game via Space
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.Start[0]})
	if engine.Snapshot().State != snake.StateRunning {
		t.Errorf("expected StateRunning after Space, got %v", engine.Snapshot().State)
	}

	hardOption := s.Difficulty.Options[2]
	hardDuration := s.SpeedDuration(s.Rendering.Mode, hardOption.Name, false)
	if widget.TickInterval() != hardDuration {
		t.Errorf("expected 60ms tick interval on Hard, got %v", widget.TickInterval())
	}

	// Toggle to half-block mode while the game is running. Rendering changes,
	// but the canonical game board and round state do not.
	invalidated = false
	widget.HandleKey(loom.KeyEvent{Text: s.Controls.ToggleRenderingMode[0]})
	snap := engine.Snapshot()
	if snap.State != snake.StateRunning || snap.Width != s.Grid.Width || snap.Height != s.Grid.Height {
		t.Errorf("mode toggle state = %v on %dx%d grid, want running on %dx%d", snap.State, snap.Width, snap.Height, s.Grid.Width, s.Grid.Height)
	}
	nextMode, _ := s.NextRenderingMode(s.Rendering.Mode)
	if widget.TickInterval() != s.SpeedDuration(nextMode.Name, hardOption.Name, false) {
		t.Errorf("expected half-block Hard interval of 60ms, got %v", widget.TickInterval())
	}
	if !invalidated {
		t.Error("expected mode toggle to invalidate the view")
	}

	// Direction controls
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.MoveDown[0]})
	widget.Tick(time.Now())
	if widget.TickInterval() != s.SpeedDuration(nextMode.Name, hardOption.Name, true) {
		t.Errorf("expected 60ms tick interval moving vertically on Hard, got %v", widget.TickInterval())
	}
	if !invalidated {
		t.Errorf("expected invalidate to be called on tick")
	}

	// Pause game
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.Pause[0]})
	if engine.Snapshot().State != snake.StatePaused {
		t.Errorf("expected StatePaused, got %v", engine.Snapshot().State)
	}
	if widget.TickInterval() != 0 {
		t.Errorf("expected 0 tick interval when paused")
	}

	// Resume game
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.Pause[0]})
	if engine.Snapshot().State != snake.StateRunning {
		t.Errorf("expected StateRunning when resumed")
	}

	// Quit
	quit := widget.HandleKey(loom.KeyEvent{Key: s.Controls.Quit[0]})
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

	previousName := adjacentDifficulty(s, s.Difficulty.Default, -1)
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsPrevious[0]})
	if got := engine.Snapshot().Difficulty; got != snake.Difficulty(previousName) {
		t.Fatalf("difficulty after previous = %v, want %s", got, previousName)
	}
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsNext[0]})
	if got := engine.Snapshot().Difficulty; got != snake.Difficulty(s.Difficulty.Default) {
		t.Fatalf("difficulty after next = %v, want default %s", got, s.Difficulty.Default)
	}
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsNext[0]})
	nextName := adjacentDifficulty(s, s.Difficulty.Default, 1)
	if got := engine.Snapshot().Difficulty; got != snake.Difficulty(nextName) {
		t.Fatalf("difficulty after next = %v, want %s", got, nextName)
	}
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.Start[0]})
	if snap := engine.Snapshot(); snap.State != snake.StateRunning || snap.Difficulty != snake.Difficulty(nextName) {
		t.Fatalf("state after start = %v at %v, want running at %s", snap.State, snap.Difficulty, nextName)
	}
	if got := storage.LoadDifficulty(s.Difficulty.Default, s.DifficultyNames()); got != nextName {
		t.Fatalf("saved difficulty = %q, want %q", got, nextName)
	}
}

func TestSettingsDialogSelectionSaveCancelAndState(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	engine := snake.NewEngine(s, 0)
	engine.Start(snake.Difficulty(s.Difficulty.Default))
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
	nextName := adjacentDifficulty(s, s.Difficulty.Default, 1)
	if snap := engine.Snapshot(); snap.Difficulty != snake.Difficulty(nextName) || snap.State != snake.StateRunning {
		t.Fatalf("confirmed setting changed state to %v and difficulty %v, want running/%s", snap.State, snap.Difficulty, nextName)
	}
	if got, want := widget.TickInterval(), s.SpeedDuration(s.Rendering.Mode, nextName, false); got != want {
		t.Fatalf("tick interval after setting save = %v, want %v", got, want)
	}
	if got := storage.LoadDifficulty(s.Difficulty.Default, s.DifficultyNames()); got != nextName {
		t.Fatalf("persisted difficulty = %q, want %s", got, nextName)
	}

	widget.HandleKey(loom.KeyEvent{Text: s.Controls.OpenSettings[0]})
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsPrevious[0]})
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsCancel[0]})
	if snap := engine.Snapshot(); snap.Difficulty != snake.Difficulty(nextName) || snap.State != snake.StateRunning {
		t.Fatalf("cancel changed state to %v and difficulty %v, want running/%s", snap.State, snap.Difficulty, nextName)
	}

	engine.Pause()
	widget.HandleKey(loom.KeyEvent{Text: s.Controls.OpenSettings[0]})
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsCancel[0]})
	if snap := engine.Snapshot(); snap.State != snake.StatePaused || snap.Difficulty != snake.Difficulty(nextName) {
		t.Fatalf("cancel from paused state yielded %v/%v, want paused/%s", snap.State, snap.Difficulty, nextName)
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
	if got := engine.Snapshot().Difficulty; got != snake.Difficulty(s.Difficulty.Default) {
		t.Fatalf("difficulty after failed numeric save = %v, want unchanged %s", got, s.Difficulty.Default)
	}
	canvas := loom.NewCanvas(s.UI.Layout.ContentWidth, s.UI.Layout.ContentHeight)
	widget.Draw(canvas, canvas.Bounds())
	if row := canvas.Row(s.UI.Layout.SettingsErrorY); !strings.Contains(row, s.UI.SettingsSaveError) {
		t.Fatalf("numeric save error not visible on title screen: %s", row)
	}

	widget.HandleKey(loom.KeyEvent{Text: s.Controls.OpenSettings[0]})
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsNext[0]})
	widget.HandleKey(loom.KeyEvent{Key: s.Controls.SettingsConfirm[0]})
	if got := engine.Snapshot().Difficulty; got != snake.Difficulty(s.Difficulty.Default) {
		t.Fatalf("difficulty after failed dialog save = %v, want unchanged %s", got, s.Difficulty.Default)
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
	for height := 4; height <= s.UI.SettingsHeight; height++ {
		canvas := loom.NewCanvas(34, height)
		widget.Draw(canvas, canvas.Bounds())
		if row := canvas.Row(height - 2); !strings.Contains(row, s.UI.SettingsSaveError) {
			t.Errorf("save error hidden in a %d-row dialog: %s", height, row)
		}
		if widget.TickInterval() != 0 || engine.Snapshot().Difficulty != snake.Difficulty(s.Difficulty.Default) {
			t.Fatal("failed save must keep settings open and difficulty unchanged")
		}
	}
}

func adjacentDifficulty(s spec.SnakeSpec, current string, delta int) string {
	options := s.Difficulty.Options
	for i, option := range options {
		if option.Name == current && len(options) > 0 {
			return options[(i+delta+len(options))%len(options)].Name
		}
	}
	return ""
}
