package doom

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"math/bits"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
	"ubunatic.com/cati/v1/core"
	"ubunatic.com/cati/v1/halfblock"
	"ubunatic.com/cati/v1/quadblock"
	"ubunatic.com/cati/v1/sextant"
	"ubunatic.com/loom"
	"ubunatic.com/loom-games/internal/doom/nativehud"
	"ubunatic.com/loom-games/internal/spec"
)

// RenderMode selects how source pixels are grouped into a terminal cell.
type RenderMode string

const (
	RenderHalf RenderMode = "half"
	RenderQuad RenderMode = "quad"
	RenderSix  RenderMode = "six"
)

// ColorMode selects the framebuffer palette.
type ColorMode string

var doomSpec = func() spec.DoomSpec {
	s, err := spec.LoadDoomSpec()
	if err != nil {
		panic(err)
	}
	return s
}()

func defaultRenderMode() RenderMode { return RenderMode(doomSpec.Runtime.RenderMode.Default) }
func defaultScaleMode() ScaleMode   { return ScaleMode(doomSpec.Runtime.Scale.Default) }
func defaultColorMode() ColorMode   { return ColorMode(doomSpec.Runtime.Palette.Default) }
func validFPS(fps int) bool {
	return fps >= doomSpec.Runtime.FPS.Minimum && fps <= doomSpec.Runtime.FPS.Maximum
}

const (
	ColorTrueColor ColorMode = "truecolor"
	ColorGray256   ColorMode = "gray256"
	ColorGray16    ColorMode = "gray16"
	ColorMono      ColorMode = "mono"
)

// RowUpdateMode selects how terminal rows are updated during rendering.
type RowUpdateMode string

const (
	RowUpdateFull            RowUpdateMode = "full"
	RowUpdateIncremental     RowUpdateMode = "incremental"
	RowUpdateFullIncremental RowUpdateMode = "full-incremental"
)

// ScaleMode selects the viewport scaling algorithm.
type ScaleMode string

const (
	ScaleSafe      ScaleMode = "safe"
	ScaleScaled    ScaleMode = "scaled"
	ScaleFullWidth ScaleMode = "fullwidth"
)

// paletteRGB converts a pixel using rounded linear luminance. The ordered
// 4x4 Bayer thresholds stay anchored to scaled pixels to avoid temporal flicker.
func paletteRGB(r, g, b byte, mode ColorMode, x, y int) (byte, byte, byte) {
	if mode == "" {
		mode = defaultColorMode()
	}
	if mode == ColorTrueColor {
		return r, g, b
	}
	luma := (299*int(r) + 587*int(g) + 114*int(b) + 500) / 1000
	switch mode {
	case ColorGray16:
		luma = ((luma + 8) / 17) * 17
	case ColorMono:
		bayer := [4][4]int{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}
		if luma*32 > (2*bayer[y%4][x%4]+1)*255 {
			luma = 255
		} else {
			luma = 0
		}
	}
	v := byte(luma)
	return v, v, v
}

// Renderer writes fitted frames to a terminal.
type Renderer struct {
	Out *os.File
	// In supplies session hotkeys; nil uses terminal stdin.
	In   *os.File
	Mode RenderMode
	// InputMode selects terminal protocol behavior independently of glyph rendering.
	InputMode string
	Color     ColorMode
	Scale     ScaleMode
	ClearMode string
	Debug     bool
	NativeHUD bool
	Capture   *CaptureDiagnostics
	// Notice is a short line kept on its own status row while the game runs.
	Notice string
	// CaptureFallback, if set, replaces capture with terminal mode when the
	// helper cannot start, and is shown as the notice.
	CaptureFallback string
	// SpaceShoots makes Space fire, not use, during terminal play.
	SpaceShoots bool
	// SSH marks a session started from an SSH login.
	SSH bool
	// NativeResize sends exact terminal subpixel resize events to goom.
	NativeResize bool
	// Hint is added to the terminal-mode status line when there is room.
	Hint      string
	keyboard  *keyboardCheck
	pixel     *pixelMouse
	mouseGrab *mouseGrabState
	edgeState *edgeState
	keys      <-chan int
	input     *inputQueue
	writer    *terminalWriter // shared with the session; nil creates one
}

// terminalPointerShape tracks the one OSC 22 shape pushed for a terminal grab.
// Push/pop preserves the user's configured pointer shape when supported.
type terminalPointerShape struct {
	pushed bool
}

func (s *terminalPointerShape) transition(inputMode string, grabbed bool) string {
	if inputMode != "terminal" || grabbed == s.pushed {
		return ""
	}
	if grabbed {
		s.pushed = true
		return "\x1b]22;>default\x1b\\"
	}
	s.pushed = false
	return "\x1b]22;<\x1b\\"
}

func (s *terminalPointerShape) cleanup(inputMode string) string {
	if inputMode != "terminal" || !s.pushed {
		return ""
	}
	s.pushed = false
	return "\x1b]22;<\x1b\\"
}

type viewport struct {
	width, height, cols, rows, left, top int
}

// safeViewport fits the Doom display in character cells, independently of the
// renderer's subpixels. With roughly 1:2 terminal cells, 160x50 cells gives the
// same visual aspect as the 320x200 framebuffer (including Doom's pixel aspect).
func safeViewport(width, height, cols, rows, x, y int) viewport {
	// Keep classic 320x200 / 320x240 sizing in safeViewport; widescreen or
	// scaled frames fit directly to the terminal viewport.
	if width != FrameWidth || (height != FrameHeight && height != 240) {
		return viewport{}
	}
	if width < 80 || height < 50 {
		return viewport{}
	}
	for _, c := range []int{320, 160, 80} {
		r := c * 50 / 160
		if c <= cols && r <= rows {
			return viewport{c * x, r * y, c, r, (cols - c) / 2, (rows - r) / 2}
		}
	}
	return viewport{}
}

// CellSubpixels returns the subpixel grid (width, height) per terminal cell.
func CellSubpixels(mode RenderMode) (int, int) {
	switch mode {
	case RenderHalf:
		return 1, 2
	case RenderQuad:
		return 2, 2
	default:
		return 2, 3
	}
}

func clampExactSize(w, h int) (int, int) {
	return min(max(w, 64), 2048), min(max(h, 48), 2048)
}

func fitViewport(width, height, cols, rows int, mode RenderMode) viewport {
	if mode == "" {
		mode = defaultRenderMode()
	}
	x, y := 2, 3
	switch mode {
	case RenderHalf:
		x, y = 1, 2
	case RenderQuad:
		x, y = 2, 2
	case RenderSix:
		x, y = 2, 3
	default:
		return viewport{}
	}
	if width <= 0 || height <= 0 || cols <= 0 || rows <= 0 {
		return viewport{}
	}
	if v := safeViewport(width, height, cols, rows, x, y); v.cols != 0 {
		return v
	}
	w, h := 0, 0
	if x == 1 && (width+1)/2 <= cols && (height+1)/2 <= rows {
		// For smaller images, average horizontal pairs while retaining
		// source scanlines and any partial bottom cell.
		w, h = (width+1)/2, height
	} else if x == 2 && y == 2 {
		// Prefer native subpixels, then the integer 2:1 reduction.
		for _, divisor := range []int{1, 2} {
			cw, ch := (width+divisor-1)/divisor, (height+divisor-1)/divisor
			if (cw+x-1)/x <= cols && (ch+y-1)/y <= rows {
				w, h = cw, ch
				break
			}
		}
	} else if x == 2 && y == 3 {
		for _, divisor := range []int{1, 2} {
			cw, ch := (width+divisor-1)/divisor, (height+divisor-1)/divisor
			if (cw+x-1)/x <= cols && (ch+y-1)/y <= rows {
				w, h = cw, ch
				break
			}
		}
	}
	if w == 0 {
		scale := min(1.0, float64(cols)*float64(x)/float64(width), float64(rows)*float64(y)/float64(height))
		w = max(1, int(math.Floor(float64(width)*scale)))
		h = max(1, int(math.Floor(float64(height)*scale)))
	}
	c, r := (w+x-1)/x, (h+y-1)/y
	return viewport{w, h, c, r, (cols - c) / 2, (rows - r) / 2}
}

// scaleFrame area-averages source pixels and composites alpha over black.
// Complete opaque cell blocks also keep partial bottom rows off terminal defaults.
type subSpan struct {
	start  int
	end    int
	wStart int
}

func scaleFrame(frame Frame, v viewport, mode RenderMode) *image.RGBA {
	x, y := 2, 3
	if mode == RenderHalf {
		x, y = 1, 2
	} else if mode == RenderQuad {
		x, y = 2, 2
	}
	img := image.NewRGBA(image.Rect(0, 0, v.cols*x, v.rows*y))
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	sx, sy := float64(frame.Width)/float64(v.width), float64(frame.Height)/float64(v.height)

	const inv255 = 1.0 / 255.0

	xSpans := make([]subSpan, v.width)
	xWeights := make([]float64, 0, v.width+frame.Width)
	for dx := 0; dx < v.width; dx++ {
		x0, x1 := float64(dx)*sx, float64(dx+1)*sx
		ixStart := int(x0)
		ixEnd := min(frame.Width, int(math.Ceil(x1)))
		xSpans[dx] = subSpan{
			start:  ixStart,
			end:    ixEnd,
			wStart: len(xWeights),
		}
		invX := (1.0 / (x1 - x0)) * inv255
		for ix := ixStart; ix < ixEnd; ix++ {
			wx := (min(x1, float64(ix+1)) - max(x0, float64(ix))) * invX
			xWeights = append(xWeights, wx)
		}
	}

	ySpans := make([]subSpan, v.height)
	yWeights := make([]float64, 0, v.height+frame.Height)
	for dy := 0; dy < v.height; dy++ {
		y0, y1 := float64(dy)*sy, float64(dy+1)*sy
		iyStart := int(y0)
		iyEnd := min(frame.Height, int(math.Ceil(y1)))
		ySpans[dy] = subSpan{
			start:  iyStart,
			end:    iyEnd,
			wStart: len(yWeights),
		}
		invY := 1.0 / (y1 - y0)
		for iy := iyStart; iy < iyEnd; iy++ {
			wy := (min(y1, float64(iy+1)) - max(y0, float64(iy))) * invY
			yWeights = append(yWeights, wy)
		}
	}

	for dy := 0; dy < v.height; dy++ {
		yspan := ySpans[dy]
		yWeightsSub := yWeights[yspan.wStart : yspan.wStart+(yspan.end-yspan.start)]
		iyStart := yspan.start
		rowOffset := dy * img.Stride

		for dx := 0; dx < v.width; dx++ {
			xspan := xSpans[dx]
			xWeightsSub := xWeights[xspan.wStart : xspan.wStart+(xspan.end-xspan.start)]
			ixStart := xspan.start

			var sum0, sum1, sum2 float64

			for i, wy := range yWeightsSub {
				frameRowOffset := (iyStart + i) * frame.Width
				for j, wx := range xWeightsSub {
					weight := wy * wx
					pIdx := (frameRowOffset + ixStart + j) * 4
					p := frame.Pixels[pIdx : pIdx+4]

					alphaWeight := float64(p[3]) * weight
					sum0 += float64(p[0]) * alphaWeight
					sum1 += float64(p[1]) * alphaWeight
					sum2 += float64(p[2]) * alphaWeight
				}
			}

			pixIdx := rowOffset + dx*4
			// Fractional sextant boundaries can put exact half ties just
			// below .5; discard that floating-point noise before rounding.
			img.Pix[pixIdx+0] = byte(math.Round(sum0 + 1e-9))
			img.Pix[pixIdx+1] = byte(math.Round(sum1 + 1e-9))
			img.Pix[pixIdx+2] = byte(math.Round(sum2 + 1e-9))
		}
	}
	return img
}

const blackBackground = "\x1b[0m\x1b[48;2;0;0;0m"

func blackRow(cols int) string {
	return blackBackground + strings.Repeat(" ", cols) + "\x1b[0m"
}

// RenderRows fits and centers the frame on a fully padded black terminal canvas.
func RenderRows(frame Frame, cols, rows int, mode RenderMode) []string {
	if mode == "" {
		mode = defaultRenderMode()
	}
	return renderRows(frame, cols, rows, mode, fitViewport(frame.Width, frame.Height, cols, rows, mode), defaultColorMode())
}

func renderRows(frame Frame, cols, rows int, mode RenderMode, v viewport, palette ColorMode) []string {
	return renderRowsWithScene(frame, cols, rows, mode, v, palette, nil)
}

// renderRowsWithScene can retain the scaled scene for post-render overlays.
func renderRowsWithScene(frame Frame, cols, rows int, mode RenderMode, v viewport, palette ColorMode, scene **image.RGBA) []string {
	if mode == "" {
		mode = defaultRenderMode()
	}
	if frame.Width <= 0 || frame.Height <= 0 || frame.Width > len(frame.Pixels)/4/frame.Height || cols <= 0 || rows <= 0 {
		return nil
	}
	if v.cols == 0 {
		return nil
	}
	img := scaleFrame(frame, v, mode)
	if palette == "" {
		palette = defaultColorMode()
	}
	if palette != ColorTrueColor {
		for y := 0; y < v.height; y++ {
			for x := 0; x < v.width; x++ {
				p := img.Pix[y*img.Stride+x*4:]
				p[0], p[1], p[2] = paletteRGB(p[0], p[1], p[2], palette, x, y)
			}
		}
	}
	if scene != nil {
		*scene = img
	}
	var grid *core.Grid
	var err error
	switch mode {
	case RenderHalf:
		grid, err = halfblock.RenderToGrid(img, 0, halfblock.Options{})
	case RenderQuad:
		grid, err = quadblock.RenderToGrid(img, 0, quadblock.Options{})
	case RenderSix:
		if os.Getenv("LOOM_DOOM_FASTPATH") != "0" {
			grid = renderSextantFast(img)
		} else {
			grid, err = sextant.RenderToGrid(img, 0, sextant.Options{})
		}
	default:
		return nil
	}
	if err != nil {
		return nil
	}
	out := make([]string, rows)
	for y := range out {
		out[y] = blackRow(cols)
	}
	for y, cells := range grid.Cells {
		var b strings.Builder
		b.WriteString(blackBackground)
		b.WriteString(strings.Repeat(" ", v.left))
		for _, c := range cells {
			// Block renderers may average cluster colors; keep their ANSI
			// output on the selected ramp (mono clusters are already binary).
			if palette == ColorGray16 {
				c.Fg.R, c.Fg.G, c.Fg.B = paletteRGB(c.Fg.R, c.Fg.G, c.Fg.B, palette, 1, 0)
				c.Bg.R, c.Bg.G, c.Bg.B = paletteRGB(c.Bg.R, c.Bg.G, c.Bg.B, palette, 1, 0)
			}
			b.WriteString(blackBackground)
			if c.HasFg {
				fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm", c.Fg.R, c.Fg.G, c.Fg.B)
			}
			if c.HasBg {
				fmt.Fprintf(&b, "\x1b[48;2;%d;%d;%dm", c.Bg.R, c.Bg.G, c.Bg.B)
			}
			b.WriteRune(c.Ch)
			b.WriteString("\x1b[0m")
		}
		b.WriteString(blackBackground)
		b.WriteString(strings.Repeat(" ", cols-v.left-grid.Width))
		b.WriteString("\x1b[0m")
		out[v.top+y] = b.String()
	}
	return out
}

// Run renders frames until ctx is canceled, skipping uninitialized or torn samples.
func (r Renderer) Run(ctxDone <-chan struct{}, reader *SHMReader, fps int) (result error) {
	if !validFPS(fps) {
		return fmt.Errorf("frame rate must be between %d and %d", doomSpec.Runtime.FPS.Minimum, doomSpec.Runtime.FPS.Maximum)
	}
	if r.Out == nil {
		r.Out = os.Stdout
	}
	writer := r.writer
	if writer == nil {
		writer = &terminalWriter{out: r.Out}
	}
	var pointerShape terminalPointerShape
	isTerm := term.IsTerminal(int(r.Out.Fd()))
	defer func() {
		seq := mouseTracking(false) + pointerShape.cleanup(r.InputMode)
		if isTerm {
			// Same sequence loom.RawScreen.Close emits, combined into a single
			// bounded write so reset order holds and exit cannot hang on a dead PTY.
			seq += "\x1b[?7h\x1b[?25h\n"
		}
		// Queued behind a frame write still in progress, never inside it.
		result = errors.Join(result, writer.writeBounded(seq, terminalExitWriteTimeout))
	}()
	// Every write returns as soon as ctxDone closes, even on a dead link.
	write := func(s string) error {
		if s == "" {
			return nil
		}
		return writer.write(ctxDone, s)
	}
	defer func() {
		if errors.Is(result, errStopped) {
			result = nil
		}
	}()
	if isTerm {
		// Hide the cursor and disable auto-wrap, as loom.OpenRawScreen does.
		if err := write("\x1b[?25l\x1b[?7l"); err != nil {
			return err
		}
	}
	state := renderState{mode: r.Mode, color: r.Color, scale: r.Scale, clearMode: r.ClearMode, debug: r.Debug, info: r.Debug, capture: r.Capture, input: r.input, notice: r.Notice, hint: r.Hint, keyboard: r.keyboard, terminalMouse: r.InputMode == "terminal" && r.input != nil, started: time.Now(), updateMode: RowUpdateFullIncremental, incremental: true, pipeline: [3]float64{-1, -1, -1}}
	if r.NativeHUD || nativeHUDEnabled() {
		if nh, err := newNativeHUDRenderer(); err == nil {
			state.nativeHUD = nh
		}
		if nf, err := newNativeFontRenderer(); err == nil {
			state.nativeFonts = nf
		}
	}
	if state.mode == "" {
		state.mode = defaultRenderMode()
	}
	if r.Capture != nil {
		// Report clicks (no motion) so a click in the terminal can regrab.
		if err := write("\x1b[?1000h\x1b[?1006h"); err != nil {
			return err
		}
	} else if r.InputMode == "terminal" && r.input != nil {
		// Click reports stay in SGR format while all-motion reporting is released.
		if err := write(terminalMouseTracking(false)); err != nil {
			return err
		}
	}
	if state.scale == "" {
		state.scale = defaultScaleMode()
	}
	if state.color == "" {
		state.color = defaultColorMode()
	}
	if state.clearMode == "" {
		state.clearMode = doomSpec.Runtime.ClearMode.Default
	}
	period := time.Second / time.Duration(fps)
	ticker := time.NewTicker(period)
	defer ticker.Stop()
	var pixelChanged chan struct{}
	if r.pixel != nil {
		pixelChanged = r.pixel.changed
	}
	var mouseGrabChanged chan struct{}
	if r.mouseGrab != nil {
		mouseGrabChanged = r.mouseGrab.changed
	}
	for {
		select {
		case <-ctxDone:
			return nil
		case <-mouseGrabChanged:
			if want, ok := r.mouseGrab.take(); ok && (want || want != state.mouse) {
				state.mouse = want
				tracking := r.sendMouseTracking(state.mouse) + pointerShape.transition(r.InputMode, state.mouse)
				if err := write(tracking); err != nil {
					return err
				}
			}
		case <-pixelChanged:
			// The reply came after the grab: upgrade it now.
			if state.mouse {
				if err := write(r.sendMouseTracking(true)); err != nil {
					return err
				}
			}
		case key, ok := <-r.keys:
			if !ok {
				r.keys = nil
				continue
			}
			state.handleKey(key)
			if (key == 'm' || key == 'M' || key == grabKey) && !(state.capture != nil && state.capture.regrabEnabled()) {
				tracking := r.sendMouseTracking(state.mouse) + pointerShape.transition(r.InputMode, state.mouse)
				if err := write(tracking); err != nil {
					return err
				}
			}
		case <-ticker.C:
			if state.input != nil {
				for _, action := range state.input.consumeUIEvents() {
					state.handleUIAction(action)
				}
			}
			frame, err := reader.ReadFrame()
			if err != nil {
				if err == ErrUninitialized || err == ErrTornFrame {
					state.skipped++
					continue
				}
				return err
			}
			goStarted := monotonicNS()
			cols, rows := 80, 24
			if term.IsTerminal(int(r.Out.Fd())) {
				if c, h, e := term.GetSize(int(r.Out.Fd())); e == nil {
					cols, rows = c, h
				}
			}
			renderStarted := monotonicNS()
			state.updateWarning(time.Now())
			availRows := rows - state.statusHeight(cols, rows)
			if r.NativeResize && state.input != nil && cols > 0 && availRows > 0 {
				sx, sy := CellSubpixels(state.mode)
				tw, th := clampExactSize(cols*sx, availRows*sy)
				if tw != frame.Width || th != frame.Height {
					if state.lastResizeW != tw || state.lastResizeH != th {
						_ = state.input.pushResize(tw, th)
						state.lastResizeW, state.lastResizeH = tw, th
					}
				}
			}
			canvas := state.frameRows(frame, cols, rows, fps, time.Now())
			state.stats = frame.Stats
			r.edgeState.update(frame.Stats)
			v := state.viewport(frame.Width, frame.Height, cols, availRows)
			renderDone := monotonicNS()
			state.updatePipeline(frame, goStarted, renderStarted, renderDone)
			state.diffPercent = rowDiffPercent(canvas, state.lastRows)
			state.rowCount = len(canvas)
			state.changedRows = int(math.Round(state.diffPercent * float64(state.rowCount) / 100))
			outputStarted := monotonicNS()
			if err := write(composeRows(r.Out, !isTerm, canvas, cols, rows, v, &state.lastRows, &state.lastV, state.getRowUpdateMode(), state.clearMode)); err != nil {
				return err
			}
			state.outputMS = nsToMS(monotonicNS() - outputStarted)
			flushed := time.Now()
			state.recordFrame(flushed)
			state.refreshInputMetrics(flushed)
		}
	}
}

type renderState struct {
	stats                 GameStats
	lastRows              []string
	lastV                 viewport
	lastResizeW           int
	lastResizeH           int
	nativeHUD             *nativehud.CachedRenderer
	nativeFonts           *nativehud.FontRenderer
	mode                  RenderMode
	color                 ColorMode
	clearMode             string
	scale                 ScaleMode
	updateMode            RowUpdateMode
	debug                 bool
	info                  bool
	hud                   bool
	fullHUD               bool
	incremental           bool
	diffPercent           float64
	changedRows           int
	rowCount              int
	pipeline              [3]float64
	outputMS              float64
	mouse                 bool
	capture               *CaptureDiagnostics
	notice                string
	hint                  string
	terminalMouse         bool
	keyboard              *keyboardCheck
	warning               string
	input                 *inputQueue
	measured              float64
	started               time.Time
	rendered, skipped     uint64
	pipelineInputStamp    uint32
	pipelineInputMeasured bool
	frameTimes            []float64
	frameMaxMS            float64
	lastFlush             time.Time
	keyRate, mouseRate    float64
	lastKeys, lastMouse   uint32
	inputSampleAt         time.Time
	lastInputTimestamp    uint32
	latencies             []float64
	latencyNow            float64
}

func (s renderState) scaleMode() ScaleMode {
	switch s.scale {
	case ScaleSafe:
		return ScaleSafe
	case ScaleFullWidth:
		return ScaleFullWidth
	default:
		return defaultScaleMode()
	}
}

func (s *renderState) recordFrame(now time.Time) {
	if !s.lastFlush.IsZero() {
		ms := float64(now.Sub(s.lastFlush)) / float64(time.Millisecond)
		s.frameTimes = append(s.frameTimes, ms)
		if len(s.frameTimes) > 16 {
			s.frameTimes = s.frameTimes[len(s.frameTimes)-16:]
		}
		if ms > s.frameMaxMS {
			s.frameMaxMS = ms
		}
	}
	s.lastFlush = now
	s.rendered++
	if elapsed := now.Sub(s.started).Seconds(); elapsed >= 1 {
		s.measured = float64(s.rendered) / elapsed
		s.started, s.rendered = now, 0
	}
}

func (s *renderState) refreshInputMetrics(now time.Time) {
	if s.input == nil {
		return
	}
	keys, mouse := s.input.inputCounters()
	if !s.inputSampleAt.IsZero() {
		seconds := now.Sub(s.inputSampleAt).Seconds()
		if seconds > 0 {
			s.keyRate = float64(uint32(keys-s.lastKeys)) / seconds
			s.mouseRate = float64(uint32(mouse-s.lastMouse)) / seconds
		}
	}
	s.inputSampleAt, s.lastKeys, s.lastMouse = now, keys, mouse
	stamp := s.input.lastInputTimestamp()
	if stamp != 0 && stamp != s.lastInputTimestamp {
		if ms, ok := s.input.lastInputLatencyMS(); ok {
			s.latencyNow = ms
			s.latencies = append(s.latencies, ms)
			if len(s.latencies) > 64 {
				s.latencies = s.latencies[len(s.latencies)-64:]
			}
		}
		s.lastInputTimestamp = stamp
	}
}

func (s renderState) getRowUpdateMode() RowUpdateMode {
	if s.updateMode != "" {
		return s.updateMode
	}
	return RowUpdateFullIncremental
}

func (s *renderState) cycleRowUpdateMode() {
	switch s.getRowUpdateMode() {
	case RowUpdateFullIncremental:
		s.updateMode = RowUpdateFull
		s.incremental = false
	case RowUpdateFull:
		s.updateMode = RowUpdateIncremental
		s.incremental = true
	case RowUpdateIncremental:
		s.updateMode = RowUpdateFullIncremental
		s.incremental = true
	default:
		s.updateMode = RowUpdateFullIncremental
		s.incremental = true
	}
}

func (s *renderState) handleKey(key int) {
	switch {
	case key == grabKey:
		if s.capture != nil {
			s.capture.requestRegrab()
		} else {
			s.mouse = false
		}
	case keyHasBinding("hud_cycle", key):
		s.cycleHUD()
	case keyHasBinding("hud_hide", key):
		s.hideHUD()
	case keyHasBinding("render_toggle", key):
		s.cycleRowUpdateMode()
	case keyHasBinding("palette_cycle", key):
		current := string(s.color)
		if current == "" {
			current = doomSpec.Runtime.Palette.Default
		}
		s.color = ColorMode(doomSpec.Runtime.Palette.NextChoiceName(current))
	case keyHasBinding("render_mode_cycle", key):
		s.cycleRenderMode()
	case keyHasBinding("info_toggle", key):
		s.info = !s.info
	case keyHasBinding("scale_cycle", key):
		s.scale = ScaleMode(doomSpec.Runtime.Scale.NextChoiceName(string(s.scaleMode())))
	case keyHasBinding("mouse_toggle", key):
		if s.capture != nil && s.capture.regrabEnabled() {
			s.capture.requestRegrab()
		} else {
			s.mouse = !s.mouse
		}
	}
}

func (s *renderState) cycleHUD() {
	if !s.hud {
		s.hud, s.fullHUD = true, false
	} else if !s.fullHUD {
		s.fullHUD = true
	} else {
		s.hideHUD()
	}
}

func (s *renderState) cycleRenderMode() {
	current := string(s.mode)
	if current == "" {
		current = doomSpec.Runtime.RenderMode.Default
	}
	s.mode = RenderMode(doomSpec.Runtime.RenderMode.NextChoiceName(current))
}

func (s *renderState) hideHUD() { s.hud, s.fullHUD = false, false }

func (s *renderState) handleUIAction(action uint8) {
	switch action {
	case inputUIHUDCycle:
		s.cycleHUD()
	case inputUIHUDHide:
		s.hideHUD()
	case inputUIRenderToggle:
		s.cycleRowUpdateMode()
	case inputUIRenderModeCycle:
		if doomSpec.HasBinding("capture_render_mode_cycle", "Shift-F11") {
			s.cycleRenderMode()
		}
	}
}

func monotonicNS() uint64 {
	var now unix.Timespec
	if unix.ClockGettime(unix.CLOCK_MONOTONIC, &now) != nil {
		return 0
	}
	return uint64(now.Sec)*1_000_000_000 + uint64(now.Nsec)
}

func nsToMS(ns uint64) float64 { return float64(ns) / float64(time.Millisecond) }

func rowDiffPercent(rows, previous []string) float64 {
	if len(rows) == 0 {
		return 0
	}
	changed := len(rows)
	if len(rows) == len(previous) {
		changed = 0
		for i := range rows {
			if rows[i] != previous[i] {
				changed++
			}
		}
	}
	return 100 * float64(changed) / float64(len(rows))
}

func (s *renderState) updatePipeline(frame Frame, goStarted, renderStarted, renderDone uint64) {
	s.pipeline[1], s.pipeline[2] = -1, -1
	if stamp := s.inputTimestamp(); stamp != 0 && stamp != s.pipelineInputStamp {
		s.pipelineInputStamp = stamp
		s.pipelineInputMeasured = false
		s.pipeline[0] = -1
	}
	if stamp := s.pipelineInputStamp; stamp != 0 && !s.pipelineInputMeasured && frame.TimestampNS != 0 {
		frameMS := uint32(frame.TimestampNS / 1_000_000)
		elapsed := int32(frameMS - stamp)
		if elapsed >= 0 {
			s.pipeline[0] = float64(elapsed)
			s.pipelineInputMeasured = true
		}
	}
	if frame.TimestampNS != 0 && goStarted >= frame.TimestampNS {
		s.pipeline[1] = nsToMS(goStarted - frame.TimestampNS)
	}
	if renderStarted >= goStarted {
		s.pipeline[2] = nsToMS(renderDone - renderStarted)
	}
}

func (s *renderState) inputTimestamp() uint32 {
	if s.input == nil {
		return 0
	}
	return s.input.lastInputTimestamp()
}

func mouseTracking(enabled bool) string {
	if enabled {
		return "\x1b[?1000h\x1b[?1003h\x1b[?1006h\x1b[?1004h"
	}
	return pixelDisable + "\x1b[?1000l\x1b[?1003l\x1b[?1006l\x1b[?1004l"
}

func (r Renderer) sendMouseTracking(enabled bool) string {
	if r.InputMode == "terminal" && enabled && r.pixel != nil && r.pixel.supported.Load() {
		r.pixel.queries.Add(1)
	}
	return r.mouseTracking(enabled)
}

func (r Renderer) mouseTracking(enabled bool) string {
	if r.InputMode == "terminal" {
		if enabled && r.pixel != nil && r.pixel.supported.Load() {
			// The query's reply marks where pixel reports begin.
			return terminalMouseTracking(true) + pixelEnable + pixelQuery
		}
		return terminalMouseTracking(enabled)
	}
	return mouseTracking(enabled)
}

func terminalMouseTracking(enabled bool) string {
	if enabled {
		return mouseTracking(true)
	}
	// 1016 goes off first: it shares the format selection with 1006.
	return "\x1b[?1003l\x1b[?1000h" + pixelDisable + "\x1b[?1006h\x1b[?1004h"
}

func (s renderState) viewport(width, height, cols, rows int) viewport {
	if width <= 0 || height <= 0 || cols <= 0 || rows <= 0 {
		return viewport{}
	}
	mode := s.mode
	if mode == "" {
		mode = defaultRenderMode()
	}
	x, y := 2, 3
	switch mode {
	case RenderHalf:
		x, y = 1, 2
	case RenderQuad:
		x, y = 2, 2
	case RenderSix:
		x, y = 2, 3
	default:
		return viewport{}
	}
	scale := s.scaleMode()
	if scale != ScaleScaled {
		if v := safeViewport(width, height, cols, rows, x, y); v.cols != 0 {
			if scale == ScaleFullWidth {
				v.width, v.cols, v.left = cols*x, cols, 0
			}
			return v
		}
	}
	w, h := width, height
	if scale == ScaleScaled {
		ratio := min(1.0, float64(cols*x)/float64(width), float64(rows*y)/float64(height))
		w, h = max(1, int(float64(width)*ratio)), max(1, int(float64(height)*ratio))
	} else {
		if x == 1 {
			w = (width + 1) / 2
		}
		divisor := max(1, (w+cols*x-1)/(cols*x), (h+rows*y-1)/(rows*y))
		w, h = (w+divisor-1)/divisor, (h+divisor-1)/divisor
	}
	if scale == ScaleFullWidth {
		w = cols * x
	}
	c, r := (w+x-1)/x, (h+y-1)/y
	return viewport{w, h, c, r, (cols - c) / 2, (rows - r) / 2}
}

func (s renderState) frameRows(frame Frame, cols, height, target int, now time.Time) []string {
	s.stats = frame.Stats
	rows := height - s.statusHeight(cols, height)
	v := s.viewport(frame.Width, frame.Height, cols, rows)
	var scene *image.RGBA
	canvas := renderRowsWithScene(frame, cols, rows, s.mode, v, s.color, &scene)
	if rows > 0 && len(canvas) == 0 {
		return nil
	}
	canvas = s.applyNativeOverlays(canvas, scene, frame, v)
	canvas = s.applyNativeHUD(canvas, frame, v)
	var lines []string
	if s.infoVisible() && height > 0 && cols > 0 {
		lines = []string{s.infoLine(frame, cols, height, target, now)}
		if cols < 260 && height > 2 {
			marker := " | [" + doomSpec.PrimaryBindingLabel("render_mode_cycle") + "]"
			telemetry, guide, _ := strings.Cut(lines[0], marker)
			lines = []string{telemetry, marker[3:] + guide}
		}
		if s.captureDiagnosticsVisible() {
			lines = append(lines, s.capture.line())
		}
	}
	// Shown whenever values are readable, so the image never jumps.
	if status := s.statusLine(cols); status != "" && height > 2 && cols > 0 {
		lines = append([]string{status}, lines...)
	}
	for _, notice := range []string{s.notice, s.warning} {
		if notice != "" && height > 2 && cols > 0 {
			lines = append(lines, notice)
		}
	}
	for _, text := range lines {
		line := loom.ClipRow(text, cols)
		bar := doomSpec.HUD.InfoBar
		canvas = append(canvas, "\x1b[0;38;2;"+rgbString(bar.Foreground)+";48;2;"+rgbString(bar.Background)+"m"+line+strings.Repeat(" ", cols-loom.StringWidth(line))+"\x1b[0m")
	}
	if s.hud {
		lines := s.hudLines(frame, cols, target, height)
		if s.fullHUD {
			lines = s.fullHUDLines(lines)
		}
		canvas = drawHUD(canvas, frame, cols, height, s.mode, s.color, lines, v)
	}
	return canvas
}

// statusLine is the always-visible game row. Terminal mode keeps it in every
// grab state and puts the grab hint first, so clipping cannot hide it. The
// extra hint is added only if the whole line then fits in cols.
func (s renderState) statusLine(cols int) string {
	var parts []string
	if s.terminalMouse && !s.mouse {
		parts = append(parts, doomSpec.HUD.InfoBar.MouseReleasedHint)
	}
	if s.stats.Known {
		parts = append(parts, s.stats.line())
	}
	if len(parts) == 0 && s.terminalMouse {
		parts = append(parts, doomSpec.HUD.InfoBar.MouseGrabbedHint)
	}
	line := strings.Join(parts, " | ")
	if s.terminalMouse && s.hint != "" && loom.StringWidth(line+" | "+s.hint) <= cols {
		line += " | " + s.hint
	}
	return line
}

func (s renderState) hudLines(frame Frame, cols, target, rows int) []string {
	mode, color := s.mode, s.color
	if mode == "" {
		mode = defaultRenderMode()
	}
	if color == "" {
		color = defaultColorMode()
	}
	fps := s.measured
	if fps == 0 && !s.started.IsZero() {
		fps = float64(s.rendered) / max(time.Since(s.started).Seconds(), 0.001)
	}
	grab := "off / terminal input"
	if s.capture != nil {
		grab = s.capture.hudGrabLine()
	}
	frameMS := 0.0
	if len(s.frameTimes) > 0 {
		frameMS = s.frameTimes[len(s.frameTimes)-1]
	}
	maxFrame := "--"
	if s.frameMaxMS > 0 {
		maxFrame = fmt.Sprintf("%.0f", s.frameMaxMS)
	}
	latNow, p95, latMax := "--", "--", "--"
	if len(s.latencies) > 0 {
		latNow, p95, latMax = fmt.Sprintf("%.1f", s.latencyNow), fmt.Sprintf("%.1f", percentile(s.latencies, .95)), fmt.Sprintf("%.1f", maxFloat(s.latencies))
	}
	lines := []string{
		"GRAB  " + grab,
		fmt.Sprintf("FPS   %.0f / %d  %.1f ms", fps, target, frameMS),
		fmt.Sprintf("FRAME %s  max %s ms", frameSparkline(s.frameTimes), maxFrame),
		fmt.Sprintf("INPUT keys %.0f/s  mouse %.0f/s", s.keyRate, s.mouseRate),
		fmt.Sprintf("LAT   %s ms  p95 %s  max %s", latNow, p95, latMax),
		fmt.Sprintf("TERM  %dx%d  %s  %s", cols, rows, mode, color),
		hudHelp(doomSpec.HUD.Help.Simple),
	}
	return lines
}

func (s renderState) fullHUDLines(simple []string) []string {
	mode := string(s.getRowUpdateMode())
	return append(append([]string(nil), simple[:6]...),
		fmt.Sprintf("DIFF  %.1f%% rows (%d/%d)", s.diffPercent, s.changedRows, s.rowCount),
		fmt.Sprintf("RENDER %s [%s] toggle", mode, doomSpec.PrimaryBindingLabel("render_toggle")),
		fmt.Sprintf("PIPE input -> fb  %s ms", formatMS(s.pipeline[0])),
		fmt.Sprintf("     fb -> Go     %s ms", formatMS(s.pipeline[1])),
		fmt.Sprintf("     Go -> render %s ms", formatMS(s.pipeline[2])),
		fmt.Sprintf("     render -> out %s ms", formatMS(s.outputMS)),
		hudHelp(doomSpec.HUD.Help.Full))
}

func hudHelp(template string) string {
	return strings.NewReplacer(
		"{hud_cycle}", doomSpec.PrimaryBindingLabel("hud_cycle"),
		"{hud_hide}", doomSpec.PrimaryBindingLabel("hud_hide"),
		"{render_toggle}", doomSpec.PrimaryBindingLabel("render_toggle"),
	).Replace(template)
}

func formatMS(ms float64) string {
	if ms < 0 {
		return "--"
	}
	return fmt.Sprintf("%.1f", ms)
}

func frameSparkline(values []float64) string {
	const blocks = "▁▂▃▄▅▆▇█"
	levels := []rune(blocks)
	if len(values) == 0 {
		return "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁"
	}
	out := make([]rune, 16)
	const maxValue = 200.0
	for i := range out {
		index := len(values) - len(out) + i
		value := 0.0
		if index >= 0 {
			value = min(max(values[index], 0), maxValue)
		}
		level := min(len(levels)-1, int(value/maxValue*float64(len(levels)-1)))
		out[i] = levels[level]
	}
	return string(out)
}

func hudForeground(row, col int, text string) string {
	colors := doomSpec.HUD.Colors
	color := colors.Normal
	if row == 6 {
		color = colors.Muted
	} else if col < 5 {
		switch row {
		case 0:
			color = colors.Grab
		case 1:
			color = colors.FPS
		case 2:
			color = colors.Frame
		case 3:
			color = colors.Input
		case 4:
			color = colors.Latency
		case 5:
			color = colors.Terminal
		}
	}
	for _, unit := range []string{" ms", "/s", "p95", " max", "24-bit"} {
		if start := strings.Index(text, unit); start >= 0 && col >= start && col < start+len(unit) {
			color = colors.Muted
			break
		}
	}
	return rgbString(color)
}

func rgbString(color []int) string {
	return fmt.Sprintf("%d;%d;%d", color[0], color[1], color[2])
}

func percentile(values []float64, quantile float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	index := int(math.Ceil(float64(len(sorted))*quantile)) - 1
	return sorted[max(0, min(index, len(sorted)-1))]
}

func maxFloat(values []float64) float64 {
	maximum := 0.0
	for _, value := range values {
		if value > maximum {
			maximum = value
		}
	}
	return maximum
}

func drawHUD(canvas []string, frame Frame, cols, rows int, mode RenderMode, color ColorMode, lines []string, v viewport) []string {
	if cols <= 2 || rows <= 2 || len(canvas) == 0 || v.cols <= 2 || v.rows <= 1 {
		return canvas
	}
	// Reserve a one-cell margin and retain the key row and the two status rows
	// when a short terminal cannot show the full overlay.
	left, top := v.left+1, v.top+1
	keep := min(len(lines), min(rows-top, v.rows-1))
	if keep > 0 && keep < 2 {
		keep = 2
	}
	if keep > len(lines) {
		keep = len(lines)
	}
	x, y := 2, 3
	if mode == RenderHalf {
		x, y = 1, 2
	} else if mode == RenderQuad {
		x, y = 2, 2
	}
	for row := 0; row < keep && top+row < len(canvas); row++ {
		text := []rune(lines[row])
		limit := min(len(text), min(40, min(cols-left, v.cols-1)))
		original := canvas[top+row]
		prefixEnd := ansiColumnOffset(original, left)
		suffixStart := ansiColumnOffset(original, left+limit)
		var b strings.Builder
		b.WriteString("\x1b[0m")
		for col := 0; col < limit; col++ {
			br, bg, bb := hudBackground(frame, v, left+col-v.left, top+row-v.top, x, y, doomSpec.HUD.Background, color)
			fg := hudForeground(row, col, string(text))
			fmt.Fprintf(&b, "\x1b[38;2;%s;48;2;%d;%d;%dm%c", fg, br, bg, bb, text[col])
		}
		b.WriteString("\x1b[0m")
		canvas[top+row] = original[:prefixEnd] + b.String() + original[suffixStart:]
	}
	return canvas
}

func ansiColumnOffset(row string, column int) int {
	if column <= 0 {
		return 0
	}
	seen, lastStyle := 0, -1
	for i := 0; i < len(row); {
		if row[i] == 0x1b && i+1 < len(row) && row[i+1] == '[' {
			j := i + 2
			for j < len(row) && (row[j] < 0x40 || row[j] > 0x7e) {
				j++
			}
			if j < len(row) {
				if lastStyle < 0 {
					lastStyle = i
				}
				i = j + 1
				continue
			}
		}
		if seen == column {
			if lastStyle >= 0 {
				return lastStyle
			}
			return i
		}
		_, size := utf8.DecodeRuneInString(row[i:])
		if size == 0 {
			return len(row)
		}
		i += size
		seen++
		lastStyle = -1
	}
	return len(row)
}

func hudBackground(frame Frame, v viewport, col, row, sx, sy int, config spec.HUDBackgroundSpec, palette ColorMode) (byte, byte, byte) {
	if frame.Width <= 0 || frame.Height <= 0 || len(frame.Pixels) < frame.Width*frame.Height*4 {
		return 0, 0, 0
	}
	var sum [3]int
	n := 0
	for dy := 0; dy < sy; dy++ {
		for dx := 0; dx < sx; dx++ {
			px0 := float64(col*sx+dx) * float64(frame.Width) / float64(max(1, v.width))
			py0 := float64(row*sy+dy) * float64(frame.Height) / float64(max(1, v.height))
			px1 := float64(col*sx+dx+1) * float64(frame.Width) / float64(max(1, v.width))
			py1 := float64(row*sy+dy+1) * float64(frame.Height) / float64(max(1, v.height))
			for iy := int(py0); iy < min(frame.Height, int(math.Ceil(py1))); iy++ {
				for ix := int(px0); ix < min(frame.Width, int(math.Ceil(px1))); ix++ {
					p := frame.Pixels[(iy*frame.Width+ix)*4:]
					for c := 0; c < 3; c++ {
						sum[c] += int(p[c])
					}
					n++
				}
			}
		}
	}
	for c := range sum {
		average := float64(sum[c]) / float64(max(1, n))
		panel := float64(config.Panel[c])
		bg := config.Opacity*panel + (1-config.Opacity)*(average*config.Dim)
		sum[c] = int(math.Round(bg))
	}
	r, g, b := byte(sum[0]), byte(sum[1]), byte(sum[2])
	if palette != ColorTrueColor && palette != "" {
		r, g, b = paletteRGB(r, g, b, ColorGray256, 0, 0)
	}
	return r, g, b
}

// Keep the guide visible on ordinary terminals, leaving at least one image row.
func (s renderState) statusHeight(cols, rows int) int {
	if cols <= 0 || rows <= 0 {
		return 0
	}
	height := 0
	if (s.stats.Known || s.terminalMouse) && rows > 2 {
		height = 1
	}
	for _, notice := range []string{s.notice, s.warning} {
		if notice != "" && rows > 2 {
			height++
		}
	}
	if !s.infoVisible() {
		return height
	}
	height++
	if cols < 260 && rows > 2 {
		height++
	}
	if s.captureDiagnosticsVisible() {
		height++
	}
	return height
}

func (s renderState) captureDiagnosticsVisible() bool {
	return s.capture != nil && (s.debug || s.capture.failed())
}

func (s renderState) infoVisible() bool {
	return s.info || s.capture != nil && s.capture.failed()
}

func (s renderState) infoLine(frame Frame, cols, rows, target int, now time.Time) string {
	measured := s.measured
	if elapsed := now.Sub(s.started).Seconds(); measured == 0 && elapsed > 0 {
		measured = float64(s.rendered) / elapsed
	}
	mode := s.mode
	if mode == "" {
		mode = defaultRenderMode()
	}
	palette := s.color
	if palette == "" {
		palette = defaultColorMode()
	}
	srcW, srcH := frame.SrcWidth, frame.SrcHeight
	if srcW <= 0 || srcH <= 0 {
		srcW, srcH = frame.Width, frame.Height
	}
	window := "unknown"
	if frame.WinWidth > 0 && frame.WinHeight > 0 {
		window = fmt.Sprintf("%dx%dpx", frame.WinWidth, frame.WinHeight)
	}
	imageRows := rows - s.statusHeight(cols, rows)
	v := s.viewport(frame.Width, frame.Height, cols, imageRows)
	scale := string(s.scaleMode())
	mouse := "released"
	if s.mouse {
		mouse = "captured"
	}
	bar := doomSpec.HUD.InfoBar
	mBinding := doomSpec.PrimaryBindingLabel("mouse_toggle")
	mKey := fmt.Sprintf("[%s] %s", mBinding, bar.MouseLabel)
	if s.capture != nil && s.capture.regrabEnabled() {
		mBinding = doomSpec.PrimaryBindingLabel("capture_mouse_regrab")
		mKey = fmt.Sprintf("[%s] %s", mBinding, bar.GrabLabel)
	}
	quit := doomSpec.PrimaryBindingLabel("quit")
	if s.terminalMouse && s.stats.Known && s.stats.Playing && !s.stats.Menu {
		quit = doomSpec.PrimaryBindingLabel("quit_in_game")
	}
	return fmt.Sprintf("[%s | %s] %.1f/%d FPS | src: %dx%dpx | win: %s (%s) | term: %dx%d | used: %dx%d | %s | mouse: %s | [%s] %s  [%s] %s  %s  [%s] %s  [%s] %s  [%s] %s",
		mode, palette, measured, target, srcW, srcH, window, frame.CaptureSource, cols, rows, v.cols, v.rows, scale, mouse,
		doomSpec.PrimaryBindingLabel("render_mode_cycle"), bar.ModeLabel,
		doomSpec.PrimaryBindingLabel("scale_cycle"), bar.ViewLabel, mKey,
		quit, bar.QuitLabel,
		doomSpec.PrimaryBindingLabel("info_toggle"), bar.InfoLabel,
		doomSpec.PrimaryBindingLabel("palette_cycle"), bar.ColorLabel)
}

// RawScreen.Draw clears below the canvas using row len+1, which clamps to
// the last row on a full-height terminal. Avoid erasing the status line there.
func drawRows(out *os.File, screen *loom.RawScreen, rows []string, cols, height int, lastRows *[]string) error {
	return drawRowsMode(out, screen, rows, cols, height, viewport{}, lastRows, nil, RowUpdateIncremental)
}

func drawRowsMode(out *os.File, screen *loom.RawScreen, rows []string, cols, height int, v viewport, lastRows *[]string, lastV *viewport, updateMode RowUpdateMode) error {
	return drawRowsModeWithClearMode(out, screen, rows, cols, height, v, lastRows, lastV, updateMode, doomSpec.Runtime.ClearMode.Default)
}

func drawRowsModeWithClearMode(out *os.File, screen *loom.RawScreen, rows []string, cols, height int, v viewport, lastRows *[]string, lastV *viewport, updateMode RowUpdateMode, clearMode string) error {
	if !term.IsTerminal(int(out.Fd())) && screen != nil {
		return screen.Draw(rows)
	}
	s := composeRows(out, false, rows, cols, height, v, lastRows, lastV, updateMode, clearMode)
	if s == "" {
		return nil
	}
	_, err := io.WriteString(out, s)
	return err
}

// composeRows returns the bytes that bring the terminal up to date and records
// rows as drawn. Plain output, for a non-terminal, is every row on its own line.
func composeRows(out *os.File, plain bool, rows []string, cols, height int, v viewport, lastRows *[]string, lastV *viewport, updateMode RowUpdateMode, clearMode string) string {
	if plain {
		return strings.Join(rows, "\n") + "\n"
	}
	if updateMode == "" {
		updateMode = RowUpdateFullIncremental
	}

	var prev []string
	if lastRows != nil {
		prev = *lastRows
	}
	var prevV viewport
	if lastV != nil {
		prevV = *lastV
	}

	sizeChanged := len(prev) != len(rows) || prevV != v

	var buf strings.Builder

	if updateMode == RowUpdateFullIncremental && sizeChanged && clearMode == "transparent" && prev != nil {
		// Erase stale content from the old layout without painting a background.
		buf.WriteString("\x1b[0m\x1b[2J\x1b[H")
	}

	if updateMode == RowUpdateFullIncremental && sizeChanged && clearMode != "transparent" {
		fillCols, fillHeight := cols, height
		if term.IsTerminal(int(out.Fd())) {
			if actualCols, actualHeight, err := term.GetSize(int(out.Fd())); err == nil && actualCols > 0 && actualHeight > 0 {
				fillCols, fillHeight = actualCols, actualHeight
			}
		}
		bg := doomSpec.HUD.InfoBar.Background
		spaces := strings.Repeat(" ", fillCols)
		fmt.Fprintf(&buf, "\x1b[0m\x1b[2J\x1b[48;2;%sm", rgbString(bg))
		for row := 1; row <= fillHeight; row++ {
			fmt.Fprintf(&buf, "\x1b[%d;1H%s", row, spaces)
		}
		buf.WriteString("\x1b[0m\x1b[H")
	}

	if updateMode == RowUpdateFull || sizeChanged {
		prev = nil
	}

	for i, row := range rows {
		if i >= height {
			break
		}
		if clearMode == "transparent" && (v.rows == 0 || i < v.top || i >= v.top+v.rows) {
			continue
		}
		if prev != nil && i < len(prev) && prev[i] == row {
			continue
		}

		if updateMode == RowUpdateFullIncremental && v.cols > 0 && v.rows > 0 && i >= v.top && i < v.top+v.rows {
			start := ansiColumnOffset(row, v.left)
			end := ansiColumnOffset(row, v.left+v.cols)
			if start < end && end <= len(row) {
				gameCells := row[start:end]
				fmt.Fprintf(&buf, "\x1b[%d;%dH%s\x1b[0m", i+1, v.left+1, gameCells)
			} else {
				clipped := loom.ClipRow(row, cols)
				fmt.Fprintf(&buf, "\x1b[%d;1H\x1b[K%s", i+1, clipped)
			}
		} else {
			clipped := loom.ClipRow(row, cols)
			fmt.Fprintf(&buf, "\x1b[%d;1H\x1b[K%s", i+1, clipped)
		}
	}

	if len(rows) < height && (prev == nil || len(rows) != len(prev)) {
		fmt.Fprintf(&buf, "\x1b[%d;1H\x1b[J", len(rows)+1)
	}

	if lastRows != nil {
		*lastRows = append((*lastRows)[:0], rows...)
	}
	if lastV != nil {
		*lastV = v
	}
	return buf.String()
}

// WriteFrame writes a single frame to an arbitrary writer for noninteractive use.
func WriteFrame(out io.Writer, frame Frame, cols, rows int, mode RenderMode) error {
	for _, row := range RenderRows(frame, cols, rows, mode) {
		if _, err := fmt.Fprintln(out, row); err != nil {
			return err
		}
	}
	return nil
}

var fastSextantRunes [64]rune
var fastSextantOnce sync.Once

func initFastSextantRunes() {
	names := []string{
		"1", "2", "12", "3", "13", "23", "123",
		"4", "14", "24", "124", "34", "134", "234", "1234",
		"5", "15", "25", "125", "35", "235", "1235",
		"45", "145", "245", "1245", "345", "1345", "2345", "12345",
		"6", "16", "26", "126", "36", "136", "236", "1236",
		"46", "146", "1246", "346", "1346", "2346", "12346",
		"56", "156", "256", "1256", "356", "1356", "2356", "12356",
		"456", "1456", "2456", "12456", "3456", "13456", "23456",
	}
	next := rune(0x1FB00)
	for _, name := range names {
		var bits uint8
		for _, r := range name {
			if r >= '1' && r <= '6' {
				digit := int(r - '0')
				bits |= 1 << uint(6-digit)
			}
		}
		fastSextantRunes[bits] = next
		next++
	}
	fastSextantRunes[0b101010] = '▌'
	fastSextantRunes[0b010101] = '▐'
	fastSextantRunes[0] = ' '
	fastSextantRunes[0b111111] = ' '
}

func renderSextantFast(img *image.RGBA) *core.Grid {
	fastSextantOnce.Do(initFastSextantRunes)
	b := img.Bounds()
	dx, dy := b.Dx(), b.Dy()
	colCount := (dx + 1) / 2
	rowCount := (dy + 2) / 3
	if colCount <= 0 || rowCount <= 0 {
		return &core.Grid{Width: colCount, Height: rowCount, Cells: [][]core.Cell{}}
	}

	cells := make([][]core.Cell, rowCount)
	for r := range cells {
		cells[r] = make([]core.Cell, colCount)
	}

	workerN := min(runtime.NumCPU(), 10)
	if workerN > rowCount {
		workerN = rowCount
	}
	if workerN < 1 {
		workerN = 1
	}

	var wg sync.WaitGroup
	rowsPerWorker := (rowCount + workerN - 1) / workerN

	for w := 0; w < workerN; w++ {
		startRow := w * rowsPerWorker
		endRow := min(rowCount, startRow+rowsPerWorker)
		if startRow >= endRow {
			continue
		}
		wg.Add(1)
		go func(rStart, rEnd int) {
			defer wg.Done()
			stride := img.Stride
			pix := img.Pix
			minX, minY := b.Min.X, b.Min.Y

			for r := rStart; r < rEnd; r++ {
				y0 := minY + r*3
				rowCells := cells[r]

				for c := 0; c < colCount; c++ {
					x0 := minX + c*2

					// Sample 6 pixels directly from img.RGBA
					var p [6][4]byte
					var totalR, totalG, totalB, totalLuma int

					for subY := 0; subY < 3; subY++ {
						yy := y0 + subY
						if yy >= b.Max.Y {
							yy = b.Max.Y - 1
						}
						rowOff := yy * stride
						for subX := 0; subX < 2; subX++ {
							xx := x0 + subX
							if xx >= b.Max.X {
								xx = b.Max.X - 1
							}
							idx := subY*2 + subX
							off := rowOff + xx*4
							rVal := pix[off]
							gVal := pix[off+1]
							bVal := pix[off+2]
							aVal := pix[off+3]
							p[idx] = [4]byte{rVal, gVal, bVal, aVal}

							if aVal != 0 {
								totalR += int(rVal)
								totalG += int(gVal)
								totalB += int(bVal)
								totalLuma += (299*int(rVal) + 587*int(gVal) + 114*int(bVal)) / 1000
							}
						}
					}

					cellC := evalFastSextantCell(p, totalR, totalG, totalB, totalLuma)
					rowCells[c] = cellC
				}
			}
		}(startRow, endRow)
	}

	wg.Wait()

	return &core.Grid{
		Width:  colCount,
		Height: rowCount,
		Cells:  cells,
	}
}

var bitForIdxTable = [6]uint8{1 << 5, 1 << 4, 1 << 3, 1 << 2, 1 << 1, 1 << 0}

func evalFastSextantCell(p [6][4]byte, totalR, totalG, totalB, totalLuma int) core.Cell {
	var opaque int
	for i := 0; i < 6; i++ {
		if p[i][3] != 0 {
			opaque++
		}
	}
	if opaque == 0 {
		return core.Cell{Ch: ' ', Transparent: true}
	}

	meanLuma := totalLuma / opaque

	var directMask uint8
	var rowMask uint8
	var colMask uint8

	// Compute direct luma mask
	for i := 0; i < 6; i++ {
		if p[i][3] != 0 {
			luma := (299*int(p[i][0]) + 587*int(p[i][1]) + 114*int(p[i][2])) / 1000
			if luma >= meanLuma {
				directMask |= bitForIdxTable[i]
			}
		}
	}

	// Compute row mask
	var rowSums [3]int
	var rowCounts [3]int
	for i := 0; i < 6; i++ {
		if p[i][3] != 0 {
			rIdx := i / 2
			rowSums[rIdx] += (299*int(p[i][0]) + 587*int(p[i][1]) + 114*int(p[i][2])) / 1000
			rowCounts[rIdx]++
		}
	}
	for rIdx := 0; rIdx < 3; rIdx++ {
		if rowCounts[rIdx] > 0 && rowSums[rIdx]/rowCounts[rIdx] >= meanLuma {
			if rIdx == 0 {
				rowMask |= (1 << 5) | (1 << 4)
			} else if rIdx == 1 {
				rowMask |= (1 << 3) | (1 << 2)
			} else {
				rowMask |= (1 << 1) | (1 << 0)
			}
		}
	}

	// Compute col mask
	var colSums [2]int
	var colCounts [2]int
	for i := 0; i < 6; i++ {
		if p[i][3] != 0 {
			cIdx := i % 2
			colSums[cIdx] += (299*int(p[i][0]) + 587*int(p[i][1]) + 114*int(p[i][2])) / 1000
			colCounts[cIdx]++
		}
	}
	for cIdx := 0; cIdx < 2; cIdx++ {
		if colCounts[cIdx] > 0 && colSums[cIdx]/colCounts[cIdx] >= meanLuma {
			if cIdx == 0 {
				colMask |= (1 << 5) | (1 << 3) | (1 << 1)
			} else {
				colMask |= (1 << 4) | (1 << 2) | (1 << 0)
			}
		}
	}

	// Candidates array
	candidates := [8]uint8{
		directMask & 0b111111,
		(^directMask) & 0b111111,
		rowMask & 0b111111,
		(^rowMask) & 0b111111,
		colMask & 0b111111,
		(^colMask) & 0b111111,
		0,
		0b111111,
	}

	bestScore := 1 << 30
	var bestCell core.Cell
	var bestMask uint8
	var bestOverlap int
	var bestOnes int

	for _, mask := range candidates {
		var fgR, fgG, fgB, fgN int
		var bgR, bgG, bgB, bgN int

		for i := 0; i < 6; i++ {
			if p[i][3] == 0 {
				continue
			}
			if mask&bitForIdxTable[i] != 0 {
				fgR += int(p[i][0])
				fgG += int(p[i][1])
				fgB += int(p[i][2])
				fgN++
			} else {
				bgR += int(p[i][0])
				bgG += int(p[i][1])
				bgB += int(p[i][2])
				bgN++
			}
		}

		var fgColor, bgColor color.RGBA
		if fgN > 0 {
			fgColor = color.RGBA{R: byte(fgR / fgN), G: byte(fgG / fgN), B: byte(fgB / fgN), A: 255}
		}
		if bgN > 0 {
			bgColor = color.RGBA{R: byte(bgR / bgN), G: byte(bgG / bgN), B: byte(bgB / bgN), A: 255}
		}

		score := 0
		for i := 0; i < 6; i++ {
			if p[i][3] == 0 {
				// Transparent overpaint check
				if bgN > 0 || (fgN > 0 && mask&bitForIdxTable[i] != 0) {
					score += 1 << 24
				}
				continue
			}
			var target color.RGBA
			if mask&bitForIdxTable[i] != 0 {
				target = fgColor
			} else {
				target = bgColor
			}
			dr := int(p[i][0]) - int(target.R)
			dg := int(p[i][1]) - int(target.G)
			db := int(p[i][2]) - int(target.B)
			score += dr*dr + dg*dg + db*db
		}

		ch := fastSextantRunes[mask]
		hasFg := fgN > 0 && fgColor.A != 0
		hasBg := bgN > 0 && bgColor.A != 0

		if mask == 0 || mask == 0b111111 {
			ch = ' '
			if mask == 0 && !hasBg && bgN > 0 {
				hasBg = true
			}
			if mask == 0b111111 && !hasBg && fgN > 0 {
				bgColor = fgColor
				hasBg = true
			}
		}

		cell := core.Cell{
			Ch:    ch,
			Fg:    fgColor,
			Bg:    bgColor,
			HasFg: hasFg,
			HasBg: hasBg,
		}

		overlap := bits.OnesCount8(mask & directMask)
		ones := bits.OnesCount8(mask)

		if score < bestScore ||
			(score == bestScore && overlap > bestOverlap) ||
			(score == bestScore && overlap == bestOverlap && ones > bestOnes) {
			bestScore = score
			bestCell = cell
			bestMask = mask
			bestOverlap = overlap
			bestOnes = ones
		}
	}

	_ = bestMask
	return bestCell
}

// updateWarning shows the unsupported-terminal notice while the reply is overdue.
func (s *renderState) updateWarning(now time.Time) {
	s.warning = ""
	if s.keyboard.overdue(now) {
		s.warning = doomSpec.HUD.InfoBar.SSHUnsupportedNotice
	}
}
