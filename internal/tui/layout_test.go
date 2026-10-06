package tui

import (
	"testing"

	"ubunatic.com/loom-games/internal/snake"
	"ubunatic.com/loom-games/internal/spec"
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
	gameGrid := snake.RenderSnake(snake.RenderMode(mode.Name), geometry, snap.Width, snap.Height, nil, view.renderSymbols())

	canvasWidth, canvasHeight := s.UI.Layout.ContentWidth, s.UI.Layout.ContentHeight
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
	wantWidth, wantHeight := s.Grid.Width, s.Grid.Height
	s.Grid.Width = 1000
	s.Grid.Height = 1000
	engine := snake.NewEngine(s, 0)
	view := NewView(s, engine)

	width, height := view.effectiveGridSize(s.UI.Layout.ContentWidth, s.UI.Layout.ContentHeight)
	if width != wantWidth || height != wantHeight {
		t.Fatalf("effective logical grid = %dx%d, want configured %dx%d grid", width, height, wantWidth, wantHeight)
	}
}
