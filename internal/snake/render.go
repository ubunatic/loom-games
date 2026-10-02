package snake

import "strings"

// RenderMode identifies a terminal-cell encoding for the logical game grid.
type RenderMode string

const (
	// RenderModeBraille draws each logical point as a two-dot-wide stroke.
	RenderModeBraille RenderMode = "braille"
	// RenderModeHalfBlock draws each logical point as one half-block pixel.
	RenderModeHalfBlock RenderMode = "half-block"
)

// RenderGeometry describes how a logical game cell maps to terminal-cell pixels.
type RenderGeometry struct {
	TerminalPointsWidth  int
	TerminalPointsHeight int
	LogicalCellWidth     int
	LogicalCellHeight    int
}

// RenderSymbols configures game-owned glyphs used by renderer cells.
type RenderSymbols struct {
	BodyFullCell string
	HalfUpper    string
	HalfLower    string
	BrailleBase  string
}

// RenderedGrid is a terminal-cell grid produced from the logical game grid.
// It deliberately contains no loom.Canvas dependency so render modes can have
// different cell geometry without changing game simulation coordinates.
type RenderedGrid struct {
	Width  int
	Height int
	Cells  [][]string
	Masks  [][]uint8
}

// MaskAt returns the renderer-specific occupancy mask for a terminal cell.
// Half-block uses one bit per vertical half; Braille uses one bit per dot.
func (g RenderedGrid) MaskAt(x, y int) uint8 {
	if x < 0 || x >= g.Width || y < 0 || y >= g.Height {
		return 0
	}
	return g.Masks[y][x]
}

// LogicalGridCapacity returns the number of logical game points that fit in a
// terminal-cell area for the configured rendering geometry.
func LogicalGridCapacity(geometry RenderGeometry, width, height int) (int, int) {
	width = max(0, width)
	height = max(0, height)
	return width * geometry.TerminalPointsWidth / geometry.LogicalCellWidth,
		height * geometry.TerminalPointsHeight / geometry.LogicalCellHeight
}

// CellAt returns the glyph at a terminal-cell coordinate, or a blank for an
// out-of-range coordinate.
func (g RenderedGrid) CellAt(x, y int) string {
	if x < 0 || x >= g.Width || y < 0 || y >= g.Height {
		return " "
	}
	return g.Cells[y][x]
}

// Row returns one terminal row as a string, or an empty string if y is out of range.
func (g RenderedGrid) Row(y int) string {
	if y < 0 || y >= g.Height {
		return ""
	}
	return strings.Join(g.Cells[y], "")
}

// RenderSnake maps a logical snake body onto terminal cells using mode.
func RenderSnake(mode RenderMode, geometry RenderGeometry, width, height int, body []Point, symbols RenderSymbols) RenderedGrid {
	switch mode {
	case RenderModeHalfBlock:
		return renderHalfBlock(geometry, width, height, body, symbols)
	default:
		return renderBraille(geometry, width, height, body, symbols)
	}
}

// CanvasPoint maps one logical game point to its terminal cell for geometry.
func CanvasPoint(geometry RenderGeometry, p Point) Point {
	return Point{
		X: p.X * geometry.LogicalCellWidth / geometry.TerminalPointsWidth,
		Y: p.Y * geometry.LogicalCellHeight / geometry.TerminalPointsHeight,
	}
}

func renderHalfBlock(geometry RenderGeometry, width, height int, body []Point, symbols RenderSymbols) RenderedGrid {
	g := newRenderedGrid(
		ceilDiv(width*geometry.LogicalCellWidth, geometry.TerminalPointsWidth),
		ceilDiv(height*geometry.LogicalCellHeight, geometry.TerminalPointsHeight),
	)
	for _, p := range body {
		if p.X < 0 || p.X >= width || p.Y < 0 || p.Y >= height {
			continue
		}
		bit := uint8(1)
		if (p.Y*geometry.LogicalCellHeight)%geometry.TerminalPointsHeight == 1 {
			bit = 2
		}
		cell := CanvasPoint(geometry, p)
		g.Masks[cell.Y][cell.X] |= bit
	}
	for y := range g.Cells {
		for x, bits := range g.Masks[y] {
			switch bits {
			case 1:
				g.Cells[y][x] = symbols.HalfUpper
			case 2:
				g.Cells[y][x] = symbols.HalfLower
			case 3:
				g.Cells[y][x] = symbols.BodyFullCell
			}
		}
	}
	return g
}

func renderBraille(geometry RenderGeometry, width, height int, body []Point, symbols RenderSymbols) RenderedGrid {
	g := newRenderedGrid(
		ceilDiv(width*geometry.LogicalCellWidth, geometry.TerminalPointsWidth),
		ceilDiv(height*geometry.LogicalCellHeight, geometry.TerminalPointsHeight),
	)
	for y := range g.Cells {
		for x := range g.Cells[y] {
			g.Cells[y][x] = symbols.BrailleBase
		}
	}
	for _, p := range body {
		for dy := 0; dy < geometry.LogicalCellHeight; dy++ {
			for dx := 0; dx < geometry.LogicalCellWidth; dx++ {
				x := p.X*geometry.LogicalCellWidth + dx
				y := p.Y*geometry.LogicalCellHeight + dy
				if x < 0 || x >= width*geometry.LogicalCellWidth || y < 0 || y >= height*geometry.LogicalCellHeight {
					continue
				}
				cell := Point{X: x / geometry.TerminalPointsWidth, Y: y / geometry.TerminalPointsHeight}
				g.Masks[cell.Y][cell.X] |= brailleDot(x%geometry.TerminalPointsWidth, y%geometry.TerminalPointsHeight)
			}
		}
	}
	for y := range g.Cells {
		for x, bits := range g.Masks[y] {
			if bits != 0 {
				if bits == 0xff {
					g.Cells[y][x] = symbols.BodyFullCell
				} else {
					g.Cells[y][x] = string([]rune(symbols.BrailleBase)[0] + rune(bits))
				}
			}
		}
	}
	return g
}

func newRenderedGrid(width, height int) RenderedGrid {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	g := RenderedGrid{Width: width, Height: height, Cells: make([][]string, height), Masks: make([][]uint8, height)}
	for y := range g.Cells {
		g.Cells[y] = make([]string, width)
		g.Masks[y] = make([]uint8, width)
		for x := range g.Cells[y] {
			g.Cells[y][x] = " "
		}
	}
	return g
}

func ceilDiv(n, divisor int) int {
	return (n + divisor - 1) / divisor
}

func brailleDot(x, y int) uint8 {
	bits := [4][2]uint8{
		{1, 8},
		{2, 16},
		{4, 32},
		{64, 128},
	}
	return bits[y][x]
}
