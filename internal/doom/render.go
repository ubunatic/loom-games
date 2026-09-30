package doom

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"strings"
	"time"

	"codeberg.org/ubunatic/loom"
	"golang.org/x/term"
	"ubunatic.com/cati/v1/core"
	"ubunatic.com/cati/v1/halfblock"
	"ubunatic.com/cati/v1/quadblock"
	"ubunatic.com/cati/v1/sextant"
)

// RenderMode selects how source pixels are grouped into a terminal cell.
type RenderMode string

const (
	RenderHalf RenderMode = "half"
	RenderQuad RenderMode = "quad"
	RenderSix  RenderMode = "six"
)

// Renderer writes fitted true-color frames to a terminal.
type Renderer struct {
	Out *os.File
	// In supplies session hotkeys; nil uses terminal stdin.
	In   *os.File
	Mode RenderMode
	keys <-chan byte
}

// RenderRows scales the entire RGBA frame to fit the terminal, preserving its
// aspect ratio. cati supplies half-block, quadrant, and sextant cell geometry.
func RenderRows(frame Frame, cols, rows int, mode RenderMode) []string {
	if frame.Width <= 0 || frame.Height <= 0 || frame.Width > len(frame.Pixels)/4/frame.Height || cols <= 0 || rows <= 0 {
		return nil
	}
	img := &image.RGBA{Pix: frame.Pixels, Stride: frame.Width * 4, Rect: image.Rect(0, 0, frame.Width, frame.Height)}
	var grid *core.Grid
	var err error
	switch mode {
	case "", RenderHalf:
		grid, err = halfblock.RenderToGrid(img, cols, halfblock.Options{Rows: rows})
	case RenderQuad:
		grid, err = quadblock.RenderToGrid(img, cols, quadblock.Options{Rows: rows})
	case RenderSix:
		grid, err = sextant.RenderToGrid(img, cols, sextant.Options{Rows: rows})
	default:
		return nil
	}
	if err != nil {
		return nil
	}
	out := make([]string, grid.Height)
	for y, cells := range grid.Cells {
		var b strings.Builder
		for _, c := range cells {
			if c.HasFg {
				fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm", c.Fg.R, c.Fg.G, c.Fg.B)
			}
			if c.HasBg {
				fmt.Fprintf(&b, "\x1b[48;2;%d;%d;%dm", c.Bg.R, c.Bg.G, c.Bg.B)
			}
			b.WriteRune(c.Ch)
			b.WriteString("\x1b[0m")
		}
		out[y] = b.String()
	}
	return out
}

// Run renders frames until ctx is canceled, skipping uninitialized or torn samples.
func (r Renderer) Run(ctxDone <-chan struct{}, reader *SHMReader, fps int) (result error) {
	if fps < 1 || fps > 240 {
		return fmt.Errorf("frame rate must be between 1 and 240")
	}
	if r.Out == nil {
		r.Out = os.Stdout
	}
	screen := loom.OpenRawScreen(r.Out)
	defer func() { result = errors.Join(result, screen.Close()) }()
	state := renderState{mode: r.Mode, started: time.Now()}
	if state.mode == "" {
		state.mode = RenderHalf
	}
	period := time.Second / time.Duration(fps)
	ticker := time.NewTicker(period)
	defer ticker.Stop()
	for {
		select {
		case <-ctxDone:
			return nil
		case key, ok := <-r.keys:
			if !ok {
				r.keys = nil
				continue
			}
			state.handleKey(key)
		case <-ticker.C:
			frame, err := reader.ReadFrame()
			if err != nil {
				if err == ErrUninitialized || err == ErrTornFrame {
					state.skipped++
					continue
				}
				return err
			}
			cols, rows := 80, 24
			if term.IsTerminal(int(r.Out.Fd())) {
				if c, h, e := term.GetSize(int(r.Out.Fd())); e == nil {
					cols, rows = c, h
				}
			}
			canvas := state.frameRows(frame, cols, rows, fps, time.Now())
			if err := drawRows(r.Out, screen, canvas, cols, rows); err != nil {
				return err
			}
			state.rendered++
		}
	}
}

type renderState struct {
	mode              RenderMode
	info              bool
	started           time.Time
	rendered, skipped uint64
}

func (s *renderState) handleKey(key byte) {
	switch key {
	case 'm', 'M':
		switch s.mode {
		case RenderHalf, "":
			s.mode = RenderQuad
		case RenderQuad:
			s.mode = RenderSix
		default:
			s.mode = RenderHalf
		}
	case 'i', 'I':
		s.info = !s.info
	}
}

func (s renderState) frameRows(frame Frame, cols, height, target int, now time.Time) []string {
	rows := height
	if s.info && rows > 1 {
		rows--
	}
	canvas := RenderRows(frame, cols, rows, s.mode)
	if s.info && height > 1 && len(canvas) > 0 {
		// RenderRows emits one glyph per cell, each terminated by a reset.
		width := strings.Count(canvas[0], "\x1b[0m")
		canvas = append(canvas, loom.ClipRow(s.infoLine(frame, width, len(canvas), target, now), cols))
	}
	return canvas
}

func (s renderState) infoLine(frame Frame, cols, rows, target int, now time.Time) string {
	measured := 0.0
	if elapsed := now.Sub(s.started).Seconds(); elapsed > 0 {
		measured = float64(s.rendered) / elapsed
	}
	glyph := "half-block"
	x, y := 1, 2
	switch s.mode {
	case RenderQuad:
		glyph, x, y = "quadrant", 2, 2
	case RenderSix:
		glyph, x, y = "sextant", 2, 3
	}
	return fmt.Sprintf("FPS %.1f/%d | %s | %dx%d cells | rendered %d capture %d skipped %d | %s scale %.2fx%.2f",
		measured, target, s.mode, cols, rows, s.rendered, frame.Sequence/2, s.skipped,
		glyph, float64(cols*x)/float64(frame.Width), float64(rows*y)/float64(frame.Height))
}

// RawScreen.Draw clears below the canvas using row len+1, which clamps to
// the last row on a full-height terminal. Avoid erasing the status line there.
func drawRows(out *os.File, screen *loom.RawScreen, rows []string, cols, height int) error {
	if !term.IsTerminal(int(out.Fd())) {
		return screen.Draw(rows)
	}
	for i, row := range rows {
		if i >= height {
			break
		}
		if _, err := fmt.Fprintf(out, "\x1b[%d;1H\x1b[K%s", i+1, loom.ClipRow(row, cols)); err != nil {
			return err
		}
	}
	if len(rows) < height {
		_, err := fmt.Fprintf(out, "\x1b[%d;1H\x1b[J", len(rows)+1)
		return err
	}
	return nil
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
