package tui

import (
	"ubunatic.com/loom"
	"ubunatic.com/loom-games/internal/snake"
)

const (
	canvasHeaderRows = 1
	canvasFooterRows = 1
	arenaBorderCells = 2
)

type gameplayLayout struct {
	arena       loom.Rect
	innerWidth  int
	innerHeight int
	footerY     int
}

func (v *View) effectiveGridSize(cols, rows int) (int, int) {
	mode := v.renderingMode()
	logicalWidth, logicalHeight := snake.LogicalGridCapacity(
		mode.geometry,
		max(0, cols-arenaBorderCells),
		max(0, rows-canvasHeaderRows-canvasFooterRows-arenaBorderCells),
	)
	return snake.EffectiveGridSize(
		v.spec.Grid.Width,
		v.spec.Grid.Height,
		logicalWidth,
		logicalHeight,
	)
}

func (v *View) gameplayLayout(cols, rows int, snap snake.Snapshot) gameplayLayout {
	mode := v.renderingMode()
	grid := snake.RenderSnake(snake.RenderMode(mode.Name), mode.geometry, snap.Width, snap.Height, nil, v.renderSymbols())
	availableWidth := max(0, cols-arenaBorderCells)
	availableHeight := max(0, rows-canvasHeaderRows-canvasFooterRows-arenaBorderCells)
	innerWidth := min(availableWidth, max(0, grid.Width))
	innerHeight := min(availableHeight, max(0, grid.Height))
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
