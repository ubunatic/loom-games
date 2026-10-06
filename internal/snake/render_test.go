package snake_test

import (
	"testing"

	"ubunatic.com/loom-games/internal/snake"
)

func TestRenderersMapSharedGameGridToSameArena(t *testing.T) {
	body := []snake.Point{{X: 69, Y: 35}}
	braille := snake.RenderSnake(snake.RenderModeBraille, brailleGeometry(), 70, 36, body, rendererSymbols())
	halfBlock := snake.RenderSnake(snake.RenderModeHalfBlock, halfBlockGeometry(), 70, 36, body, rendererSymbols())
	if braille.Width != 70 || braille.Height != 18 {
		t.Errorf("Braille geometry = %dx%d, want 70x18", braille.Width, braille.Height)
	}
	if halfBlock.Width != 70 || halfBlock.Height != 18 {
		t.Errorf("half-block geometry = %dx%d, want 70x18", halfBlock.Width, halfBlock.Height)
	}
}

func TestBrailleMapsAdjacentLogicalRowsToOneTerminalCell(t *testing.T) {
	geometry := brailleGeometry()
	top := snake.CanvasPoint(geometry, snake.Point{X: 4, Y: 0})
	bottom := snake.CanvasPoint(geometry, snake.Point{X: 4, Y: 1})
	if top != bottom {
		t.Fatalf("adjacent logical rows map to %v and %v, want one terminal cell", top, bottom)
	}

	grid := snake.RenderSnake(snake.RenderModeBraille, geometry, 70, 36, []snake.Point{{X: 4, Y: 0}, {X: 4, Y: 1}}, rendererSymbols())
	if got := grid.MaskAt(top.X, top.Y); got == 0 {
		t.Error("Braille occupancy mask was empty for adjacent logical rows")
	}
}

func TestHalfBlockOccupancyMaskUsesBothHalves(t *testing.T) {
	grid := snake.RenderSnake(snake.RenderModeHalfBlock, halfBlockGeometry(), 1, 2, []snake.Point{{X: 0, Y: 0}, {X: 0, Y: 1}}, rendererSymbols())
	if got := grid.MaskAt(0, 0); got != 3 {
		t.Errorf("half-block occupancy mask = %b, want 11", got)
	}
}

func TestRenderUsesConfiguredBodySymbol(t *testing.T) {
	grid := snake.RenderSnake(
		snake.RenderModeHalfBlock,
		halfBlockGeometry(),
		1,
		2,
		[]snake.Point{{X: 0, Y: 0}, {X: 0, Y: 1}},
		snake.RenderSymbols{BodyFullCell: "X"},
	)
	if got := grid.CellAt(0, 0); got != "X" {
		t.Fatalf("full body cell = %q, want configured symbol X", got)
	}
}

func brailleGeometry() snake.RenderGeometry {
	return snake.RenderGeometry{TerminalPointsWidth: 2, TerminalPointsHeight: 4, LogicalCellWidth: 2, LogicalCellHeight: 2}
}

func halfBlockGeometry() snake.RenderGeometry {
	return snake.RenderGeometry{TerminalPointsWidth: 1, TerminalPointsHeight: 2, LogicalCellWidth: 1, LogicalCellHeight: 1}
}

func rendererSymbols() snake.RenderSymbols {
	return snake.RenderSymbols{BodyFullCell: "█", HalfUpper: "▀", HalfLower: "▄", BrailleBase: "⠀"}
}
