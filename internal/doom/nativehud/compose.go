package nativehud

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

// SpanKind classifies the origin of a dirty horizontal terminal span so tests
// and metrics can verify that scene/face updates never repaint unchanged HUD cells.
type SpanKind int

const (
	SpanScene SpanKind = iota
	SpanHUD
	SpanFace
)

// Span is a contiguous horizontal run of terminal cells to write at (Row, Col).
type Span struct {
	Row   int
	Col   int
	Kind  SpanKind
	Cells []Cell
}

// FrameStats summarizes the dirty spans emitted by Compositor.Compose.
type FrameStats struct {
	Spans      int
	Bytes      int
	SceneCells int
	HUDCells   int
	FaceCells  int
	FullRedraw bool
}

// Compositor composites a centered native HUD grid over a viewport scene grid
// and emits only changed contiguous spans split by region (scene / HUD / face).
type Compositor struct {
	cols, rows int
	hudX, hudY int
	hudW, hudH int
	faceX0     int
	faceX1     int
	faceY0     int
	faceY1     int
	active     bool

	valid     bool
	prevCells [][]Cell
	prevKind  [][]SpanKind
}

// NewCompositor creates a Compositor for a viewport of cols x rows cells.
func NewCompositor(cols, rows int) *Compositor {
	return &Compositor{cols: cols, rows: rows}
}

// Invalidate forces the next Compose call to emit a full redraw of the viewport.
func (cp *Compositor) Invalidate() {
	cp.valid = false
	cp.prevCells = nil
	cp.prevKind = nil
}

// Resize updates the viewport dimensions and invalidates cached frame state.
func (cp *Compositor) Resize(cols, rows int) {
	if cp.cols == cols && cp.rows == rows {
		return
	}
	cp.cols = cols
	cp.rows = rows
	cp.Invalidate()
}

// Place computes the centered HUD rectangle inside the viewport using the
// spec's face interior bounds for region splitting. Returns false if the HUD
// does not fit in the viewport.
func (cp *Compositor) Place(r *Renderer, active bool) bool {
	if !active || r == nil || cp.cols < r.cols || cp.rows < r.rows {
		if cp.active {
			cp.active = false
			cp.Invalidate()
		}
		return false
	}
	hudX := (cp.cols - r.cols) / 2
	hudY := cp.rows - r.rows
	faceSpan := r.panels["face"]
	in := r.spec.Face.Interior
	fx0 := hudX + faceSpan.x0/2 + in[0]
	fx1 := hudX + faceSpan.x0/2 + in[2]
	fy0 := hudY + in[1]
	fy1 := hudY + in[3]

	if !cp.active || cp.hudX != hudX || cp.hudY != hudY || cp.hudW != r.cols || cp.hudH != r.rows {
		cp.Invalidate()
	}
	cp.hudX, cp.hudY, cp.hudW, cp.hudH = hudX, hudY, r.cols, r.rows
	cp.faceX0, cp.faceX1, cp.faceY0, cp.faceY1 = fx0, fx1, fy0, fy1
	cp.active = true
	return true
}

func (cp *Compositor) kindAt(r, c int) SpanKind {
	if !cp.active {
		return SpanScene
	}
	if r < cp.hudY || r >= cp.hudY+cp.hudH || c < cp.hudX || c >= cp.hudX+cp.hudW {
		return SpanScene
	}
	if r >= cp.faceY0 && r < cp.faceY1 && c >= cp.faceX0 && c < cp.faceX1 {
		return SpanFace
	}
	return SpanHUD
}

// Compose merges scene (viewport-sized) with hud (when active), diffs against
// the previous composited frame, and returns only dirty contiguous spans split
// at scene/HUD/face boundaries.
func (cp *Compositor) Compose(scene [][]Cell, hud *Grid) ([]Span, FrameStats) {
	var stats FrameStats
	fullRedraw := !cp.valid
	stats.FullRedraw = fullRedraw

	cur := make([][]Cell, cp.rows)
	curKind := make([][]SpanKind, cp.rows)
	for r := 0; r < cp.rows; r++ {
		row := make([]Cell, cp.cols)
		krow := make([]SpanKind, cp.cols)
		if r < len(scene) {
			copy(row, scene[r])
		}
		for c := 0; c < cp.cols; c++ {
			krow[c] = cp.kindAt(r, c)
		}
		if cp.active && hud != nil && r >= cp.hudY && r < cp.hudY+cp.hudH {
			hr := r - cp.hudY
			if hr < len(hud.Cells) {
				copy(row[cp.hudX:cp.hudX+cp.hudW], hud.Cells[hr])
			}
		}
		cur[r] = row
		curKind[r] = krow
	}

	var spans []Span
	for r := 0; r < cp.rows; r++ {
		c := 0
		for c < cp.cols {
			dirty := fullRedraw || cur[r][c] != cp.prevCells[r][c] || curKind[r][c] != cp.prevKind[r][c]
			if !dirty {
				c++
				continue
			}
			kind := curKind[r][c]
			start := c
			c++
			for c < cp.cols && curKind[r][c] == kind {
				d := fullRedraw || cur[r][c] != cp.prevCells[r][c] || curKind[r][c] != cp.prevKind[r][c]
				if !d {
					break
				}
				c++
			}
			seg := make([]Cell, c-start)
			copy(seg, cur[r][start:c])
			spans = append(spans, Span{Row: r, Col: start, Kind: kind, Cells: seg})
			switch kind {
			case SpanScene:
				stats.SceneCells += len(seg)
			case SpanHUD:
				stats.HUDCells += len(seg)
			case SpanFace:
				stats.FaceCells += len(seg)
			}
		}
	}

	cp.prevCells = cur
	cp.prevKind = curKind
	cp.valid = true
	stats.Spans = len(spans)
	return spans, stats
}

// EncodeSpans serializes dirty spans to ANSI truecolor escape sequences with
// 1-based cursor positioning and per-span SGR deduplication.
func EncodeSpans(spans []Span) string {
	if len(spans) == 0 {
		return ""
	}
	var b strings.Builder
	for _, sp := range spans {
		b.WriteString("\x1b[")
		b.WriteString(strconv.Itoa(sp.Row + 1))
		b.WriteByte(';')
		b.WriteString(strconv.Itoa(sp.Col + 1))
		b.WriteByte('H')

		var curFG, curBG color.RGBA
		curBold := false
		hasStyle := false
		for _, cell := range sp.Cells {
			if !hasStyle || cell.Bold != curBold || cell.FG != curFG || cell.BG != curBG {
				b.WriteString("\x1b[")
				first := true
				add := func(s string) {
					if !first {
						b.WriteByte(';')
					}
					b.WriteString(s)
					first = false
				}
				if !hasStyle || cell.Bold != curBold {
					if cell.Bold {
						add("1")
					} else if hasStyle {
						add("22")
					}
					curBold = cell.Bold
				}
				if !hasStyle || cell.FG != curFG {
					add(fmt.Sprintf("38;2;%d;%d;%d", cell.FG.R, cell.FG.G, cell.FG.B))
					curFG = cell.FG
				}
				if !hasStyle || cell.BG != curBG {
					add(fmt.Sprintf("48;2;%d;%d;%d", cell.BG.R, cell.BG.G, cell.BG.B))
					curBG = cell.BG
				}
				b.WriteByte('m')
				hasStyle = true
			}
			glyph := cell.Glyph
			if glyph == 0 {
				glyph = ' '
			}
			b.WriteRune(glyph)
		}
	}
	b.WriteString("\x1b[0m")
	return b.String()
}
