package doom

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"codeberg.org/ubunatic/loom"
	"golang.org/x/term"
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

// RenderRows converts an RGBA frame to ANSI-colored terminal rows.
func RenderRows(frame Frame, cols, rows int, mode RenderMode) []string {
	if frame.Width <= 0 || frame.Height <= 0 || len(frame.Pixels) < frame.Width*frame.Height*4 || cols <= 0 || rows <= 0 {
		return nil
	}
	cellW, cellH := 1, 2
	if mode == RenderQuad {
		cellW, cellH = 2, 2
	}
	if mode == RenderSix {
		cellW, cellH = 1, 2
	}
	width := min(frame.Width, cols*cellW)
	height := min(frame.Height, rows*cellH)
	// A half-block cell is roughly twice as tall as it is wide.
	if width*5 > height*8 {
		width = height * 8 / 5
	}
	if height*8 > width*5 {
		height = width * 5 / 8
	}
	if width < 1 || height < 1 {
		return nil
	}
	fitWidth, fitHeight := width, height
	x0, y0 := (frame.Width-fitWidth)/2, (frame.Height-fitHeight)/2
	out := make([]string, (height+cellH-1)/cellH)
	for cy := range out {
		var b strings.Builder
		for cx := 0; cx < (width+cellW-1)/cellW; cx++ {
			if mode == RenderSix {
				for k := 0; k < cellW*cellH; k++ {
					p := averagePixels(frame, x0+cx*cellW+k%cellW, y0+cy*cellH+k/cellW, 1, 1, fitWidth, fitHeight)
					fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm█", p[0], p[1], p[2])
				}
				continue
			}
			top := averagePixels(frame, x0+cx*cellW, y0+cy*cellH, cellW, 1, fitWidth, fitHeight)
			bottom := averagePixels(frame, x0+cx*cellW, y0+cy*cellH+1, cellW, 1, fitWidth, fitHeight)
			fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀", top[0], top[1], top[2], bottom[0], bottom[1], bottom[2])
		}
		b.WriteString("\x1b[0m")
		out[cy] = b.String()
	}
	return out
}

func pixel(frame Frame, x, y int) [3]byte {
	i := (y*frame.Width + x) * 4
	return [3]byte{frame.Pixels[i], frame.Pixels[i+1], frame.Pixels[i+2]}
}

func averagePixels(frame Frame, x, y, cw, ch, _, _ int) [3]byte {
	var c [3]int
	n := 0
	for dy := 0; dy < ch; dy++ {
		for dx := 0; dx < cw; dx++ {
			if x+dx >= frame.Width || y+dy >= frame.Height {
				continue
			}
			p := pixel(frame, x+dx, y+dy)
			for i := range c {
				c[i] += int(p[i])
			}
			n++
		}
	}
	if n == 0 {
		return [3]byte{}
	}
	return [3]byte{byte(c[0] / n), byte(c[1] / n), byte(c[2] / n)}
}

// Run renders frames until ctx is canceled, skipping uninitialized or torn samples.
func (r Renderer) Run(ctxDone <-chan struct{}, reader *SHMReader, fps int) error {
	if fps <= 0 {
		fps = 35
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
