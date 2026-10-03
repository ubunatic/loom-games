package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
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

const (
	keyPageUp = 256 + iota
	keyPageDown
	keyF10
)

const (
	animationNone = iota
	animationAstra
	animationRainbow
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	options, err := parseOptions(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("repaint demo needs a terminal on stdin and stdout")
	}
	original, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return fmt.Errorf("enable raw input: %w", err)
	}
	defer term.Restore(int(os.Stdin.Fd()), original)

	app := newDemo(options.fps)
	options.apply(app)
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
	if options.altScreen >= 0 {
		app.setAlternate(options.altScreen == 1)
	}

	keys := make(chan int, 16)
	go readKeys(keys)
	resizes := make(chan os.Signal, 1)
	signal.Notify(resizes, syscall.SIGWINCH)
	defer signal.Stop(resizes)
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(interrupts)

	if options.tune.enabled {
		return runTune(app, options.tune.duration, options.altScreen >= 0, keys, resizes, interrupts)
	}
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

func readKeys(keys chan<- int) {
	var buffer [1]byte
	for {
		if _, err := os.Stdin.Read(buffer[:]); err != nil {
			return
		}
		key := int(buffer[0])
		if key == 0x1b {
			var introducer [1]byte
			if _, err := io.ReadFull(os.Stdin, introducer[:]); err != nil {
				return
			}
			if introducer[0] == '[' {
				var sequence strings.Builder
				for i := 0; i < 3; i++ {
					var next [1]byte
					if _, err := io.ReadFull(os.Stdin, next[:]); err != nil {
						return
					}
					if next[0] == '~' {
						switch sequence.String() {
						case "5":
							key = keyPageUp
						case "6":
							key = keyPageDown
						case "21":
							key = keyF10
						}
						break
					}
					if next[0] < '0' || next[0] > '9' {
						key = 0x1b
						break
					}
					sequence.WriteByte(next[0])
				}
			}
		}
		select {
		case keys <- key:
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
	altForced   bool
	paused      bool
	animation   int
	frames      uint64
	lastWrite   time.Duration
	lastCompose time.Duration
	maxWrite    time.Duration
	totalWrite  time.Duration
	totalBuild  time.Duration
	lastBytes   int
	samples     []frameTiming
	started     time.Time
}

type renderSettings struct {
	fps        int
	areaWidth  int
	areaHeight int
	paintMode  int
	background int
	clearEach  bool
	alternate  bool
	paused     bool
	animation  int
}

type frameTiming struct {
	at      time.Time
	compose time.Duration
	write   time.Duration
}

func newDemo(fps int) *demo {
	return &demo{fps: fps, areaWidth: minimumWidth, areaHeight: minimumHeight, clearEach: true, started: time.Now()}
}

func (d *demo) resize() error {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return fmt.Errorf("read terminal size: %w", err)
	}
	if width != d.width || height != d.height {
		d.width, d.height = width, height
		d.resetMetrics()
	}
	if width < minimumWidth || height < minimumHeight {
		message := fmt.Sprintf("Terminal is %dx%d; resize to at least %dx%d. Press q to quit.", width, height, minimumWidth, minimumHeight)
		_, _ = fmt.Fprintf(os.Stdout, "\x1b[H\x1b[2J%s", message)
	}
	return nil
}

func (d *demo) key(key int) bool {
	before := d.renderSettings()
	switch key {
	case 'q', 'Q', 3, keyF10:
		return false
	case ' ':
		d.paused = !d.paused
	case '+', '=':
		d.areaWidth = min(d.width, d.areaWidth+16)
		d.areaHeight = min(d.height, d.areaHeight+6)
	case '-':
		d.areaWidth = max(16, d.areaWidth-16)
		d.areaHeight = max(8, d.areaHeight-6)
	case keyPageUp:
		d.fps = min(120, d.fps+5)
	case keyPageDown:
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
		d.animation = (d.animation + 1) % 3
	case 't', 'T':
		if !d.altForced {
			d.setAlternate(!d.alternate)
		}
	}
	if d.renderSettings() != before {
		d.resetMetrics()
	}
	return true
}

func (d *demo) setAlternate(enabled bool) {
	if d.alternate == enabled {
		return
	}
	d.alternate = enabled
	if enabled {
		_, _ = os.Stdout.WriteString("\x1b[?1049h")
	} else {
		_, _ = os.Stdout.WriteString("\x1b[?1049l")
	}
}

func (d *demo) renderSettings() renderSettings {
	return renderSettings{
		fps: d.fps, areaWidth: d.areaWidth, areaHeight: d.areaHeight,
		paintMode: d.paintMode, background: d.background, clearEach: d.clearEach,
		alternate: d.alternate, paused: d.paused, animation: d.animation,
	}
}

func (d *demo) resetMetrics() {
	d.frames = 0
	d.lastWrite = 0
	d.lastCompose = 0
	d.maxWrite = 0
	d.totalWrite = 0
	d.totalBuild = 0
	d.lastBytes = 0
	d.samples = nil
	d.started = time.Now()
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
	d.samples = append(d.samples, frameTiming{at: time.Now(), compose: d.lastCompose, write: d.lastWrite})
	return nil
}

func (d *demo) movingAverage(now time.Time) (time.Duration, time.Duration) {
	cutoff := now.Add(-time.Second)
	first := 0
	for first < len(d.samples) && d.samples[first].at.Before(cutoff) {
		first++
	}
	if first > 0 {
		copy(d.samples, d.samples[first:])
		d.samples = d.samples[:len(d.samples)-first]
	}
	if len(d.samples) == 0 {
		return 0, 0
	}
	var compose, write time.Duration
	for _, sample := range d.samples {
		compose += sample.compose
		write += sample.write
	}
	count := time.Duration(len(d.samples))
	return compose / count, write / count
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
	now := time.Now()
	windowCompose, windowWrite := d.movingAverage(now)
	switch d.animation {
	case animationAstra:
		writeAstra(&out, left, top, areaWidth, areaHeight, now)
	case animationRainbow:
		writeRainbow(&out, left, top, areaWidth, areaHeight, now)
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
		altHint := "t alt screen"
		if d.altForced {
			altHint = "alt screen forced"
		}
		hud := []string{
			fmt.Sprintf("Terminal repaint probe  |  target %dx%d  |  area %dx%d at %d,%d", d.width, d.height, areaWidth, areaHeight, left, top),
			fmt.Sprintf("FPS target %d  measured %.1f  frames %d  elapsed %s", d.fps, measuredFPS, d.frames, elapsed.Truncate(time.Second)),
			fmt.Sprintf("compose: %s (avg %s)  write %s (avg %s, max %s)  bytes %s", formatMillis(windowCompose), formatMillis(averageBuild), formatMillis(windowWrite), formatMillis(averageWrite), formatMillis(d.maxWrite), formatBytes(d.lastBytes)),
			fmt.Sprintf("paint: %s  background: %s", paintModeName(d.paintMode), backgroundModeName(d.background)),
			fmt.Sprintf("clear each frame: %s  alt screen: %t  paused: %t  animation: %s", clearStatus, d.alternate, d.paused, animationName(d.animation)),
			"q quit | space pause | PgUp/PgDn FPS | +/- area | w/W width | h/H height",
			fmt.Sprintf("p paint | b background | c clear | a animation | %s", altHint),
		}
		for row, line := range hud {
			out.WriteString(cursor(top+row+1, left+1))
			for column := 0; column < len(line); column++ {
				bgR, bgG, bgB := animationBackground(d.animation, column, areaWidth, now)
				bgR, bgG, bgB = bgR/2, bgG/2, bgB/2
				fg := uint8(230)
				luminance := (uint32(bgR)*299 + uint32(bgG)*587 + uint32(bgB)*114) / 1000
				if luminance > 145 {
					fg = 20
				}
				out.WriteString(fmt.Sprintf("\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm", fg, fg, fg, bgR, bgG, bgB))
				out.WriteByte(line[column])
			}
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
		return "\x1b[48;2;64;64;64m"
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
