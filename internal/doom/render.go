package doom

import (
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
	Out  *os.File
	Mode RenderMode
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
func (r Renderer) Run(ctxDone <-chan struct{}, reader *SHMReader, fps int) error {
	if fps < 1 || fps > 240 {
		return fmt.Errorf("frame rate must be between 1 and 240")
	}
	if r.Out == nil {
		r.Out = os.Stdout
	}
	screen := loom.OpenRawScreen(r.Out)
	defer screen.Close()
	period := time.Second / time.Duration(fps)
	ticker := time.NewTicker(period)
	defer ticker.Stop()
	for {
		select {
		case <-ctxDone:
			return nil
		case <-ticker.C:
			frame, err := reader.ReadFrame()
			if err != nil {
				if err == ErrUninitialized || err == ErrTornFrame {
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
			if err := screen.Draw(RenderRows(frame, cols, rows, r.Mode)); err != nil {
				return err
			}
		}
	}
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
