package tui_test

import (
	"strings"
	"testing"

	"codeberg.org/ubunatic/loom"
	"loom-games/internal/snake"
	"loom-games/internal/spec"
	"loom-games/internal/tui"
)

func TestViewsRendering(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatalf("LoadSnakeSpec failed: %v", err)
	}

	engine := snake.NewEngine(s, 850)
	view := tui.NewView(s, engine)

	canvas := loom.NewCanvas(72, 22)

	// Test Title screen rendering
	view.Draw(canvas, canvas.Bounds())
	row0 := canvas.Row(0)
	if !strings.Contains(row0, "Snake") || !strings.Contains(row0, "Loom Games") {
		t.Errorf("title row 0 mismatch: %s", row0)
	}
	row3 := canvas.Row(3)
	if !strings.Contains(row3, "S N A K E") {
		t.Errorf("title row 3 mismatch: %s", row3)
	}

	// Test Gameplay screen rendering
	engine.Start(snake.DifficultyNormal)
	engine.Score = 140
	canvas.Clear()
	view.Draw(canvas, canvas.Bounds())
	gpRow0 := canvas.Row(0)
	if !strings.Contains(gpRow0, "Score: 140") || !strings.Contains(gpRow0, "High: 850") {
		t.Errorf("gameplay row 0 mismatch: %s", gpRow0)
	}

	// Test GameOver screen rendering
	engine.Tick()
	// Force Game Over
	engine.Start(snake.DifficultyNormal)
	engine.Score = 320
	// move snake into wall
	for i := 0; i < 50; i++ {
		engine.Tick()
	}
	canvas.Clear()
	view.Draw(canvas, canvas.Bounds())
	goRow0 := canvas.Row(0)
	if !strings.Contains(goRow0, "[GAME OVER]") {
		t.Errorf("gameover row 0 mismatch: %s", goRow0)
	}
	goRow8 := canvas.Row(8)
	if !strings.Contains(goRow8, "GAME OVER") {
		t.Errorf("gameover dialog mismatch: %s", goRow8)
	}
}

func TestGameplayBoundsFollowSpecAndPaneSize(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatalf("LoadSnakeSpec failed: %v", err)
	}
	s.Grid.Width = 1000
	s.Grid.Height = 1000
	s.Rendering.Mode = string(snake.RenderModeHalfBlock)

	engine := snake.NewEngine(s, 0)
	view := tui.NewView(s, engine)
	canvas := loom.NewCanvas(42, 12)
	view.Draw(canvas, canvas.Bounds())
	engine.Start(snake.DifficultyNormal)
	canvas.Clear()
	view.Draw(canvas, canvas.Bounds())

	snap := engine.Snapshot()
	if snap.Width != 40 || snap.Height != 16 {
		t.Fatalf("effective grid = %dx%d, want 40x16 for 42x12 pane", snap.Width, snap.Height)
	}
	grid := snake.RenderSnake(snake.RenderModeHalfBlock, snap.Width, snap.Height, snap.Body)
	if grid.Width > canvas.Cols()-2 || grid.Height > canvas.Rows()-4 {
		t.Fatalf("rendered grid %dx%d exceeds pane interior %dx%d", grid.Width, grid.Height, canvas.Cols()-2, canvas.Rows()-4)
	}
	foodCell := snake.CanvasPoint(snake.RenderModeHalfBlock, snap.Food)
	if foodCell.X < 0 || foodCell.X >= grid.Width || foodCell.Y < 0 || foodCell.Y >= grid.Height {
		t.Fatalf("food at %+v maps outside rendered grid %dx%d", snap.Food, grid.Width, grid.Height)
	}
	for i, p := range snap.Body {
		if snake.CanvasPoint(snake.RenderModeHalfBlock, p) == foodCell {
			t.Fatalf("food maps to rendered cell %v occupied by body segment %d at %v", foodCell, i, p)
		}
	}
	foodVisible := false
	for y := 0; y < canvas.Rows(); y++ {
		foodVisible = foodVisible || strings.Contains(canvas.Row(y), s.Symbols.Food)
	}
	if !foodVisible {
		t.Fatalf("food at %+v was not drawn in the effective pane", snap.Food)
	}
}
