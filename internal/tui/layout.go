package tui

import (
	"codeberg.org/ubunatic/loom"
	"loom-games/internal/snake"
)

const (
	minimumArenaInnerWidth  = 70
	minimumArenaInnerHeight = 18
	canvasHeaderRows        = 1
	canvasFooterRows        = 1
	arenaBorderCells        = 2
)

type gameplayLayout struct {
	arena       loom.Rect
	innerWidth  int
	innerHeight int
	footerY     int
}

func (v *View) effectiveGridSize(cols, rows int) (int, int) {
	mode := snake.RenderMode(v.spec.Rendering.Mode)
	return snake.EffectiveGridSize(
		mode,
		v.spec.Grid.Width,
		v.spec.Grid.Height,
		max(0, cols-arenaBorderCells),
		max(0, rows-canvasHeaderRows-canvasFooterRows-arenaBorderCells),
	)
}

func (v *View) gameplayLayout(cols, rows int, snap snake.Snapshot) gameplayLayout {
	mode := snake.RenderMode(v.spec.Rendering.Mode)
	grid := snake.RenderSnake(mode, snap.Width, snap.Height, nil)
	availableWidth := max(0, cols-arenaBorderCells)
	availableHeight := max(0, rows-canvasHeaderRows-canvasFooterRows-arenaBorderCells)
	innerWidth := min(availableWidth, max(minimumArenaInnerWidth, grid.Width))
	innerHeight := min(availableHeight, max(minimumArenaInnerHeight, grid.Height))
	arena := loom.Rect{
		X: 0,
		Y: canvasHeaderRows,
		W: min(cols, innerWidth+arenaBorderCells),
		H: min(max(0, rows-canvasHeaderRows-canvasFooterRows), innerHeight+arenaBorderCells),
	}
	return gameplayLayout{
		arena:       arena,
		innerWidth:  max(0, arena.W-arenaBorderCells),
		innerHeight: max(0, arena.H-arenaBorderCells),
		footerY:     arena.Y + arena.H,
	}
}
