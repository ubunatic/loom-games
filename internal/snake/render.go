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

// RenderedGrid is a terminal-cell grid produced from the logical game grid.
// It deliberately contains no loom.Canvas dependency so render modes can have
// different cell geometry without changing game simulation coordinates.
type RenderedGrid struct {
	Width  int
	Height int
	Cells  [][]string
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
func RenderSnake(mode RenderMode, width, height int, body []Point) RenderedGrid {
	switch mode {
	case RenderModeHalfBlock:
		return renderHalfBlock(width, height, body)
	default:
		return renderBraille(width, height, body)
	}
}

// CanvasPoint maps one logical game point to its terminal cell for mode.
func CanvasPoint(mode RenderMode, p Point) Point {
	switch mode {
	case RenderModeHalfBlock:
		return Point{X: p.X, Y: p.Y / 2}
	default:
		return Point{X: p.X / 2, Y: p.Y / 4}
	}
}

func renderHalfBlock(width, height int, body []Point) RenderedGrid {
	g := newRenderedGrid(width, ceilDiv(height, 2))
	occupied := make(map[Point]uint8, len(body))
	for _, p := range body {
		if p.X < 0 || p.X >= width || p.Y < 0 || p.Y >= height {
			continue
		}
		bit := uint8(1)
		if p.Y%2 == 1 {
			bit = 2
		}
		cell := CanvasPoint(RenderModeHalfBlock, p)
		occupied[cell] |= bit
	}
	for cell, bits := range occupied {
		switch bits {
		case 1:
			g.Cells[cell.Y][cell.X] = "▀"
		case 2:
			g.Cells[cell.Y][cell.X] = "▄"
		case 3:
			g.Cells[cell.Y][cell.X] = "█"
		}
	}
	return g
}

func renderBraille(width, height int, body []Point) RenderedGrid {
	g := newRenderedGrid(ceilDiv(width, 2), ceilDiv(height, 4))
	for y := range g.Cells {
		for x := range g.Cells[y] {
			g.Cells[y][x] = "⠀"
		}
	}
	dots := make(map[Point]uint8, len(body))
	for i, p := range body {
		if horizontalSegment(body, i) {
			p.Y &^= 1
		}
		for dy := 0; dy < 2; dy++ {
			for dx := 0; dx < 2; dx++ {
				x, y := p.X+dx, p.Y+dy
				if x < 0 || x >= width || y < 0 || y >= height {
					continue
				}
				cell := Point{X: x / 2, Y: y / 4}
				dots[cell] |= brailleDot(x%2, y%4)
			}
		}
	}
	for cell, bits := range dots {
		g.Cells[cell.Y][cell.X] = string(rune(0x2800 + int(bits)))
	}
	return g
}

func horizontalSegment(body []Point, index int) bool {
	p := body[index]
	for _, neighborIndex := range []int{index - 1, index + 1} {
		if neighborIndex < 0 || neighborIndex >= len(body) {
			continue
		}
		neighbor := body[neighborIndex]
		if neighbor.Y == p.Y && abs(neighbor.X-p.X) == 1 {
			return true
		}
	}
	return false
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func newRenderedGrid(width, height int) RenderedGrid {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	g := RenderedGrid{Width: width, Height: height, Cells: make([][]string, height)}
	for y := range g.Cells {
		g.Cells[y] = make([]string, width)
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
