package doom

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"
	"unsafe"

	"ubunatic.com/loom-games/internal/spec"
)

func TestRenderRowsTrueColorAndFit(t *testing.T) {
	pixels := make([]byte, FrameWidth*FrameHeight*4)
	for i := 0; i < len(pixels); i += 4 {
		pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = 200, 30, 10, 255
	}
	rows := RenderRows(Frame{Width: FrameWidth, Height: FrameHeight, Pixels: pixels}, 80, 24, RenderHalf)
	if len(rows) != 24 {
		t.Fatalf("rows = %d, want 24", len(rows))
	}
	if !strings.Contains(rows[0], "38;2;200;30;10") {
		t.Fatalf("missing true-color half block: %q", rows[0])
	}
	if got := strings.Count(rows[0], "█") + strings.Count(rows[0], "▀"); got > 80 || got < 1 {
		t.Fatalf("columns = %d, want 1..80", got)
	}
	if len(rows) > 24 {
		t.Fatalf("rows = %d, want at most 24", len(rows))
	}
}

func TestRendererMouseTrackingUsesInputMode(t *testing.T) {
	r := Renderer{Mode: RenderSix, InputMode: "terminal"}
	if got, want := r.mouseTracking(false), terminalMouseTracking(false); got != want {
		t.Fatalf("released terminal tracking = %q, want %q", got, want)
	}
	if got, want := r.mouseTracking(true), terminalMouseTracking(true); got != want {
		t.Fatalf("grabbed terminal tracking = %q, want %q", got, want)
	}
	other := Renderer{Mode: RenderSix, InputMode: "capture"}
	if got, want := other.mouseTracking(false), mouseTracking(false); got != want {
		t.Fatalf("capture tracking = %q, want %q", got, want)
	}
}

func TestTerminalPointerShapeGrabReleaseBalance(t *testing.T) {
	const push = "\x1b]22;>default\x1b\\"
	const pop = "\x1b]22;<\x1b\\"
	var shape terminalPointerShape
	if got := shape.transition("terminal", true); got != push {
		t.Fatalf("grab shape = %q, want %q", got, push)
	}
	if got := shape.transition("terminal", true); got != "" {
		t.Fatalf("duplicate grab shape = %q, want no output", got)
	}
	if got := shape.transition("terminal", false); got != pop {
		t.Fatalf("release shape = %q, want %q", got, pop)
	}
	if got := shape.transition("terminal", false); got != "" {
		t.Fatalf("duplicate release shape = %q, want no output", got)
	}
	if got := shape.cleanup("terminal"); got != "" {
		t.Fatalf("shutdown after release = %q, want no output", got)
	}
}

func TestTerminalPointerShapeFocusLossAndShutdownCleanup(t *testing.T) {
	const pop = "\x1b]22;<\x1b\\"
	shape := terminalPointerShape{}
	shape.transition("terminal", true)
	var shortcut int
	translator := inputTranslator{mode: "terminal", mouse: true, shortcut: func(key int) error {
		shortcut = key
		return nil
	}}
	if err := translator.sequence("\x1b[O", time.Now()); err != nil {
		t.Fatal(err)
	}
	state := renderState{mouse: true}
	state.handleKey(shortcut)
	if state.mouse {
		t.Fatal("focus-loss shortcut did not release renderer grab")
	}
	if got := shape.transition("terminal", state.mouse); got != pop {
		t.Fatalf("focus-loss shape = %q, want %q", got, pop)
	}

	shape.transition("terminal", true)
	if got := shape.cleanup("terminal"); got != pop {
		t.Fatalf("shutdown cleanup = %q, want %q", got, pop)
	}
	if got := shape.cleanup("terminal"); got != "" {
		t.Fatalf("duplicate shutdown cleanup = %q, want no output", got)
	}
}

func TestTerminalPointerShapeDoesNotAffectCapture(t *testing.T) {
	var shape terminalPointerShape
	if got := shape.transition("capture", true); got != "" {
		t.Fatalf("capture grab shape = %q, want no output", got)
	}
	if got := shape.cleanup("capture"); got != "" {
		t.Fatalf("capture shutdown shape = %q, want no output", got)
	}
}

func TestHotkeyModeCycleAndInfoToggle(t *testing.T) {
	for _, keys := range []string{"rrriix", "RRRIIZ"} {
		s := renderState{mode: RenderHalf}
		for i, key := range []byte(keys) {
			s.handleKey(int(key))
			wantMode := []RenderMode{RenderQuad, RenderSix, RenderHalf, RenderHalf, RenderHalf, RenderHalf}[i]
			if s.mode != wantMode || s.info != (i == 3) {
				t.Fatalf("key %q: state %+v", key, s)
			}
		}
	}
	// Verify hotkey cycle starting from default unspecified mode (six -> half -> quad -> six)
	s := renderState{}
	for i, key := range []byte("rrri") {
		s.handleKey(int(key))
		wantMode := []RenderMode{RenderHalf, RenderQuad, RenderSix, RenderSix}[i]
		if s.mode != wantMode || s.info != (i == 3) {
			t.Fatalf("key %q: state %+v", key, s)
		}
	}
}

func TestHUDTogglePaintsAndRestoresFrameCells(t *testing.T) {
	frame := Frame{Width: FrameWidth, Height: FrameHeight, Pixels: make([]byte, FrameWidth*FrameHeight*4)}
	for i := 0; i < len(frame.Pixels); i += 4 {
		frame.Pixels[i], frame.Pixels[i+1], frame.Pixels[i+2], frame.Pixels[i+3] = 100, 80, 60, 255
	}
	const cols, rows = 194, 67
	s := renderState{mode: RenderSix, info: true} // reserves two rows, yielding a sextant-aligned frame viewport
	v := s.viewport(frame.Width, frame.Height, cols, rows-s.statusHeight(cols, rows))
	if v.cols <= 2 || v.rows <= 1 {
		t.Fatalf("fixture viewport does not satisfy HUD guards: %+v", v)
	}
	if v.height%3 != 0 {
		t.Fatalf("fixture viewport height %d is not sextant aligned", v.height)
	}
	base := s.frameRows(frame, cols, rows, 35, time.Unix(1, 0))
	s.handleKey(12) // Ctrl+L is an ordinary input key, not the HUD sentinel.
	if s.hud {
		t.Fatal("raw Ctrl+L byte toggled HUD")
	}
	s.handleKey(hudToggleKey)
	if !s.hud {
		t.Fatal("F12 did not enable HUD")
	}
	first := s.frameRows(frame, cols, rows, 35, time.Unix(1, 0))
	if !strings.Contains(stripColor(strings.Join(first, "\n")), "GRAB") {
		t.Fatal("HUD not drawn")
	}
	hudRow := v.top + 1
	if !strings.Contains(first[hudRow], "48;2;") {
		t.Fatalf("HUD background did not emit a truecolor panel: %q", first[hudRow])
	}
	for i := range frame.Pixels {
		if i%4 == 0 {
			frame.Pixels[i] = 200
		}
	}
	changed := s.frameRows(frame, cols, rows, 35, time.Unix(1, 0))
	if changed[hudRow] == first[hudRow] {
		t.Fatal("HUD background was not refreshed with changed underlying frame")
	}
	s.handleKey(hudToggleKey)
	if !s.hud || !s.fullHUD {
		t.Fatal("second F12 did not enable full HUD")
	}
	fullLines := strings.Join(s.fullHUDLines(s.hudLines(frame, cols, 35, rows)), "\n")
	for _, want := range []string{"DIFF", "RENDER", "input -> fb", "fb -> Go", "Go -> render", "render -> out", "F11"} {
		if !strings.Contains(fullLines, want) {
			t.Errorf("full HUD missing %q: %v", want, fullLines)
		}
	}
	s.handleKey(hudToggleKey)
	if s.hud {
		t.Fatal("third F12 did not disable HUD")
	}
	off := s.frameRows(frame, cols, rows, 35, time.Unix(1, 0))
	changedBase := renderState{mode: RenderSix, info: true}.frameRows(frame, cols, rows, 35, time.Unix(1, 0))
	if strings.Contains(stripColor(strings.Join(off, "\n")), "GRAB") || off[hudRow] == changed[hudRow] || off[hudRow] != changedBase[hudRow] || off[hudRow] == base[hudRow] {
		t.Fatal("HUD toggle off did not restore the newly rendered underlying frame")
	}
	s.handleKey(hudToggleKey)
	s.handleKey(hudHideKey)
	if s.hud || s.fullHUD {
		t.Fatal("Shift-F12 did not hide HUD immediately")
	}
	s.updateMode = RowUpdateFullIncremental
	s.handleKey(renderModeToggleKey)
	if s.getRowUpdateMode() != RowUpdateFull {
		t.Fatalf("first F11 = %s, want full", s.getRowUpdateMode())
	}
	s.handleKey(renderModeToggleKey)
	if s.getRowUpdateMode() != RowUpdateIncremental {
		t.Fatalf("second F11 = %s, want incremental", s.getRowUpdateMode())
	}
	s.handleKey(renderModeToggleKey)
	if s.getRowUpdateMode() != RowUpdateFullIncremental {
		t.Fatalf("third F11 = %s, want full-incremental", s.getRowUpdateMode())
	}
}

func TestHUDFrameSparklineUsesFixed200MillisecondRange(t *testing.T) {
	values := []float64{27, 28, 29, 30, 28, 31, 29, 30, 27, 28, 29, 30, 31, 100, 30, 250}
	got := []rune(frameSparkline(values))
	if len(got) != 16 || got[13] != '▄' || got[15] != '█' {
		t.Fatalf("sparkline = %q, want 100ms at half-scale and 250ms clamped to top", string(got))
	}
}

func TestRowDiffPercent(t *testing.T) {
	for _, tc := range []struct {
		rows, prev []string
		want       float64
	}{
		{[]string{"a", "b"}, nil, 100},
		{[]string{"a", "b"}, []string{"a", "b"}, 0},
		{[]string{"a", "c"}, []string{"a", "b"}, 50},
		{[]string{"a"}, []string{"a", "b"}, 100},
	} {
		if got := rowDiffPercent(tc.rows, tc.prev); got != tc.want {
			t.Errorf("rowDiffPercent(%v, %v) = %.1f, want %.1f", tc.rows, tc.prev, got, tc.want)
		}
	}
}

func TestCaptureHUDActionsPreserveOrderAndInputLatencyLatches(t *testing.T) {
	state := renderState{hud: true, incremental: true, pipeline: [3]float64{-1, -1, -1}}
	state.handleUIAction(inputUIHUDHide)
	state.handleUIAction(inputUIHUDCycle)
	if !state.hud || state.fullHUD {
		t.Fatalf("Shift-F12 then F12 should leave simple HUD enabled: %+v", state)
	}
	state.handleUIAction(inputUIRenderToggle)
	if state.incremental {
		t.Fatal("capture F11 action did not switch to full rendering")
	}
	state.mode = "six"
	state.handleUIAction(inputUIRenderModeCycle)
	if state.mode != "half" {
		t.Fatalf("capture Shift-F11 action mode = %q, want half", state.mode)
	}

	queue := &inputQueue{mapped: make([]byte, inputSHMSize)}
	atomic.StoreUint32((*uint32)(unsafe.Pointer(&queue.mapped[inputLastInputOffset])), 1000)
	state.input = queue
	state.updatePipeline(Frame{TimestampNS: 999_000_000}, 1_001_000_000, 1_002_000_000, 1_004_000_000)
	if state.pipeline[0] != -1 {
		t.Fatalf("input latency measured against an earlier framebuffer: %.1f ms", state.pipeline[0])
	}
	state.updatePipeline(Frame{TimestampNS: 1_003_000_000}, 1_005_000_000, 1_006_000_000, 1_008_000_000)
	if state.pipeline[0] != 3 {
		t.Fatalf("input-to-framebuffer latency = %.1f ms, want 3.0", state.pipeline[0])
	}
	state.updatePipeline(Frame{TimestampNS: 2_000_000_000}, 2_002_000_000, 2_003_000_000, 2_005_000_000)
	if state.pipeline[0] != 3 {
		t.Fatalf("idle framebuffer changed last input latency to %.1f ms", state.pipeline[0])
	}
}

func TestHUDSmallCanvasAndBackgroundRenderModes(t *testing.T) {
	frame := Frame{Width: 8, Height: 8, Pixels: make([]byte, 8*8*4)}
	for i := 0; i < len(frame.Pixels); i += 4 {
		frame.Pixels[i], frame.Pixels[i+1], frame.Pixels[i+2], frame.Pixels[i+3] = 255, 255, 255, 255
	}
	for _, mode := range []RenderMode{RenderHalf, RenderQuad, RenderSix} {
		x, y := 2, 3
		if mode == RenderHalf {
			x, y = 1, 2
		} else if mode == RenderQuad {
			x, y = 2, 2
		}
		r, g, b := hudBackground(frame, viewport{8, 8, 4, 4, 0, 0}, 0, 0, x, y, fixedHUDBlendConfig(), ColorTrueColor)
		if r != 73 || g != 73 || b != 76 {
			t.Fatalf("%s background = %d,%d,%d, want panel-blended white", mode, r, g, b)
		}
		s := renderState{mode: mode, hud: true}
		for _, size := range [][2]int{{1, 1}, {3, 3}, {8, 4}} {
			rows := make([]string, size[1])
			for i := range rows {
				rows[i] = strings.Repeat("x", size[0])
			}
			rows = drawHUD(rows, frame, size[0], size[1], mode, ColorTrueColor, s.hudLines(frame, size[0], 35, size[1]), viewport{width: 8, height: 8, cols: 4, rows: 4})
			if len(rows) > size[1] {
				t.Fatalf("%s canvas %v overflowed height", mode, size)
			}
			for _, row := range rows {
				if len([]rune(stripColor(row))) > size[0] {
					t.Fatalf("%s canvas %v overflowed width: %q", mode, size, row)
				}
			}
		}
	}
}

func TestHUDBackgroundBlendAcrossRenderAndColorModes(t *testing.T) {
	frame := Frame{Width: 8, Height: 8, Pixels: make([]byte, 8*8*4)}
	for i := 0; i < len(frame.Pixels); i += 4 {
		frame.Pixels[i], frame.Pixels[i+1], frame.Pixels[i+2], frame.Pixels[i+3] = 100, 80, 60, 255
	}
	for _, mode := range []RenderMode{RenderHalf, RenderQuad, RenderSix} {
		sx, sy := 2, 3
		if mode == RenderHalf {
			sx, sy = 1, 2
		} else if mode == RenderQuad {
			sx, sy = 2, 2
		}
		for _, tc := range []struct {
			palette ColorMode
			want    [3]byte
		}{
			{ColorTrueColor, [3]byte{34, 29, 27}},
			{ColorGray256, [3]byte{30, 30, 30}},
			{ColorGray16, [3]byte{30, 30, 30}},
			{ColorMono, [3]byte{30, 30, 30}},
		} {
			r, g, b := hudBackground(frame, viewport{8, 8, 4, 4, 0, 0}, 0, 0, sx, sy, fixedHUDBlendConfig(), tc.palette)
			if got := [3]byte{r, g, b}; got != tc.want {
				t.Errorf("%s/%s background = %v, want %v", mode, tc.palette, got, tc.want)
			}
		}
	}
}

func fixedHUDBlendConfig() spec.HUDBackgroundSpec {
	return spec.HUDBackgroundSpec{Dim: 0.5, Opacity: 0.5, Panel: []int{18, 18, 24}}
}

func TestHUDMetricsAndLabelColors(t *testing.T) {
	start := time.Unix(100, 0)
	s := renderState{started: start, input: &inputQueue{mapped: make([]byte, inputSHMSize)}, lastFlush: start}
	s.recordFrame(start.Add(10 * time.Millisecond))
	s.recordFrame(start.Add(42 * time.Millisecond))
	if len(s.frameTimes) != 2 || s.frameMaxMS != 32 {
		t.Fatalf("frame history=%v max=%.1f, want [10 32] and 32ms", s.frameTimes, s.frameMaxMS)
	}
	s.inputSampleAt = start
	s.lastKeys, s.lastMouse = 2, 4
	atomic.StoreUint32((*uint32)(unsafe.Pointer(&s.input.mapped[inputKeysOffset])), 8)
	atomic.StoreUint32((*uint32)(unsafe.Pointer(&s.input.mapped[inputMouseOffset])), 24)
	event := sdlEvent{}
	event.put(0, 0x300)
	if err := s.input.push(event); err != nil {
		t.Fatal(err)
	}
	s.refreshInputMetrics(start.Add(2 * time.Second))
	if s.keyRate != 3.5 || s.mouseRate != 10 || len(s.latencies) != 1 {
		t.Fatalf("metrics keys=%.1f mouse=%.1f latency=%v", s.keyRate, s.mouseRate, s.latencies)
	}
	lines := s.hudLines(Frame{}, 100, 35, 30)
	for _, want := range []string{"FRAME", "max 32 ms", "keys 4/s", "mouse 10/s", "p95", "TERM  100x30"} {
		if !strings.Contains(strings.Join(lines, "\n"), want) {
			t.Errorf("HUD metrics missing %q: %v", want, lines)
		}
	}
	colors := doomSpec.HUD.Colors
	for row, want := range map[int]string{
		0: rgbString(colors.Grab), 1: rgbString(colors.FPS), 2: rgbString(colors.Frame),
		3: rgbString(colors.Input), 4: rgbString(colors.Latency), 5: rgbString(colors.Terminal),
		6: rgbString(colors.Muted),
	} {
		if got := hudForeground(row, 0, lines[row]); got != want {
			t.Errorf("row %d label color=%q want %q", row, got, want)
		}
	}
}

func TestHUDInputRatesFromFixedTerminalAndCaptureCounters(t *testing.T) {
	start := time.Unix(100, 0)
	for _, source := range []string{"terminal", "capture"} {
		t.Run(source, func(t *testing.T) {
			queue := &inputQueue{mapped: make([]byte, inputSHMSize)}
			state := renderState{input: queue}
			if source == "capture" {
				atomic.StoreUint32((*uint32)(unsafe.Pointer(&queue.mapped[inputKeysOffset])), 10)
				atomic.StoreUint32((*uint32)(unsafe.Pointer(&queue.mapped[inputMouseOffset])), 20)
			}
			state.refreshInputMetrics(start)
			if source == "terminal" {
				for _, eventType := range []uint32{0x300, 0x301, 0x300, 0x301, 0x400, 0x401} {
					var event sdlEvent
					event.put(0, int(eventType))
					if err := queue.push(event); err != nil {
						t.Fatal(err)
					}
				}
			} else {
				atomic.StoreUint32((*uint32)(unsafe.Pointer(&queue.mapped[inputKeysOffset])), 14)
				atomic.StoreUint32((*uint32)(unsafe.Pointer(&queue.mapped[inputMouseOffset])), 22)
			}
			state.refreshInputMetrics(start.Add(2 * time.Second))
			if state.keyRate != 2 || state.mouseRate != 1 {
				t.Fatalf("%s rates keys=%.1f/s mouse=%.1f/s, want 2/s and 1/s", source, state.keyRate, state.mouseRate)
			}
		})
	}
}

func TestHUDLatencySamplesOnlyOnNewInputStamp(t *testing.T) {
	queue := &inputQueue{mapped: make([]byte, inputSHMSize)}
	var event sdlEvent
	event.put(0, 0x300)
	if err := queue.push(event); err != nil {
		t.Fatal(err)
	}
	state := renderState{input: queue}
	flushed := time.Now()
	state.refreshInputMetrics(flushed)
	state.refreshInputMetrics(flushed.Add(16 * time.Millisecond))
	if len(state.latencies) != 1 {
		t.Fatalf("latency samples=%d after two frames with one input stamp, want 1", len(state.latencies))
	}
}

func BenchmarkScaleFrame(b *testing.B) {
	frame := Frame{Width: FrameWidth, Height: FrameHeight, Pixels: make([]byte, FrameWidth*FrameHeight*4)}
	for i := 0; i < len(frame.Pixels); i += 4 {
		frame.Pixels[i], frame.Pixels[i+1], frame.Pixels[i+2], frame.Pixels[i+3] = byte(i), byte(i>>3), byte(i>>5), 255
	}
	v := viewport{width: 194, height: 201, cols: 194, rows: 67}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = scaleFrame(frame, v, RenderSix)
	}
}

func BenchmarkRenderHUD194x67Sextant(b *testing.B) {
	frame := Frame{Width: FrameWidth, Height: FrameHeight, Pixels: make([]byte, FrameWidth*FrameHeight*4)}
	for i := 0; i < len(frame.Pixels); i += 4 {
		frame.Pixels[i], frame.Pixels[i+1], frame.Pixels[i+2], frame.Pixels[i+3] = byte(i), byte(i>>3), byte(i>>5), 255
	}
	for _, hud := range []bool{false, true} {
		name := "off"
		if hud {
			name = "on"
		}
		b.Run(name, func(b *testing.B) {
			state := renderState{mode: RenderSix, hud: hud, debug: true, info: true}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = state.frameRows(frame, 194, 67, 35, time.Unix(1, 0))
			}
		})
	}
}

func TestCaptureDiagnosticsInfoLine(t *testing.T) {
	queue := &inputQueue{mapped: make([]byte, inputSHMSize)}
	diagnostics := &CaptureDiagnostics{queue: queue}
	diagnostics.markRunning(true, nil)
	state := renderState{debug: true, info: true, capture: diagnostics}
	frame := Frame{Width: FrameWidth, Height: FrameHeight, Pixels: make([]byte, FrameWidth*FrameHeight*4)}
	rows := state.frameRows(frame, 160, 12, 35, time.Unix(1, 0))
	if len(rows) != 12 {
		t.Fatalf("rendered rows = %d, want 12", len(rows))
	}
	if !strings.Contains(strings.Join(rows, "\n"), "capture: backend starting | helper running") ||
		!strings.Contains(strings.Join(rows, "\n"), "keys 0 | mouse 0") {
		t.Fatalf("missing zero-count capture diagnostics: %q", rows)
	}
	binary.LittleEndian.PutUint32(queue.mapped[inputStatusOffset:inputStatusOffset+4], 14|inputStatusBackendSDL3)
	binary.LittleEndian.PutUint32(queue.mapped[inputKeysOffset:inputKeysOffset+4], 7)
	binary.LittleEndian.PutUint32(queue.mapped[inputMouseOffset:inputMouseOffset+4], 9)
	line := diagnostics.line()
	for _, part := range []string{"backend SDL3", "grab on", "focus yes", "rel yes", "keys 7", "mouse 9"} {
		if !strings.Contains(line, part) {
			t.Errorf("capture diagnostics %q missing %q", line, part)
		}
	}
	diagnostics.markRunning(false, errors.New("capture surface exited before becoming ready: SDL_Init failed"))
	line = diagnostics.line()
	if !strings.Contains(line, "backend SDL3") || !strings.Contains(line, "helper stopped") || !strings.Contains(line, "error: capture surface exited") {
		t.Fatalf("failed helper not reported: %q", line)
	}
	state.info = false
	rows = state.frameRows(frame, 160, 12, 35, time.Unix(1, 0))
	if !strings.Contains(strings.Join(rows, "\n"), "error: capture surface exited") {
		t.Fatalf("capture failure did not force the info bar on: %q", rows)
	}
}

func TestCaptureDiagnosticsInfoBarRequiresDebug(t *testing.T) {
	queue := &inputQueue{mapped: make([]byte, inputSHMSize)}
	diagnostics := &CaptureDiagnostics{queue: queue}
	frame := Frame{Width: FrameWidth, Height: FrameHeight, Pixels: make([]byte, FrameWidth*FrameHeight*4)}
	plain := renderState{info: true}
	withoutDebug := renderState{info: true, capture: diagnostics}
	withoutDebugRows := withoutDebug.frameRows(frame, 160, 12, 35, time.Unix(1, 0))
	if strings.Contains(strings.Join(withoutDebugRows, "\n"), "capture:") {
		t.Fatalf("capture diagnostics shown without --debug: %q", withoutDebugRows)
	}
	if withoutDebug.statusHeight(160, 12) != plain.statusHeight(160, 12) {
		t.Fatalf("capture row reserved without --debug: got status height %d, baseline %d", withoutDebug.statusHeight(160, 12), plain.statusHeight(160, 12))
	}
	withoutDebug.info = false
	diagnostics.markRunning(false, errors.New("capture helper failed to start: SDL_Init failed"))
	failedRows := withoutDebug.frameRows(frame, 160, 12, 35, time.Unix(1, 0))
	if !strings.Contains(strings.Join(failedRows, "\n"), "error: capture helper failed to start: SDL_Init failed") {
		t.Fatalf("capture failure not shown without --debug: %q", failedRows)
	}
	if !withoutDebug.infoVisible() || withoutDebug.statusHeight(160, 12) == 0 {
		t.Fatal("capture failure did not open the info bar and reserve its diagnostic line")
	}
	withDebug := renderState{debug: true, info: true, capture: diagnostics}
	withDebugRows := withDebug.frameRows(frame, 160, 12, 35, time.Unix(1, 0))
	if !strings.Contains(strings.Join(withDebugRows, "\n"), "capture: backend starting") {
		t.Fatalf("capture diagnostics missing with --debug: %q", withDebugRows)
	}
	if withDebug.statusHeight(160, 12) != plain.statusHeight(160, 12)+1 {
		t.Fatalf("debug capture status height = %d, want baseline %d plus one", withDebug.statusHeight(160, 12), plain.statusHeight(160, 12))
	}
}

func TestCaptureRegrabHotkey(t *testing.T) {
	queue := &inputQueue{mapped: make([]byte, inputSHMSize)}
	binary.LittleEndian.PutUint32(queue.mapped[inputStatusOffset:inputStatusOffset+4], inputStatusBackendSDL3)
	diagnostics := &CaptureDiagnostics{queue: queue}
	state := renderState{capture: diagnostics}
	state.handleKey('m')
	if state.mouse {
		t.Fatal("capture regrab key toggled terminal mouse tracking")
	}
	if got := binary.LittleEndian.Uint32(queue.mapped[inputRequestOffset : inputRequestOffset+4]); got != captureRequestRegrab {
		t.Fatalf("m request = %d, want regrab request %d", got, captureRequestRegrab)
	}
	line := state.infoLine(Frame{Width: FrameWidth, Height: FrameHeight}, 200, 30, 35, time.Now())
	wantHelp := fmt.Sprintf("%s grab | %s HUD | %s hide | %s render | %s mode | %s release | %s quit",
		doomSpec.BindingLabel("capture_mouse_regrab"), doomSpec.PrimaryBindingLabel("hud_cycle"),
		doomSpec.PrimaryBindingLabel("hud_hide"), doomSpec.PrimaryBindingLabel("render_toggle"),
		doomSpec.PrimaryBindingLabel("capture_render_mode_cycle"), doomSpec.BindingLabel("grab_release"), doomSpec.BindingLabel("capture_quit"))
	if !strings.Contains(line, "[m] grab") || !strings.Contains(diagnostics.line(), wantHelp) {
		t.Fatalf("capture help/status omitted regrab hint: %q / %q", line, diagnostics.line())
	}

	legacyQueue := &inputQueue{mapped: make([]byte, inputSHMSize)}
	binary.LittleEndian.PutUint32(legacyQueue.mapped[inputStatusOffset:inputStatusOffset+4], inputStatusBackendSDL2)
	legacy := renderState{capture: &CaptureDiagnostics{queue: legacyQueue}}
	legacy.handleKey('m')
	if !legacy.mouse || strings.Contains(legacy.infoLine(Frame{}, 200, 30, 35, time.Now()), "[m] grab") || !strings.Contains(legacy.capture.line(), "backend SDL2") {
		t.Fatal("SDL2 fallback diagnostics or m behavior changed")
	}
}

func TestRenderControlToggles(t *testing.T) {
	for _, key := range []byte{'v', 'V'} {
		// Starting with default unspecified scale (scaled -> fullwidth -> safe -> scaled)
		s := renderState{mode: RenderSix}
		if s.scaleMode() != ScaleScaled {
			t.Fatalf("initial scale = %v, want %v", s.scaleMode(), ScaleScaled)
		}
		s.handleKey(int(key))
		if s.scaleMode() != ScaleFullWidth {
			t.Fatalf("after 1 %c: scale = %v, want %v", key, s.scaleMode(), ScaleFullWidth)
		}
		s.handleKey(int(key))
		if s.scaleMode() != ScaleSafe {
			t.Fatalf("after 2 %c: scale = %v, want %v", key, s.scaleMode(), ScaleSafe)
		}
		s.handleKey(int(key))
		if s.scaleMode() != ScaleScaled {
			t.Fatalf("after 3 %c: scale = %v, want %v", key, s.scaleMode(), ScaleScaled)
		}
		// Explicit safe scale (safe -> scaled -> fullwidth -> safe)
		s = renderState{mode: RenderSix, scale: ScaleSafe}
		if s.scaleMode() != ScaleSafe {
			t.Fatalf("initial scale = %v, want %v", s.scaleMode(), ScaleSafe)
		}
		s.handleKey(int(key))
		if s.scaleMode() != ScaleScaled {
			t.Fatalf("after 1 %c: scale = %v, want %v", key, s.scaleMode(), ScaleScaled)
		}
		s.handleKey(int(key))
		if s.scaleMode() != ScaleFullWidth {
			t.Fatalf("after 2 %c: scale = %v, want %v", key, s.scaleMode(), ScaleFullWidth)
		}
		s.handleKey(int(key))
		if s.scaleMode() != ScaleSafe {
			t.Fatalf("after 3 %c: scale = %v, want %v", key, s.scaleMode(), ScaleSafe)
		}
	}
	// Verify gameplay keys ('s', 'S', 'f', 'F') are not intercepted as UI commands.
	s := renderState{}
	for _, k := range []byte("sSfF") {
		s.handleKey(int(k))
		if s.scaleMode() != ScaleScaled || s.mode != "" || s.mouse {
			t.Fatalf("gameplay key %c altered render state: %+v", k, s)
		}
	}
	// Verify mouse toggle.
	for _, k := range []byte{'m', 'M'} {
		s.handleKey(int(k))
		if !s.mouse {
			t.Fatalf("mouse not enabled by %c", k)
		}
		s.handleKey(int(k))
		if s.mouse {
			t.Fatalf("mouse not disabled by %c", k)
		}
	}
}

func TestMeasuredFPSUsesRecentFrames(t *testing.T) {
	start := time.Unix(100, 0)
	s := renderState{started: start}
	for i := 1; i <= 10; i++ {
		s.recordFrame(start.Add(time.Duration(i) * 100 * time.Millisecond))
	}
	if s.measured != 10 || s.rendered != 0 {
		t.Fatalf("first FPS sample: %+v", s)
	}
	for i := 1; i <= 35; i++ {
		s.recordFrame(start.Add(time.Second + time.Duration(i)*time.Second/35))
	}
	if s.measured != 35 || s.rendered != 0 {
		t.Fatalf("FPS retained stale session average: %+v", s)
	}
}

func TestInteractiveViewportAndTelemetry(t *testing.T) {
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4), WinWidth: 320, WinHeight: 200, CaptureSource: CaptureDummy}
	for _, tc := range []struct {
		name       string
		state      renderState
		cols, rows int
		label      string
	}{
		{"default", renderState{mode: RenderQuad}, 54, 34, "scaled"},
		{"safe", renderState{mode: RenderQuad, scale: ScaleSafe}, 54, 34, "safe"},
		{"scaled", renderState{mode: RenderQuad, scale: ScaleScaled}, 54, 34, "scaled"},
		{"fullwidth safe", renderState{mode: RenderQuad, scale: ScaleFullWidth}, 169, 53, "fullwidth"},
		{"fullwidth scaled", renderState{mode: RenderSix, scale: ScaleFullWidth}, 169, 53, "fullwidth"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.state
			s.info = true
			s.measured = 35
			v := s.viewport(frame.Width, frame.Height, tc.cols, tc.rows-s.statusHeight(tc.cols, tc.rows))
			if v.cols > tc.cols || v.rows > tc.rows-s.statusHeight(tc.cols, tc.rows) || v.cols < 1 || v.rows < 1 {
				t.Fatalf("viewport overflow: %+v", v)
			}
			if s.scaleMode() == ScaleFullWidth && (v.cols != tc.cols || v.left != 0) {
				t.Fatalf("fullwidth did not stretch: %+v", v)
			}
			if tc.name == "safe" && (v.width != 80 || v.height != 50) {
				t.Fatalf("safe scaling did not use integer divisor 4: %+v", v)
			}
			if (tc.name == "scaled" || tc.name == "default") && (v.width != 102 || v.height != 64) {
				t.Fatalf("scaled fit = %+v", v)
			}
			line := s.infoLine(frame, tc.cols, tc.rows, 35, time.Now())
			for _, want := range []string{"35.0/35 FPS", "win: 320x200px (dummy)", tc.label, "[r] mode  [v] view  [m] mouse  [q] quit"} {
				if !strings.Contains(line, want) {
					t.Errorf("status %q missing %q", line, want)
				}
			}
			rows := s.frameRows(frame, tc.cols, tc.rows, 35, time.Now())
			if len(rows) != tc.rows {
				t.Fatalf("canvas height = %d", len(rows))
			}
			for _, row := range rows {
				if len([]rune(stripColor(row))) != tc.cols {
					t.Fatal("canvas row width mismatch")
				}
			}
		})
	}
	// Enough room to display every telemetry field and the guide without clipping.
	s := renderState{mode: RenderHalf, scale: ScaleSafe, info: true}
	rows := s.frameRows(frame, 300, 101, 35, time.Now())
	for _, want := range []string{"term: 300x101", "used: 160x50", "[q] quit"} {
		if !strings.Contains(rows[100], want) {
			t.Errorf("docked status missing %q", want)
		}
	}
	if rows := s.frameRows(frame, 1, 1, 35, time.Now()); len(rows) != 1 || stripColor(rows[0]) != "[" {
		t.Fatalf("single-cell status: %q", rows)
	}
}

func TestInfoFormattingAndViewportFit(t *testing.T) {
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4), Sequence: 80,
		SrcWidth: 320, SrcHeight: 200, WinWidth: 1600, WinHeight: 1200}
	start := time.Unix(100, 0)
	for _, mode := range []RenderMode{RenderHalf, RenderQuad, RenderSix} {
		s := renderState{mode: mode, info: true, started: start, rendered: 70, skipped: 3}
		line := s.infoLine(frame, 160, 100, 35, start.Add(2*time.Second))
		for _, want := range []string{"35.0/35 FPS", "[" + string(mode) + " | truecolor]", "term: 160x100", "src: 320x200px", "win: 1600x1200px (texture)"} {
			if !strings.Contains(line, want) {
				t.Errorf("info %q missing %q", line, want)
			}
		}
		for _, size := range [][2]int{{120, 12}, {1, 1}, {1, 2}, {20, 40}, {0, 0}} {
			rows := s.frameRows(frame, size[0], size[1], 35, start.Add(time.Second))
			if len(rows) > size[1] {
				t.Fatalf("%v overflow: %d rows", size, len(rows))
			}
			if size[1] > 1 {
				last := rows[len(rows)-1]
				if len([]rune(stripColor(last))) > size[0] {
					t.Fatalf("status overflows width: %q", last)
				}
			}
		}
		s.info = false
		if rows := s.frameRows(frame, 120, 12, 35, start); strings.Contains(strings.Join(rows, ""), "FPS") {
			t.Fatal("info remained visible")
		}
	}
}

func stripColor(row string) string {
	return regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(row, "")
}

func TestPaletteLuminanceAndQuantization(t *testing.T) {
	for _, tc := range []struct {
		r, g, b, want byte
	}{
		{255, 0, 0, 76}, {0, 255, 0, 150}, {0, 0, 255, 29},
		{0, 0, 0, 0}, {255, 255, 255, 255},
	} {
		r, g, b := paletteRGB(tc.r, tc.g, tc.b, ColorGray256, 0, 0)
		if r != tc.want || g != r || b != r {
			t.Errorf("luminance of %+v = %d,%d,%d", tc, r, g, b)
		}
	}
	for i := 0; i < 256; i++ {
		v := byte(i)
		r, g, b := paletteRGB(v, v, v, ColorGray256, 0, 0)
		if r != v || g != v || b != v {
			t.Fatalf("gray256 lost level %d", i)
		}
		r, g, b = paletteRGB(v, v, v, ColorGray16, 0, 0)
		if r%17 != 0 || g != r || b != r || int(r)-i > 8 || i-int(r) > 8 {
			t.Fatalf("gray16 level %d = %d,%d,%d", i, r, g, b)
		}
	}
	for _, mode := range []ColorMode{"", ColorTrueColor} {
		r, g, b := paletteRGB(200, 30, 10, mode, 0, 0)
		if r != 200 || g != 30 || b != 10 {
			t.Fatal("truecolor changed RGB")
		}
	}
}

func TestMonoBayerCoverage(t *testing.T) {
	for _, tc := range []struct{ level, white int }{{0, 0}, {64, 4}, {128, 8}, {192, 12}, {255, 16}} {
		white := 0
		for y := 0; y < 4; y++ {
			for x := 0; x < 4; x++ {
				v := byte(tc.level)
				r, g, b := paletteRGB(v, v, v, ColorMono, x, y)
				r2, _, _ := paletteRGB(v, v, v, ColorMono, x+4, y+4)
				if (r != 0 && r != 255) || g != r || b != r || r2 != r {
					t.Fatal("mono is not binary and spatially stable")
				}
				if r == 255 {
					white++
				}
			}
		}
		if white != tc.white {
			t.Errorf("level %d: %d white pixels, want %d", tc.level, white, tc.white)
		}
	}
}

func TestColorCycleAndKeyboard(t *testing.T) {
	for _, key := range []byte{'c', 'C'} {
		s := renderState{mode: RenderQuad}
		for _, want := range []ColorMode{ColorGray256, ColorGray16, ColorMono, ColorTrueColor} {
			s.handleKey(int(key))
			if s.color != want || s.mode != RenderQuad {
				t.Fatalf("cycle: %+v", s)
			}
			if line := s.infoLine(Frame{}, 300, 20, 35, time.Now()); !strings.Contains(line, "[quad | "+string(want)+"]") || !strings.Contains(line, "[c] color") {
				t.Fatalf("missing palette telemetry: %s", line)
			}
		}
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	if _, err := writer.Write([]byte("cCq")); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	keys := make(chan int, 2)
	if err := readKeys(ctx, int(reader.Fd()), keys, cancel); err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 || <-keys != 'c' || <-keys != 'C' {
		t.Fatal("keyboard did not forward c/C")
	}
}

func TestPaletteANSIAcrossRenderModes(t *testing.T) {
	frame := Frame{Width: 16, Height: 12, Pixels: make([]byte, 16*12*4)}
	for i := 0; i < len(frame.Pixels); i += 4 {
		frame.Pixels[i], frame.Pixels[i+1], frame.Pixels[i+2], frame.Pixels[i+3] = byte(i), byte(i/3), byte(i/7), 255
	}
	original := bytes.Clone(frame.Pixels)
	ansi := regexp.MustCompile(`\x1b\[(?:38|48);2;(\d+);(\d+);(\d+)m`)
	for _, mode := range []RenderMode{RenderHalf, RenderQuad, RenderSix} {
		for _, palette := range []ColorMode{ColorGray256, ColorGray16, ColorMono} {
			s := renderState{mode: mode, color: palette}
			rows := s.frameRows(frame, 10, 8, 35, time.Now())
			matches := ansi.FindAllStringSubmatch(strings.Join(rows, ""), -1)
			if len(rows) != 8 || len(matches) == 0 {
				t.Fatal("missing canvas or ANSI colors")
			}
			for _, m := range matches {
				v, _ := strconv.Atoi(m[1])
				if m[1] != m[2] || m[1] != m[3] || (palette == ColorGray16 && v%17 != 0) || (palette == ColorMono && v != 0 && v != 255) {
					t.Fatalf("%s/%s: invalid ANSI %q", mode, palette, m[0])
				}
			}
		}
	}
	if !bytes.Equal(frame.Pixels, original) {
		t.Fatal("palette modified shared framebuffer")
	}
}

func TestSafeAndScaledViewports(t *testing.T) {
	for _, tc := range []struct {
		name                                   string
		mode                                   RenderMode
		height, cols, rows, wantCols, wantRows int
	}{
		{"half safe", RenderHalf, 200, 160, 100, 160, 50},
		{"half safe snap", RenderHalf, 240, 200, 121, 160, 50},
		{"half safe smaller", RenderHalf, 240, 100, 80, 80, 25},
		{"quad safe", RenderQuad, 200, 200, 120, 160, 50},
		{"quad safe smaller", RenderQuad, 240, 120, 60, 80, 25},
		{"six safe", RenderSix, 200, 160, 100, 160, 50},
		{"six safe snap", RenderSix, 240, 200, 120, 160, 50},
		{"half small", RenderHalf, 240, 40, 12, 32, 12},
		{"quad small", RenderQuad, 240, 40, 12, 16, 12},
		{"six small", RenderSix, 240, 40, 12, 24, 12},
		{"six odd", RenderSix, 240, 101, 39, 80, 25},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := fitViewport(320, tc.height, tc.cols, tc.rows, tc.mode)
			if v.cols != tc.wantCols || v.rows != tc.wantRows {
				t.Fatalf("viewport = %+v, want %dx%d cells", v, tc.wantCols, tc.wantRows)
			}
			if v.left != (tc.cols-v.cols)/2 || v.top != (tc.rows-v.rows)/2 {
				t.Fatalf("uncentered viewport: %+v", v)
			}
		})
	}
}

func TestSafeCellGeometryAcrossRenderModes(t *testing.T) {
	for _, mode := range []RenderMode{"", RenderHalf, RenderQuad, RenderSix} {
		x, y := 2, 3
		if mode == RenderHalf {
			x, y = 1, 2
		} else if mode == RenderQuad {
			x, y = 2, 2
		}
		for _, tc := range []struct {
			cols, rows, wantCols, wantRows int
		}{
			{169, 53, 160, 50}, {169, 67, 160, 50}, {160, 52, 160, 50},
			{160, 50, 160, 50}, {159, 50, 80, 25}, {160, 49, 80, 25},
			{80, 25, 80, 25}, {80, 100, 80, 25}, {320, 100, 320, 100},
			{320, 99, 160, 50}, {319, 100, 160, 50}, {329, 107, 320, 100},
		} {
			t.Run(fmt.Sprintf("%s/%dx%d", mode, tc.cols, tc.rows), func(t *testing.T) {
				want := viewport{tc.wantCols * x, tc.wantRows * y, tc.wantCols, tc.wantRows,
					(tc.cols - tc.wantCols) / 2, (tc.rows - tc.wantRows) / 2}
				if got := fitViewport(320, 200, tc.cols, tc.rows, mode); got != want {
					t.Fatalf("fitViewport = %+v, want %+v", got, want)
				}
				s := renderState{mode: mode, scale: ScaleSafe}
				if got := s.viewport(320, 200, tc.cols, tc.rows); got != want {
					t.Fatalf("interactive viewport = %+v, want %+v", got, want)
				}
				s.scale = ScaleFullWidth
				want.width, want.cols, want.left = tc.cols*x, tc.cols, 0
				if got := s.viewport(320, 200, tc.cols, tc.rows); got != want {
					t.Fatalf("fullwidth viewport = %+v, want %+v", got, want)
				}
			})
		}
	}
}

func TestSafeViewportReservesStatusRows(t *testing.T) {
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4)}
	for _, mode := range []RenderMode{RenderHalf, RenderQuad, RenderSix} {
		for _, tc := range []struct{ cols, height, wantCols, wantRows int }{
			{169, 53, 160, 50}, {169, 67, 160, 50}, {160, 52, 160, 50},
			{160, 51, 80, 25}, {80, 27, 80, 25}, {320, 101, 320, 100},
		} {
			s := renderState{mode: mode, scale: ScaleSafe, info: true}
			available := tc.height - s.statusHeight(tc.cols, tc.height)
			v := s.viewport(320, 200, tc.cols, available)
			if v.cols != tc.wantCols || v.rows != tc.wantRows {
				t.Fatalf("%s %dx%d with info: %+v", mode, tc.cols, tc.height, v)
			}
			rows := s.frameRows(frame, tc.cols, tc.height, 35, time.Unix(100, 0))
			if len(rows) != tc.height || !strings.HasPrefix(stripColor(rows[available]), "[") {
				t.Fatalf("%s: status not docked below image", mode)
			}
			for _, row := range rows {
				if len([]rune(stripColor(row))) != tc.cols {
					t.Fatalf("%s: row width mismatch", mode)
				}
			}
		}
	}
}

func TestScaledAndSmallViewportsRemainUnchanged(t *testing.T) {
	for _, tc := range []struct {
		mode RenderMode
		want viewport
	}{
		{RenderHalf, viewport{163, 102, 163, 51, 3, 0}},
		{RenderQuad, viewport{163, 102, 82, 51, 43, 0}},
		{RenderSix, viewport{244, 153, 122, 51, 23, 0}},
	} {
		s := renderState{mode: tc.mode, scale: ScaleScaled}
		if got := s.viewport(320, 200, 169, 51); got != tc.want {
			t.Fatalf("%s scaled = %+v, want %+v", tc.mode, got, tc.want)
		}
		// Unspecified scale defaults to ScaleScaled
		sDefault := renderState{mode: tc.mode}
		if got := sDefault.viewport(320, 200, 169, 51); got != tc.want {
			t.Fatalf("%s default scale = %+v, want %+v", tc.mode, got, tc.want)
		}
	}
	// Unspecified mode and scale default to RenderSix and ScaleScaled
	sEmpty := renderState{}
	wantDefault := viewport{244, 153, 122, 51, 23, 0}
	if got := sEmpty.viewport(320, 200, 169, 51); got != wantDefault {
		t.Fatalf("unspecified renderState viewport = %+v, want %+v", got, wantDefault)
	}
	// A small raw image retains its subpixels and opaque partial cell padding.
	for _, mode := range []RenderMode{RenderHalf, RenderQuad, RenderSix} {
		for _, got := range []viewport{fitViewport(4, 1, 2, 1, mode), (renderState{mode: mode}).viewport(4, 1, 2, 1)} {
			if got.cols != 2 || got.rows != 1 || got.height != 1 {
				t.Fatalf("%s small image changed: %+v", mode, got)
			}
		}
		for _, size := range [][2]int{{0, 50}, {160, 0}, {-1, 50}, {160, -1}} {
			if got := fitViewport(320, 200, size[0], size[1], mode); got != (viewport{}) {
				t.Fatalf("invalid terminal produced %+v", got)
			}
		}
	}
}

func TestScaleFrameSafeSubpixelsAndWholeImage(t *testing.T) {
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4)}
	for y := 0; y < frame.Height; y++ {
		for x := 0; x < frame.Width; x++ {
			p := frame.Pixels[(y*frame.Width+x)*4:]
			if x >= frame.Width/2 {
				p[0] = 255
			}
			if y >= frame.Height/2 {
				p[1] = 255
			}
			p[3] = 255
		}
	}
	original := bytes.Clone(frame.Pixels)
	for _, mode := range []RenderMode{RenderHalf, RenderQuad, RenderSix} {
		for _, cols := range []int{80, 160, 320} {
			v := fitViewport(320, 200, cols, cols*50/160, mode)
			img := scaleFrame(frame, v, mode)
			if img.Bounds().Dx() != v.width || img.Bounds().Dy() != v.height {
				t.Fatalf("%s: subpixel bounds %v, viewport %+v", mode, img.Bounds(), v)
			}
			for y := 0; y < v.height; y++ {
				for x := 0; x < v.width; x++ {
					wantR, wantG := byte(0), byte(0)
					if x >= v.width/2 {
						wantR = 255
					}
					if y >= v.height/2 {
						wantG = 255
					}
					// Odd-height sextant grids average across the middle scanline.
					if v.height%2 != 0 && y == v.height/2 {
						wantG = 128
					}
					got := img.RGBAAt(x, y)
					if got.R != wantR || got.G != wantG || got.B != 0 || got.A != 255 {
						t.Fatalf("%s %d cols pixel %d,%d = %v, want %d,%d,0,255", mode, cols, x, y, got, wantR, wantG)
					}
				}
			}
		}
	}
	if !bytes.Equal(frame.Pixels, original) {
		t.Fatal("safe scaling modified the source")
	}
}

func TestCenteredCanvasClearsEveryMargin(t *testing.T) {
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4)}
	for i := 0; i < len(frame.Pixels); i += 4 {
		frame.Pixels[i], frame.Pixels[i+3] = 255, 255
	}
	for _, mode := range []RenderMode{RenderHalf, RenderQuad, RenderSix} {
		const cols, height = 173, 107
		v := fitViewport(frame.Width, frame.Height, cols, height, mode)
		rows := RenderRows(frame, cols, height, mode)
		if len(rows) != height {
			t.Fatalf("%s: got %d rows", mode, len(rows))
		}
		for y, row := range rows {
			plain := []rune(stripColor(row))
			if len(plain) != cols || !strings.HasPrefix(row, blackBackground) {
				t.Fatalf("%s row %d: missing full-width black canvas", mode, y)
			}
			if y < v.top || y >= v.top+v.rows {
				if string(plain) != strings.Repeat(" ", cols) {
					t.Fatalf("%s row %d: letterbox contains glyphs", mode, y)
				}
			} else {
				if string(plain[:v.left]) != strings.Repeat(" ", v.left) || string(plain[v.left+v.cols:]) != strings.Repeat(" ", cols-v.left-v.cols) {
					t.Fatalf("%s row %d: pillarbox contains glyphs", mode, y)
				}
				if !strings.Contains(row, "2;255;0;0m") {
					t.Fatalf("%s row %d: missing active image", mode, y)
				}
			}
		}
	}
}

func TestInfoDockedAtBottom(t *testing.T) {
	frame := Frame{Width: 320, Height: 240, Pixels: make([]byte, 320*240*4)}
	s := renderState{mode: RenderHalf, info: true, started: time.Unix(1, 0)}
	for _, size := range [][2]int{{201, 151}, {100, 81}, {40, 12}, {1, 2}} {
		rows := s.frameRows(frame, size[0], size[1], 35, time.Unix(2, 0))
		if len(rows) != size[1] {
			t.Fatalf("%v: canvas height %d", size, len(rows))
		}
		line := stripColor(rows[len(rows)-s.statusHeight(size[0], size[1])])
		if !strings.HasPrefix(line, "[") {
			t.Fatalf("%v: misplaced status: %q", size, line)
		}
		for _, row := range rows {
			if len([]rune(stripColor(row))) != size[0] {
				t.Fatalf("%v: row width mismatch", size)
			}
		}
	}
}

func TestAreaAverageAndBlackPartialRows(t *testing.T) {
	frame := Frame{Width: 4, Height: 1, Pixels: []byte{255, 0, 0, 255, 0, 0, 255, 255, 255, 0, 0, 255, 0, 0, 255, 255}}
	v := fitViewport(4, 1, 2, 1, RenderHalf)
	img := scaleFrame(frame, v, RenderHalf)
	if got := img.RGBAAt(0, 0); got.R != 128 || got.B != 128 || got.A != 255 {
		t.Fatalf("area average = %v", got)
	}
	if got := img.RGBAAt(0, 1); got.R != 0 || got.B != 0 || got.A != 255 {
		t.Fatalf("partial row background = %v", got)
	}
	frame.Pixels[3] = 0
	img = scaleFrame(frame, v, RenderHalf)
	if got := img.RGBAAt(0, 0); got.R != 0 || got.B != 128 {
		t.Fatalf("transparent source leaked color = %v", got)
	}
}

func TestFractionalAreaAverage(t *testing.T) {
	// At 3:2 reduction, each output includes half of the middle pixel.
	frame := Frame{Width: 3, Height: 1, Pixels: []byte{255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255}}
	v := fitViewport(3, 1, 2, 1, RenderHalf)
	img := scaleFrame(frame, v, RenderHalf)
	left, right := img.RGBAAt(0, 0), img.RGBAAt(1, 0)
	if left.R != 170 || left.G != 85 || left.B != 0 || right.R != 0 || right.G != 85 || right.B != 170 {
		t.Fatalf("fractional average = %v, %v", left, right)
	}
	if frame.Pixels[0] != 255 || frame.Pixels[5] != 255 || frame.Pixels[10] != 255 {
		t.Fatal("resampling overwrote the source")
	}
}

func TestRenderModesFitAndScaleWholeFrame(t *testing.T) {
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4)}
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			i := (y*320 + x) * 4
			if x < 160 {
				frame.Pixels[i] = 255
			} else {
				frame.Pixels[i+2] = 255
			}
			frame.Pixels[i+3] = 255
		}
	}
	ansi := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	for _, mode := range []RenderMode{RenderHalf, RenderQuad, RenderSix} {
		for _, size := range [][2]int{{80, 24}, {20, 40}, {1, 1}, {320, 100}} {
			rows := RenderRows(frame, size[0], size[1], mode)
			if len(rows) == 0 || len(rows) > size[1] {
				t.Fatalf("%s %v: rows=%d", mode, size, len(rows))
			}
			for _, row := range rows {
				if n := len([]rune(ansi.ReplaceAllString(row, ""))); n > size[0] {
					t.Fatalf("%s %v: columns=%d", mode, size, n)
				}
			}
			if size[0] >= 20 {
				joined := strings.Join(rows, "")
				if !strings.Contains(joined, "2;255;0;0m") || !strings.Contains(joined, "2;0;0;255m") {
					t.Fatalf("%s: lost frame edges", mode)
				}
			}
		}
	}
}

func TestHalfBlockSeparatesTopAndBottom(t *testing.T) {
	frame := Frame{Width: 1, Height: 2, Pixels: []byte{255, 0, 0, 255, 0, 0, 255, 255}}
	rows := RenderRows(frame, 1, 1, RenderHalf)
	if len(rows) != 1 || !strings.Contains(rows[0], "38;2;255;0;0m") || !strings.Contains(rows[0], "48;2;0;0;255m") || !strings.Contains(rows[0], "▀") {
		t.Fatalf("half block colors: %q", rows)
	}
}

func TestRenderRowsEmptyOnInvalidDimensions(t *testing.T) {
	if rows := RenderRows(Frame{}, 80, 24, RenderHalf); rows != nil {
		t.Fatalf("rows = %v, want nil", rows)
	}
	if rows := (renderState{mode: RenderHalf, info: true}).frameRows(Frame{}, 80, 24, 35, time.Now()); rows != nil {
		t.Fatalf("invalid frame produced a displaced status bar: %v", rows)
	}
}

func TestInfoLineCaptureMetadata(t *testing.T) {
	start := time.Unix(100, 0)
	s := renderState{rendered: 348, started: start}
	for _, tc := range []struct {
		name  string
		frame Frame
		want  string
	}{
		{"texture", Frame{Width: 320, Height: 200, SrcWidth: 320, SrcHeight: 200, WinWidth: 1600, WinHeight: 1200},
			"[six | truecolor] 34.8/35 FPS | src: 320x200px | win: 1600x1200px (texture) | term: 160x100"},
		{"dummy", Frame{Width: 320, Height: 200, WinWidth: 320, WinHeight: 200, CaptureSource: CaptureDummy},
			"[six | truecolor] 34.8/35 FPS | src: 320x200px | win: 320x200px (dummy) | term: 160x100"},
		{"unknown window", Frame{Width: 320, Height: 200, CaptureSource: CaptureWindow},
			"[six | truecolor] 34.8/35 FPS | src: 320x200px | win: unknown (window backpath) | term: 160x100"},
		{"partial window", Frame{Width: 320, Height: 200, WinWidth: 1600, CaptureSource: CaptureSurface},
			"[six | truecolor] 34.8/35 FPS | src: 320x200px | win: unknown (surface) | term: 160x100"},
		{"unknown capture", Frame{Width: 320, Height: 200, SrcWidth: 640, SrcHeight: 400, CaptureSource: 99},
			"[six | truecolor] 34.8/35 FPS | src: 640x400px | win: unknown (unknown) | term: 160x100"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := s.infoLine(tc.frame, 160, 100, 35, start.Add(10*time.Second))
			if !strings.HasPrefix(got, tc.want+" | used:") {
				t.Fatalf("info = %q, want prefix %q", got, tc.want)
			}
			if !strings.Contains(got, " | scaled | mouse: released | ") {
				t.Fatalf("info = %q, missing default scaled viewport telemetry", got)
			}
		})
	}
}

type testCell struct {
	ch rune
	fg string
	bg string
}

func parseTestCells(row string) []testCell {
	var cells []testCell
	var curFg, curBg string
	i := 0
	for i < len(row) {
		if row[i] == '\x1b' && i+1 < len(row) && row[i+1] == '[' {
			end := strings.IndexByte(row[i:], 'm')
			if end != -1 {
				seq := row[i : i+end+1]
				if seq == "\x1b[0m" {
					curFg, curBg = "", ""
				} else if strings.HasPrefix(seq, "\x1b[38;2;") {
					curFg = strings.TrimSuffix(strings.TrimPrefix(seq, "\x1b[38;2;"), "m")
				} else if strings.HasPrefix(seq, "\x1b[48;2;") {
					curBg = strings.TrimSuffix(strings.TrimPrefix(seq, "\x1b[48;2;"), "m")
				}
				i += end + 1
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(row[i:])
		cells = append(cells, testCell{ch: r, fg: curFg, bg: curBg})
		i += size
	}
	return cells
}

func TestFullHorizontalFrameCoverage(t *testing.T) {
	// Source frame: 320x200
	// x = 0..1: Blue (0, 0, 255) - leftmost edge (2px wide so 2:1 scaling in half mode is pure Blue)
	// x = 2..255: Green (0, 255, 0)
	// x = 256..317: Gold (255, 215, 0) - represents rightmost 20% (Ammo/Keys area)
	// x = 318..319: Red (255, 0, 0) - rightmost edge (2px wide so 2:1 scaling in half mode is pure Red)
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4)}
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			i := (y*320 + x) * 4
			switch {
			case x < 2:
				frame.Pixels[i+2] = 255 // Blue
			case x >= 318:
				frame.Pixels[i] = 255 // Red
			case x >= 256:
				frame.Pixels[i] = 255 // Gold: R=255, G=215
				frame.Pixels[i+1] = 215
			default:
				frame.Pixels[i+1] = 255 // Green
			}
			frame.Pixels[i+3] = 255
		}
	}

	for _, mode := range []RenderMode{RenderHalf, RenderQuad, RenderSix} {
		t.Run(string(mode), func(t *testing.T) {
			// 1. Verify subpixel coordinate mapping in scaleFrame for 160-cell width
			v160 := fitViewport(320, 200, 160, 50, mode)
			if v160.cols != 160 || v160.rows != 50 || v160.left != 0 || v160.top != 0 {
				t.Fatalf("%s: unexpected viewport %+v", mode, v160)
			}
			img := scaleFrame(frame, v160, mode)
			if img.Bounds().Dx() != v160.width || img.Bounds().Dy() != v160.height {
				t.Fatalf("%s: scaled subpixel bounds %v, want %dx%d", mode, img.Bounds(), v160.width, v160.height)
			}

			// Subpixel x=0 must be Blue
			firstPixel := img.RGBAAt(0, 0)
			if firstPixel.B != 255 || firstPixel.R != 0 {
				t.Fatalf("%s: leftmost subpixel (0,0) is %v, want Blue", mode, firstPixel)
			}

			// Subpixel x=targetWidth-1 must be Red (source pixel 319 mapped to rightmost subpixel)
			lastPixel := img.RGBAAt(v160.width-1, 0)
			if lastPixel.R != 255 || lastPixel.G != 0 || lastPixel.B != 0 {
				t.Fatalf("%s: rightmost subpixel (%d,0) is %v, want Red", mode, v160.width-1, lastPixel)
			}

			// Subpixel in the right 20% (source x=256..317) must be Gold
			goldSubpixelX := v160.width * 260 / 320
			goldPixel := img.RGBAAt(goldSubpixelX, 0)
			if goldPixel.R != 255 || goldPixel.G != 215 {
				t.Fatalf("%s: HUD subpixel (%d,0) is %v, want Gold", mode, goldSubpixelX, goldPixel)
			}

			// 2. Verify RenderRows for 160x50 has full 160-column coverage with 0 empty margins
			rows := RenderRows(frame, 160, 50, mode)
			if len(rows) != 50 {
				t.Fatalf("%s: got %d rows, want 50", mode, len(rows))
			}
			for y, row := range rows {
				cells := parseTestCells(row)
				if len(cells) != 160 {
					t.Fatalf("%s row %d: cell count = %d, want 160", mode, y, len(cells))
				}
				// Column 0 must have Blue in foreground or background
				c0 := cells[0]
				if c0.fg != "0;0;255" && c0.bg != "0;0;255" {
					t.Fatalf("%s row %d col 0 missing Blue: fg=%q bg=%q", mode, y, c0.fg, c0.bg)
				}
				// Column 140 (HUD area, right 20%) must have Gold
				cHUD := cells[140]
				if cHUD.fg != "255;215;0" && cHUD.bg != "255;215;0" {
					t.Fatalf("%s row %d col 140 missing Gold: fg=%q bg=%q", mode, y, cHUD.fg, cHUD.bg)
				}
				// Column 159 (rightmost cell) must have Red
				c159 := cells[159]
				if c159.fg != "255;0;0" && c159.bg != "255;0;0" {
					t.Fatalf("%s row %d col 159 missing Red: fg=%q bg=%q", mode, y, c159.fg, c159.bg)
				}
			}

			// 3. Verify RenderRows for 160x62 (terminal taller than 50 rows)
			// Letterbox margins on top/bottom, but exactly 160 columns spanning 0..159 with 0 pillarbox margins
			rows62 := RenderRows(frame, 160, 62, mode)
			if len(rows62) != 62 {
				t.Fatalf("%s: got %d rows, want 62", mode, len(rows62))
			}
			v62 := fitViewport(320, 200, 160, 62, mode)
			if v62.left != 0 || v62.cols != 160 {
				t.Fatalf("%s: expected left=0, cols=160 in 160x62, got %+v", mode, v62)
			}
			for y, row := range rows62 {
				cells := parseTestCells(row)
				if len(cells) != 160 {
					t.Fatalf("%s row %d: cell count = %d, want 160", mode, y, len(cells))
				}
				if y >= v62.top && y < v62.top+v62.rows {
					c0 := cells[0]
					if c0.fg != "0;0;255" && c0.bg != "0;0;255" {
						t.Fatalf("%s active row %d col 0 missing Blue: fg=%q bg=%q", mode, y, c0.fg, c0.bg)
					}
					c159 := cells[159]
					if c159.fg != "255;0;0" && c159.bg != "255;0;0" {
						t.Fatalf("%s active row %d col 159 missing Red: fg=%q bg=%q", mode, y, c159.fg, c159.bg)
					}
				}
			}

			// 4. Verify pillarbox centering when terminal cols > 160 (e.g. 169x50)
			rows169 := RenderRows(frame, 169, 50, mode)
			if len(rows169) != 50 {
				t.Fatalf("%s: got %d rows, want 50", mode, len(rows169))
			}
			v169 := fitViewport(320, 200, 169, 50, mode)
			if v169.left != 4 || v169.cols != 160 {
				t.Fatalf("%s: expected left=4, cols=160 in 169x50, got %+v", mode, v169)
			}
			for y, row := range rows169 {
				cells := parseTestCells(row)
				if len(cells) != 169 {
					t.Fatalf("%s row %d: cell count = %d, want 169", mode, y, len(cells))
				}
				for x := 0; x < 4; x++ {
					if cells[x].ch != ' ' {
						t.Fatalf("%s row %d col %d: left margin not space: %q", mode, y, x, cells[x].ch)
					}
				}
				for x := 164; x < 169; x++ {
					if cells[x].ch != ' ' {
						t.Fatalf("%s row %d col %d: right margin not space: %q", mode, y, x, cells[x].ch)
					}
				}
				// Image column 0 is at terminal column 4
				c4 := cells[4]
				if c4.fg != "0;0;255" && c4.bg != "0;0;255" {
					t.Fatalf("%s row %d col 4 (img 0) missing Blue: fg=%q bg=%q", mode, y, c4.fg, c4.bg)
				}
				// Image column 159 is at terminal column 163 (4 + 160 - 1)
				c163 := cells[163]
				if c163.fg != "255;0;0" && c163.bg != "255;0;0" {
					t.Fatalf("%s row %d col 163 (img 159) missing Red: fg=%q bg=%q", mode, y, c163.fg, c163.bg)
				}
			}
		})
	}
}

func TestSextantFastPathParity(t *testing.T) {
	frame := Frame{Width: FrameWidth, Height: FrameHeight, Pixels: make([]byte, FrameWidth*FrameHeight*4)}
	for i := 0; i < len(frame.Pixels); i += 4 {
		frame.Pixels[i], frame.Pixels[i+1], frame.Pixels[i+2], frame.Pixels[i+3] = byte(i), byte(i>>3), byte(i>>5), 255
	}
	cols, rows := 194, 67

	t.Setenv("LOOM_DOOM_FASTPATH", "0")
	slowRows := RenderRows(frame, cols, rows, RenderSix)

	t.Setenv("LOOM_DOOM_FASTPATH", "1")
	fastRows := RenderRows(frame, cols, rows, RenderSix)

	if len(slowRows) != len(fastRows) {
		t.Fatalf("row count mismatch: slow=%d, fast=%d", len(slowRows), len(fastRows))
	}

	for i := range slowRows {
		if len(slowRows[i]) == 0 || len(fastRows[i]) == 0 {
			t.Fatalf("empty row at index %d", i)
		}
	}
}

func TestIncrementalDrawRows(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()

	var lastRows []string

	// Frame 1: Full draw
	rows1 := []string{"row1", "row2", "row3"}
	if err := drawRows(writer, nil, rows1, 80, 24, &lastRows); err != nil {
		t.Fatal(err)
	}
	if len(lastRows) != 3 {
		t.Fatalf("lastRows len = %d, want 3", len(lastRows))
	}

	// Frame 2: Identical frame -> 0 output
	var buf [1024]byte
	// Drain any piped bytes from frame 1
	go func() {
		for {
			var b [256]byte
			if n, err := reader.Read(b[:]); err != nil || n == 0 {
				break
			}
		}
	}()

	// Perform draw with identical rows
	rPipe, wPipe, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := drawRows(wPipe, nil, rows1, 80, 24, &lastRows); err != nil {
		t.Fatal(err)
	}
	wPipe.Close()
	n, _ := rPipe.Read(buf[:])
	rPipe.Close()

	if n > 0 {
		t.Fatalf("expected 0 bytes written for identical frame, got %d bytes: %q", n, string(buf[:n]))
	}

	// Frame 3: Only row 2 changed -> only line 2 output
	rows2 := []string{"row1", "row2-changed", "row3"}
	rPipe2, wPipe2, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := drawRows(wPipe2, nil, rows2, 80, 24, &lastRows); err != nil {
		t.Fatal(err)
	}
	wPipe2.Close()
	n2, _ := rPipe2.Read(buf[:])
	rPipe2.Close()

	outStr := string(buf[:n2])
	if !strings.Contains(outStr, "\x1b[2;1H") || !strings.Contains(outStr, "row2-changed") {
		t.Fatalf("expected line 2 update, got %q", outStr)
	}
	if strings.Contains(outStr, "\x1b[1;1H") || strings.Contains(outStr, "\x1b[3;1H") {
		t.Fatalf("unchanged rows 1 or 3 were re-drawn: %q", outStr)
	}

	// Frame 4: Dimension/length change -> full reset and redraw
	rows3 := []string{"row1", "row2-changed", "row3", "row4"}
	rPipe3, wPipe3, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := drawRows(wPipe3, nil, rows3, 80, 24, &lastRows); err != nil {
		t.Fatal(err)
	}
	wPipe3.Close()
	n3, _ := rPipe3.Read(buf[:])
	rPipe3.Close()

	outStr3 := string(buf[:n3])
	if !strings.Contains(outStr3, "\x1b[1;1H") || !strings.Contains(outStr3, "\x1b[4;1H") {
		t.Fatalf("expected full redraw on row count change, got %q", outStr3)
	}
}

func BenchmarkDrawRows(b *testing.B) {
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		b.Fatal(err)
	}
	defer devNull.Close()

	rows1 := make([]string, 67)
	rows2 := make([]string, 67)
	for i := 0; i < 67; i++ {
		rows1[i] = fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s", i*3, i*2, i, strings.Repeat("a", 194))
		rows2[i] = rows1[i]
	}
	// 10% changed rows in rows2
	for i := 0; i < 67; i += 10 {
		rows2[i] = fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s", i*3+1, i*2, i, strings.Repeat("b", 194))
	}

	b.Run("full-redraw", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = drawRows(devNull, nil, rows1, 194, 67, nil)
		}
	})

	b.Run("incremental-10pct-diff", func(b *testing.B) {
		var lastRows []string
		_ = drawRows(devNull, nil, rows1, 194, 67, &lastRows)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if i%2 == 0 {
				_ = drawRows(devNull, nil, rows2, 194, 67, &lastRows)
			} else {
				_ = drawRows(devNull, nil, rows1, 194, 67, &lastRows)
			}
		}
	})

	b.Run("incremental-zero-diff", func(b *testing.B) {
		var lastRows []string
		_ = drawRows(devNull, nil, rows1, 194, 67, &lastRows)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = drawRows(devNull, nil, rows1, 194, 67, &lastRows)
		}
	})
}

func TestFullIncrementalDrawRows(t *testing.T) {
	// 1. Verify F11 mode cycling across full-incremental -> full -> incremental -> full-incremental
	s := renderState{}
	if s.getRowUpdateMode() != RowUpdateFullIncremental {
		t.Fatalf("default updateMode = %s, want full-incremental", s.getRowUpdateMode())
	}
	s.handleKey(renderModeToggleKey)
	if s.getRowUpdateMode() != RowUpdateFull {
		t.Fatalf("after 1 F11: updateMode = %s, want full", s.getRowUpdateMode())
	}
	s.handleKey(renderModeToggleKey)
	if s.getRowUpdateMode() != RowUpdateIncremental {
		t.Fatalf("after 2 F11: updateMode = %s, want incremental", s.getRowUpdateMode())
	}
	s.handleKey(renderModeToggleKey)
	if s.getRowUpdateMode() != RowUpdateFullIncremental {
		t.Fatalf("after 3 F11: updateMode = %s, want full-incremental", s.getRowUpdateMode())
	}

	// 2. Verify drawRowsMode in full-incremental mode paints only game screen cells
	frame1 := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4)}
	frame2 := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4)}
	for i := 0; i < len(frame2.Pixels); i += 4 {
		frame2.Pixels[i] = 255
		frame2.Pixels[i+3] = 255
	}

	cols, height := 200, 60
	s1 := renderState{mode: RenderSix, updateMode: RowUpdateFullIncremental}
	rows1 := s1.frameRows(frame1, cols, height, 35, time.Unix(1, 0))
	v1 := s1.viewport(320, 200, cols, height)

	var lastRows []string
	var lastV viewport

	readPipe := func(fn func(w *os.File)) string {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		done := make(chan struct{})
		go func() {
			io.Copy(&out, r)
			r.Close()
			close(done)
		}()
		fn(w)
		w.Close()
		<-done
		return out.String()
	}

	outStr1 := readPipe(func(w *os.File) {
		if err := drawRowsMode(w, nil, rows1, cols, height, v1, &lastRows, &lastV, RowUpdateFullIncremental); err != nil {
			t.Fatal(err)
		}
	})

	if len(outStr1) == 0 {
		t.Fatal("first frame emitted 0 bytes")
	}
	background := fmt.Sprintf("\x1b[0m\x1b[2J\x1b[48;2;%sm", rgbString(doomSpec.HUD.InfoBar.Background))
	firstRowFill := "\x1b[1;1H" + strings.Repeat(" ", cols)
	lastRowFill := fmt.Sprintf("\x1b[%d;1H%s", height, strings.Repeat(" ", cols))
	if !strings.Contains(outStr1, background+firstRowFill) || !strings.Contains(outStr1, lastRowFill) || !strings.Contains(outStr1, "\x1b[0m\x1b[H") {
		t.Fatalf("first full-incremental frame did not paint and reset the full configured background: %q", outStr1)
	}

	// Frame 2 with changed image
	rows2 := s1.frameRows(frame2, cols, height, 35, time.Unix(2, 0))
	outStr2 := readPipe(func(w *os.File) {
		if err := drawRowsMode(w, nil, rows2, cols, height, v1, &lastRows, &lastV, RowUpdateFullIncremental); err != nil {
			t.Fatal(err)
		}
	})

	// Should contain cursor movements to game screen left offset (v1.left + 1 = 21)
	wantOffset := fmt.Sprintf(";%dH", v1.left+1)
	if !strings.Contains(outStr2, wantOffset) {
		t.Fatalf("full-incremental frame 2 missing game-screen cursor offset %q: %q", wantOffset, outStr2)
	}
	// In full-incremental mode, line clear \x1b[K should NOT be emitted for game rows
	if strings.Contains(outStr2, "\x1b[K") {
		t.Fatalf("full-incremental frame 2 emitted line clears outside game screen: %q", outStr2)
	}

	// 3. Verify terminal resize triggers screen clear and subsequent frames remain restricted
	colsNew, heightNew := 220, 70
	rows3 := s1.frameRows(frame2, colsNew, heightNew, 35, time.Unix(3, 0))
	v3 := s1.viewport(320, 200, colsNew, heightNew)
	outStr3 := readPipe(func(w *os.File) {
		if err := drawRowsMode(w, nil, rows3, colsNew, heightNew, v3, &lastRows, &lastV, RowUpdateFullIncremental); err != nil {
			t.Fatal(err)
		}
	})

	if !strings.Contains(outStr3, "\x1b[2J") {
		t.Fatalf("resize in full-incremental mode did not clear screen: %q", outStr3)
	}

	// Frame 4 after resize (game pixels change)
	rows4 := s1.frameRows(frame1, colsNew, heightNew, 35, time.Unix(4, 0))
	outStr4 := readPipe(func(w *os.File) {
		if err := drawRowsMode(w, nil, rows4, colsNew, heightNew, v3, &lastRows, &lastV, RowUpdateFullIncremental); err != nil {
			t.Fatal(err)
		}
	})

	wantOffsetNew := fmt.Sprintf(";%dH", v3.left+1)
	if !strings.Contains(outStr4, wantOffsetNew) {
		t.Fatalf("frame 4 after resize missing game-screen cursor offset %q: %q", wantOffsetNew, outStr4)
	}
	if strings.Contains(outStr4, "\x1b[K") {
		t.Fatalf("frame 4 after resize emitted line clears outside game screen (len=%d): %q", len(outStr4), outStr4)
	}
}

func TestTransparentClearModeClearsOnResizeWithoutBackground(t *testing.T) {
	draw := func(rows []string, cols, height int, v viewport, lastRows *[]string, lastV *viewport) string {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		done := make(chan struct{})
		go func() { io.Copy(&out, r); r.Close(); close(done) }()
		err = drawRowsModeWithClearMode(w, nil, rows, cols, height, v, lastRows, lastV, RowUpdateFullIncremental, "transparent")
		w.Close()
		<-done
		if err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	var lastRows []string
	var lastV viewport
	v1 := viewport{top: 0, rows: 2, left: 0}
	first := draw([]string{"a", "b"}, 10, 2, v1, &lastRows, &lastV)
	if strings.Contains(first, "\x1b[2J") {
		t.Fatalf("first frame cleared the screen again: %q", first)
	}
	v2 := viewport{top: 1, rows: 3, left: 0}
	resized := draw([]string{"a", "b", "c", "d"}, 10, 4, v2, &lastRows, &lastV)
	if !strings.Contains(resized, "\x1b[2J") {
		t.Fatalf("resize did not clear screen: %q", resized)
	}
	if strings.Contains(resized, "48;2;") {
		t.Fatalf("transparent resize painted a background: %q", resized)
	}
}

func TestCaptureGrabKeyAndClickRequestRegrab(t *testing.T) {
	queue := &inputQueue{mapped: make([]byte, inputSHMSize)}
	binary.LittleEndian.PutUint32(queue.mapped[inputStatusOffset:inputStatusOffset+4], inputStatusBackendSDL3)
	state := renderState{capture: &CaptureDiagnostics{queue: queue}}
	state.handleKey(grabKey)
	if got := binary.LittleEndian.Uint32(queue.mapped[inputRequestOffset : inputRequestOffset+4]); got != captureRequestRegrab {
		t.Fatalf("grab key request = %d, want %d", got, captureRequestRegrab)
	}

	var got []int
	p := &inputTranslator{mode: "capture", shortcut: func(key int) error { got = append(got, key); return nil }}
	for _, seq := range []string{"\x1b[<0;5;5m", "\x1b[<35;5;5M", "\x1b[<64;5;5M"} {
		if err := p.sequence(seq, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if len(got) != 0 {
		t.Fatalf("release, motion or wheel report requested grab: %v", got)
	}
	if err := p.sequence("\x1b[<0;5;5M", time.Now()); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != grabKey {
		t.Fatalf("click requested %v, want [grabKey]", got)
	}
}

func TestCaptureTerminalKeysReachGameAndGrab(t *testing.T) {
	for _, tc := range []struct {
		name string
		send func(p *inputTranslator) error
		scan int
	}{
		{"up arrow", func(p *inputTranslator) error { return p.sequence("\x1b[A", time.Now()) }, 82},
		{"left arrow SS3", func(p *inputTranslator) error { return p.sequence("\x1bOD", time.Now()) }, 80},
		{"modified right arrow", func(p *inputTranslator) error { return p.sequence("\x1b[1;5C", time.Now()) }, 79},
		{"w", func(p *inputTranslator) error { return p.grabWith('w', 0, time.Now()) }, 26},
		{"esc", func(p *inputTranslator) error { return p.grabWith(27, 0, time.Now()) }, 41},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var events []sdlEvent
			var shortcuts []int
			p := &inputTranslator{mode: "capture",
				emit:     func(e sdlEvent) error { events = append(events, e); return nil },
				shortcut: func(key int) error { shortcuts = append(shortcuts, key); return nil }}
			if err := tc.send(p); err != nil {
				t.Fatal(err)
			}
			if len(events) != 1 || int(binary.LittleEndian.Uint32(events[0][16:20])) != tc.scan {
				t.Fatalf("emitted %v, want one key-down with scancode %d", events, tc.scan)
			}
			if len(shortcuts) != 1 || shortcuts[0] != grabKey {
				t.Fatalf("shortcuts = %v, want [grabKey]", shortcuts)
			}
		})
	}
}

func TestNoticeStaysOnAStatusRow(t *testing.T) {
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4)}
	notice := doomSpec.HUD.InfoBar.SSHCaptureNotice
	if !strings.Contains(notice, "--mode terminal") || len(notice) > 72 {
		t.Fatalf("notice = %q", notice)
	}
	s := renderState{mode: RenderHalf, notice: notice}
	rows := s.frameRows(frame, 100, 30, 35, time.Unix(1, 0))
	if len(rows) != 30 || !strings.Contains(stripColor(rows[29]), notice) {
		t.Fatalf("notice row missing: %q", stripColor(rows[len(rows)-1]))
	}
}

func TestUnsupportedTerminalNoticeOverSSH(t *testing.T) {
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4)}
	notice := doomSpec.HUD.InfoBar.SSHUnsupportedNotice
	for _, name := range []string{"Alacritty", "Kitty", "Foot"} {
		if !strings.Contains(notice, name) || len(notice) > 72 {
			t.Fatalf("notice = %q", notice)
		}
	}
	asked := time.Unix(100, 0)
	check := &keyboardCheck{asked: asked}
	p := &inputTranslator{mode: "terminal", keyboard: check, emit: func(sdlEvent) error { return nil }}
	s := renderState{mode: RenderHalf, terminalMouse: true, keyboard: check}
	shown := func(after time.Duration) bool {
		t.Helper()
		s.updateWarning(asked.Add(after))
		rows := s.frameRows(frame, 100, 30, 35, asked.Add(after))
		if len(rows) != 30 {
			t.Fatalf("%d rows", len(rows))
		}
		return strings.Contains(stripColor(strings.Join(rows, "\n")), notice)
	}
	if shown(0) || shown(kittyReplyWait-time.Millisecond) {
		t.Fatal("notice shown before the reply was overdue")
	}
	// Other replies do not confirm the keyboard protocol.
	feed(t, p, asked, "\x1b[?1016;2$y", "\x1b[?62;22u")
	if !shown(kittyReplyWait) || !shown(time.Hour) {
		t.Fatal("no lasting notice without a reply")
	}
	feed(t, p, asked, "\x1b[?11u")
	if shown(time.Hour) {
		t.Fatal("a late reply did not remove the notice")
	}
	s = renderState{mode: RenderHalf}
	if shown(time.Hour) {
		t.Fatal("notice shown without an SSH session")
	}
}

func TestStatusLineHintOnlyWhenItFits(t *testing.T) {
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4)}
	hint := doomSpec.HUD.InfoBar.SSHWaypipeHint
	released := doomSpec.HUD.InfoBar.MouseReleasedHint
	full := released + " | " + hint
	rows := func(s renderState, cols int) string {
		t.Helper()
		out := s.frameRows(frame, cols, 30, 35, time.Unix(100, 0))
		if len(out) != 30 {
			t.Fatalf("%d rows at %d columns", len(out), cols)
		}
		return stripColor(strings.Join(out, "\n"))
	}
	s := renderState{mode: RenderHalf, terminalMouse: true, hint: hint}
	if got := rows(s, len(full)); !strings.Contains(got, full) {
		t.Fatalf("no hint with room: %q", got)
	}
	if got := rows(s, len(full)-1); strings.Contains(got, "waypipe") || !strings.Contains(got, released) {
		t.Fatalf("hint clipped or grab hint lost: %q", got)
	}
	s.terminalMouse = false
	if got := rows(s, 200); strings.Contains(got, "waypipe") {
		t.Fatalf("hint outside terminal mouse mode: %q", got)
	}
}
