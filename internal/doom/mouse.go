package doom

import (
	"strconv"
	"strings"
	"sync/atomic"
)

// SGR-Pixels (private mode 1016) is the 1006 report format with pixel
// coordinates. It is used only after the terminal answers a DECRQM query.
// See docs/LoomDoom.md, "Playing over SSH", for the sources.
const (
	pixelQuery   = "\x1b[?1016$p"
	pixelEnable  = "\x1b[?1016h"
	pixelDisable = "\x1b[?1016l"
)

// pixelMouse is shared between the input reader, which parses the reply, and
// the renderer, which owns the terminal's mouse modes.
type pixelMouse struct {
	supported atomic.Bool
	changed   chan struct{}
}

func newPixelMouse() *pixelMouse { return &pixelMouse{changed: make(chan struct{}, 1)} }

// winSize is the terminal size in cells and, if the terminal reports it, pixels.
type winSize struct{ cols, rows, width, height int }

func (w winSize) cell() (width, height float64, ok bool) {
	if w.cols <= 0 || w.rows <= 0 || w.width < w.cols || w.height < w.rows {
		return 0, 0, false
	}
	return float64(w.width) / float64(w.cols), float64(w.height) / float64(w.rows), true
}

// resize adopts a new terminal size. Earlier pointer positions no longer mean
// anything afterwards.
func (p *inputTranslator) resize(size winSize) {
	if size == p.size || size.cols <= 0 || size.rows <= 0 {
		return
	}
	if p.size != (winSize{}) {
		p.forgetPointer()
	}
	p.size = size
	p.cols, p.rows = size.cols, size.rows
	// Keep the last known cell size if a resize stops reporting pixels.
	if w, h, ok := size.cell(); ok {
		p.cellW, p.cellH = w, h
	}
}

// forgetPointer drops the last position and pending fractions.
func (p *inputTranslator) forgetPointer() {
	p.position = false
	p.remX, p.remY = 0, 0
}

// modeReport handles DECRPM, "CSI ? Ps ; Pm $ y". The first 1016 report
// answers the startup probe (1 set, 2 reset: both mean supported). Each later
// one follows an enable request: the terminal sends it after its last cell
// report, so pixel units start exactly there.
func (p *inputTranslator) modeReport(seq string) {
	mode, value, ok := strings.Cut(strings.TrimSuffix(strings.TrimPrefix(seq, "\x1b[?"), "$y"), ";")
	if !ok || mode != "1016" || p.pixel == nil {
		return
	}
	state, err := strconv.Atoi(value)
	if err != nil {
		return
	}
	if !p.probed {
		p.probed = true
		if (state == 1 || state == 2) && p.cellW > 0 && p.cellH > 0 {
			p.pixel.supported.Store(true)
			select {
			case p.pixel.changed <- struct{}{}:
			default:
			}
		}
		return
	}
	if state == 1 && p.mouse && p.pixel.supported.Load() && !p.pixels {
		p.pixels = true
		p.forgetPointer()
	}
}

// pointerDelta converts movement since the last report into Doom mouse units.
// A cell step is worth sensitivity() units in both report formats.
func (p *inputTranslator) pointerDelta(x, y int) (dx, dy int) {
	scale := p.sensitivity()
	if !p.pixels {
		return (x - p.x) * scale, (y - p.y) * scale
	}
	fx := float64((x-p.x)*scale)/p.cellW + p.remX
	fy := float64((y-p.y)*scale)/p.cellH + p.remY
	dx, dy = int(fx), int(fy)
	p.remX, p.remY = fx-float64(dx), fy-float64(dy)
	return dx, dy
}
