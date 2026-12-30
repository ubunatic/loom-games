package doom

import (
	"strconv"
	"strings"
	"sync/atomic"
	"time"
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
	queries   atomic.Int64
}

func newPixelMouse() *pixelMouse { return &pixelMouse{changed: make(chan struct{}, 1)} }

const (
	mouseGrabUnset int32 = iota
	mouseGrabOff
	mouseGrabOn
)

// mouseGrabState carries explicit terminal mouse grab requests (on or off) from
// the input reader to the renderer. Because it stores the latest desired state
// atomically rather than queueing toggles on the bounded shortcut channel, a
// full channel can never drop a release or invert parser and renderer state.
type mouseGrabState struct {
	wanted  atomic.Int32
	changed chan struct{}
}

func newMouseGrabState() *mouseGrabState {
	return &mouseGrabState{changed: make(chan struct{}, 1)}
}

func (m *mouseGrabState) request(want bool) {
	if m == nil {
		return
	}
	v := mouseGrabOff
	if want {
		v = mouseGrabOn
	}
	m.wanted.Store(v)
	select {
	case m.changed <- struct{}{}:
	default:
	}
}

func (m *mouseGrabState) take() (want, ok bool) {
	if m == nil {
		return false, false
	}
	switch m.wanted.Swap(mouseGrabUnset) {
	case mouseGrabOff:
		return false, true
	case mouseGrabOn:
		return true, true
	default:
		return false, false
	}
}

// ack consumes one pending post-probe query reply and reports whether it
// matched the latest query.
func (pm *pixelMouse) ack() bool {
	for {
		n := pm.queries.Load()
		if n <= 0 {
			return false
		}
		if pm.queries.CompareAndSwap(n, n-1) {
			return n == 1
		}
	}
}

// edgeState shares whether the game is in active play between the renderer
// (which reads GameStats) and the input reader (which ticks edge turning).
// When Known is false, turning stays allowed.
type edgeState struct {
	blocked atomic.Bool
	playing atomic.Bool // known to be in active play, with no menu open
	resets  atomic.Uint64
}

func (e *edgeState) update(stats GameStats) {
	if e == nil {
		return
	}
	e.blocked.Store(stats.Known && (!stats.Playing || stats.Menu))
	e.playing.Store(stats.Known && stats.Playing && !stats.Menu)
	if stats.Known && !stats.Playing {
		e.resets.Add(1)
	}
}

func (e *edgeState) isBlocked() bool {
	return e != nil && e.blocked.Load()
}

// inPlay is false when the game state is unknown, so that quitting still works.
func (e *edgeState) inPlay() bool {
	return e != nil && e.playing.Load()
}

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

// forgetPointer drops the last position, pending fractions, and queued deltas.
func (p *inputTranslator) forgetPointer() {
	p.position = false
	p.remX, p.remY = 0, 0
	p.pendDX, p.pendDY = 0, 0
	p.edge = edgeTurn{}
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
	if !p.pixel.ack() {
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

const (
	edgeTickInterval = 20 * time.Millisecond
	// A stalled reader turns by at most this much time when it resumes.
	edgeMaxStep = 100 * time.Millisecond
)

// edgeTurn is the state of turning at a side edge; dir is -1, 0 or 1.
type edgeTurn struct {
	dir int
	at  time.Time
	rem float64
}

// trackEdge looks at a pointer movement from p.x to x. Turning starts only when
// the pointer moves outwards into an edge column, and lasts while it stays there.
func (p *inputTranslator) trackEdge(x int, now time.Time) {
	spec := doomSpec.Controls.Mouse.EdgeTurn
	column := x
	if p.pixels {
		column = int(float64(max(x-1, 0))/p.cellW) + 1
	}
	side := 0
	switch {
	case !spec.Enabled || p.mode != "terminal" || p.cols <= 2*spec.Columns:
	case column <= spec.Columns:
		side = -1
	case column > p.cols-spec.Columns:
		side = 1
	}
	if side != 0 && side == p.edge.dir {
		return
	}
	if side == 0 || (x-p.x)*side <= 0 {
		p.edge = edgeTurn{}
		return
	}
	p.edge = edgeTurn{dir: side, at: now}
}

func (p *inputTranslator) syncPauseReset() {
	if p.edgeState == nil {
		return
	}
	if r := p.edgeState.resets.Load(); r != p.pauseReset {
		p.pauseReset = r
		p.paused = false
	}
}

func (p *inputTranslator) edgeBlocked() bool {
	return p.paused || p.edgeState.isBlocked()
}

// tick turns at the spec rate while the pointer rests at an edge.
func (p *inputTranslator) tick(now time.Time) error {
	p.syncPauseReset()
	if p.edge.dir == 0 || !p.mouse {
		return nil
	}
	if p.edgeBlocked() {
		p.edge.at = now
		p.edge.rem = 0
		return nil
	}
	elapsed := now.Sub(p.edge.at)
	if elapsed < edgeTickInterval {
		return nil
	}
	p.edge.at = now
	units := float64(doomSpec.Controls.Mouse.EdgeTurn.Rate*p.edge.dir)*min(elapsed, edgeMaxStep).Seconds() + p.edge.rem
	whole := int(units)
	p.edge.rem = units - float64(whole)
	if whole == 0 {
		return nil
	}
	return p.motion(whole, 0)
}
