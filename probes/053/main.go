package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"
)

const (
	minimumWidth  = 160
	minimumHeight = 67
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	fps := flag.Int("fps", 30, "target frame rate (1–120)")
	flag.Parse()
	if *fps < 1 || *fps > 120 {
		return errors.New("fps must be between 1 and 120")
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("repaint demo needs a terminal on stdin and stdout")
	}
	original, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return fmt.Errorf("enable raw input: %w", err)
	}
	defer term.Restore(int(os.Stdin.Fd()), original)

	app := newDemo(*fps)
	if err := app.resize(); err != nil {
		return err
	}

	_, _ = os.Stdout.WriteString("\x1b[?25l")
	defer os.Stdout.WriteString("\x1b[0m\x1b[?25h\n")
	defer func() {
		if app.alternate {
			_, _ = os.Stdout.WriteString("\x1b[?1049l")
		}
	}()

	keys := make(chan byte, 16)
	go readKeys(keys)
	resizes := make(chan os.Signal, 1)
	signal.Notify(resizes, syscall.SIGWINCH)
	defer signal.Stop(resizes)
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(interrupts)

	ticker := time.NewTicker(time.Second / time.Duration(app.fps))
	defer ticker.Stop()
	for {
		select {
		case key := <-keys:
			oldFPS := app.fps
			if !app.key(key) {
				return nil
			}
			if app.fps != oldFPS {
				ticker.Reset(time.Second / time.Duration(app.fps))
			}
		case <-resizes:
			if err := app.resize(); err != nil {
				return err
			}
		case <-interrupts:
			return nil
		case <-ticker.C:
			if !app.paused {
				if err := app.paint(); err != nil {
					return err
				}
			}
		}
	}
}

func readKeys(keys chan<- byte) {
	var buffer [1]byte
	for {
		if _, err := os.Stdin.Read(buffer[:]); err != nil {
			return
		}
		select {
		case keys <- buffer[0]:
		default:
		}
	}
}

type demo struct {
	width       int
	height      int
	areaWidth   int
	areaHeight  int
	fps         int
	paintMode   int
	background  int
	clearEach   bool
	alternate   bool
	paused      bool
	frames      uint64
	lastWrite   time.Duration
	lastCompose time.Duration
	maxWrite    time.Duration
	totalWrite  time.Duration
	totalBuild  time.Duration
	lastBytes   int
	started     time.Time
}

func newDemo(fps int) *demo {
	return &demo{fps: fps, areaWidth: minimumWidth, areaHeight: minimumHeight, clearEach: true, started: time.Now()}
}

func (d *demo) resize() error {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return fmt.Errorf("read terminal size: %w", err)
	}
	d.width, d.height = width, height
	if width < minimumWidth || height < minimumHeight {
		message := fmt.Sprintf("Terminal is %dx%d; resize to at least %dx%d. Press q to quit.", width, height, minimumWidth, minimumHeight)
		_, _ = fmt.Fprintf(os.Stdout, "\x1b[H\x1b[2J%s", message)
	}
	return nil
}

func (d *demo) key(key byte) bool {
	switch key {
	case 'q', 'Q', 3:
		return false
	case ' ':
		d.paused = !d.paused
	case '+', '=':
		d.areaWidth = min(d.width, d.areaWidth+16)
		d.areaHeight = min(d.height, d.areaHeight+6)
	case '-':
		d.areaWidth = max(16, d.areaWidth-16)
		d.areaHeight = max(8, d.areaHeight-6)
	case ']':
		d.fps = min(120, d.fps+5)
	case '[':
		d.fps = max(1, d.fps-5)
	case 'w':
		d.areaWidth = min(d.width, d.areaWidth+16)
	case 'W':
		d.areaWidth = max(16, d.areaWidth-16)
	case 'h':
		d.areaHeight = min(d.height, d.areaHeight+6)
	case 'H':
		d.areaHeight = max(8, d.areaHeight-6)
	case 'p', 'P':
		d.paintMode = (d.paintMode + 1) % paintModeCount
	case 'b', 'B':
		d.background = (d.background + 1) % backgroundModeCount
	case 'c', 'C':
		d.clearEach = !d.clearEach
	case 'a', 'A':
		d.alternate = !d.alternate
		if d.alternate {
			_, _ = os.Stdout.WriteString("\x1b[?1049h")
		} else {
			_, _ = os.Stdout.WriteString("\x1b[?1049l")
		}
	}
	return true
}

func (d *demo) paint() error {
	composeStart := time.Now()
	frame := d.frame()
	d.lastBytes = len(frame)
	d.lastCompose = time.Since(composeStart)
	writeStart := time.Now()
	for len(frame) > 0 {
		n, err := os.Stdout.Write(frame)
		if err != nil {
			return fmt.Errorf("write frame: %w", err)
		}
		frame = frame[n:]
	}
	d.lastWrite = time.Since(writeStart)
	d.maxWrite = max(d.maxWrite, d.lastWrite)
	d.totalWrite += d.lastWrite
	d.totalBuild += d.lastCompose
	d.frames++
	return nil
}

const (
	paintModeCount      = 3
	backgroundModeCount = 2
)

func paintModeName(mode int) string {
	switch mode {
	case 1:
		return "spans"
	case 2:
		return "cells"
	default:
		return "rows"
	}
}

func backgroundModeName(mode int) string {
	if mode == 1 {
		return "background + clear"
	}
	return "row fill"
}

func (d *demo) frame() []byte {
	if d.width < minimumWidth || d.height < minimumHeight {
		return []byte("\x1b[H\x1b[2JTerminal too small; resize to at least 160x67. Press q to quit.\r\n")
	}
	var out strings.Builder
	if d.clearEach {
		out.WriteString("\x1b[48;2;0;0;139m\x1b[2J")
	}
	areaWidth := min(d.areaWidth, d.width)
	areaHeight := min(d.areaHeight, d.height)
	left := (d.width - areaWidth) / 2
	top := (d.height - areaHeight) / 2
	for y := 0; y < d.height; y++ {
		insideRow := y >= top && y < top+areaHeight
		if d.background == 1 && !insideRow {
			continue
		}
		if d.paintMode == 2 {
			start, end := 0, d.width
			if d.background == 1 {
				start, end = left, left+areaWidth
			}
			for x := start; x < end; x++ {
				inside := insideRow && x >= left && x < left+d.areaWidth
				out.WriteString(cursor(y+1, x+1))
				out.WriteString(cellColor(inside))
				out.WriteByte(' ')
			}
			continue
		}
		if d.paintMode == 1 {
			if d.background == 0 {
				writeSpan(&out, y, 0, left, false)
			}
			writeSpan(&out, y, left, left+areaWidth, insideRow)
			if d.background == 0 {
				writeSpan(&out, y, left+areaWidth, d.width, false)
			}
			continue
		}
		if d.background == 1 {
			if insideRow {
				out.WriteString(cursor(y+1, left+1))
				out.WriteString(cellColor(true))
				out.WriteString(strings.Repeat(" ", areaWidth))
			}
		} else {
			out.WriteString(cursor(y+1, 1))
			writeCells(&out, d.width, left, left+areaWidth, insideRow)
		}
	}
	if d.width >= 60 && d.height >= 8 {
		elapsed := time.Since(d.started)
		measuredFPS := float64(d.frames) / max(elapsed.Seconds(), 0.001)
		averageWrite := time.Duration(0)
		averageBuild := time.Duration(0)
		clearStatus := "yes"
		if !d.clearEach {
			clearStatus = "no; outside retains previous contents"
		}
		if d.frames > 0 {
			averageWrite = d.totalWrite / time.Duration(d.frames)
			averageBuild = d.totalBuild / time.Duration(d.frames)
		}
		hud := []string{
			fmt.Sprintf("Terminal repaint probe  |  target %dx%d  |  area %dx%d at %d,%d", d.width, d.height, areaWidth, areaHeight, left, top),
			fmt.Sprintf("FPS target %d  measured %.1f  frames %d  elapsed %s", d.fps, measuredFPS, d.frames, elapsed.Truncate(time.Second)),
			fmt.Sprintf("compose: %s (avg %s)  write %s (avg %s, max %s)  bytes %s", formatMillis(d.lastCompose), formatMillis(averageBuild), formatMillis(d.lastWrite), formatMillis(averageWrite), formatMillis(d.maxWrite), formatBytes(d.lastBytes)),
			fmt.Sprintf("paint: %s  background: %s", paintModeName(d.paintMode), backgroundModeName(d.background)),
			fmt.Sprintf("clear each frame: %s  alt screen: %t  paused: %t", clearStatus, d.alternate, d.paused),
			"q quit | space pause | +/- area | [/] FPS | w/W width | h/H height | p paint | b background | c clear | a alt-screen",
		}
		for row, line := range hud {
			out.WriteString(cursor(top+row+1, left+1))
			out.WriteString("\x1b[38;2;20;20;20m\x1b[48;2;211;211;211m")
			out.WriteString(padCells(line, max(0, areaWidth-1)))
		}
	}
	out.WriteString("\x1b[0m")
	return []byte(out.String())
}

func cursor(row, column int) string { return fmt.Sprintf("\x1b[%d;%dH", row, column) }

func formatMillis(value time.Duration) string {
	millis := max(float64(value)/float64(time.Millisecond), 0.1)
	return fmt.Sprintf("%.1fms", millis)
}

func formatBytes(value int) string {
	if value < 1024 {
		return fmt.Sprintf("%d", value)
	}
	return fmt.Sprintf("%dk", value/1024)
}

func cellColor(inside bool) string {
	if inside {
		return "\x1b[48;2;211;211;211m"
	}
	return "\x1b[48;2;0;0;139m"
}

func writeSpan(out *strings.Builder, row, start, end int, inside bool) {
	if start >= end {
		return
	}
	out.WriteString(cursor(row+1, start+1))
	out.WriteString(cellColor(inside))
	out.WriteString(strings.Repeat(" ", end-start))
}

func writeCells(out *strings.Builder, width, left, right int, insideRow bool) {
	lastColor := ""
	for x := 0; x < width; x++ {
		inside := insideRow && x >= left && x < right
		color := cellColor(inside)
		if color != lastColor {
			out.WriteString(color)
			lastColor = color
		}
		out.WriteByte(' ')
	}
}

func padCells(s string, width int) string {
	runes := []rune(s)
	if len(runes) > width {
		runes = runes[:width]
	}
	return string(runes) + strings.Repeat(" ", width-len(runes))
}
