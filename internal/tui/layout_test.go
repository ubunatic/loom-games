package tui

import (
	"testing"

	"loom-games/internal/snake"
	"loom-games/internal/spec"
)

func TestGameplayLayoutMatchesActiveGameGeometry(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatalf("LoadSnakeSpec failed: %v", err)
	}
	engine := snake.NewEngine(s, 0)
	view := NewView(s, engine)
	snap := engine.Snapshot()
	mode, ok := s.RenderingMode(s.Rendering.Mode)
	if !ok {
		t.Fatal("active rendering mode missing from spec")
	}
	geometry := snake.RenderGeometry{
		TerminalPointsWidth:  mode.TerminalCellPoints.Width,
		TerminalPointsHeight: mode.TerminalCellPoints.Height,
		LogicalCellWidth:     mode.LogicalCellPoints.Width,
		LogicalCellHeight:    mode.LogicalCellPoints.Height,
	}
	gameGrid := snake.RenderSnake(snake.RenderMode(mode.Name), geometry, snap.Width, snap.Height, nil)

	const canvasWidth, canvasHeight = 72, 22
	layout := view.gameplayLayout(canvasWidth, canvasHeight, snap)
	wantWidth := min(canvasWidth-arenaBorderCells, gameGrid.Width)
	wantHeight := min(canvasHeight-canvasHeaderRows-canvasFooterRows-arenaBorderCells, gameGrid.Height)
	if layout.innerWidth != wantWidth || layout.innerHeight != wantHeight {
		t.Fatalf("gameplay inner area = %dx%d, want %dx%d for the active game geometry", layout.innerWidth, layout.innerHeight, wantWidth, wantHeight)
	}
}

func TestEffectiveGridSizeUsesRendererResolution(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatalf("LoadSnakeSpec failed: %v", err)
	}
	s.Grid.Width = 1000
	s.Grid.Height = 1000
	engine := snake.NewEngine(s, 0)
	view := NewView(s, engine)

	width, height := view.effectiveGridSize(72, 22)
	if width != 70 || height != 36 {
		t.Fatalf("effective logical grid = %dx%d, want shared 70x36 grid for 70x18 arena", width, height)
	}
}
