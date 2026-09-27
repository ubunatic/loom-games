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
	gameGrid := snake.RenderSnake(snake.RenderMode(s.Rendering.Mode), snap.Width, snap.Height, nil)

	const canvasWidth, canvasHeight = 72, 22
	layout := view.gameplayLayout(canvasWidth, canvasHeight, snap)
	wantWidth := min(canvasWidth-arenaBorderCells, gameGrid.Width)
	wantHeight := min(canvasHeight-canvasHeaderRows-canvasFooterRows-arenaBorderCells, gameGrid.Height)
	if layout.innerWidth != wantWidth || layout.innerHeight != wantHeight {
		t.Fatalf("gameplay inner area = %dx%d, want %dx%d for the active game geometry", layout.innerWidth, layout.innerHeight, wantWidth, wantHeight)
	}
}
