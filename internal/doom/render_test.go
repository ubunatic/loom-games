package doom

import (
	"regexp"
	"strings"
	"testing"
	"time"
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

func TestHotkeyModeCycleAndInfoToggle(t *testing.T) {
	for _, keys := range []string{"mmmiix", "MMMIIZ"} {
		s := renderState{mode: RenderHalf}
		for i, key := range []byte(keys) {
			s.handleKey(key)
			wantMode := []RenderMode{RenderQuad, RenderSix, RenderHalf, RenderHalf, RenderHalf, RenderHalf}[i]
			if s.mode != wantMode || s.info != (i == 3) {
				t.Fatalf("key %q: state %+v", key, s)
			}
		}
	}
}

func TestInfoFormattingAndViewportFit(t *testing.T) {
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4), Sequence: 80,
		SrcWidth: 320, SrcHeight: 200, WinWidth: 1600, WinHeight: 1200}
	start := time.Unix(100, 0)
	for _, mode := range []RenderMode{RenderHalf, RenderQuad, RenderSix} {
		s := renderState{mode: mode, info: true, started: start, rendered: 70, skipped: 3}
		line := s.infoLine(frame, 160, 100, 35, start.Add(2*time.Second))
		for _, want := range []string{"FPS: 35.0/35", "[" + string(mode) + "]", "term: 160x100 cells", "src: 320x200px", "win: 1600x1200px (texture)"} {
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

func TestSafeAndScaledViewports(t *testing.T) {
	for _, tc := range []struct {
		name                                   string
		mode                                   RenderMode
		height, cols, rows, wantCols, wantRows int
	}{
		{"half native", RenderHalf, 200, 160, 100, 160, 100},
		{"half safe snap", RenderHalf, 240, 200, 121, 160, 120},
		{"half arbitrary", RenderHalf, 240, 100, 80, 100, 38},
		{"quad native", RenderQuad, 200, 200, 120, 160, 100},
		{"quad four by four", RenderQuad, 240, 120, 60, 80, 60},
		{"six partial", RenderSix, 200, 160, 100, 160, 67},
		{"six native", RenderSix, 240, 200, 120, 160, 80},
		{"half small", RenderHalf, 240, 40, 12, 32, 12},
		{"quad small", RenderQuad, 240, 40, 12, 16, 12},
		{"six small", RenderSix, 240, 40, 12, 24, 12},
		{"six odd", RenderSix, 240, 101, 39, 78, 39},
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

func TestInfoImmediatelyBelowCenteredViewport(t *testing.T) {
	frame := Frame{Width: 320, Height: 240, Pixels: make([]byte, 320*240*4)}
	s := renderState{mode: RenderHalf, info: true, started: time.Unix(1, 0)}
	for _, size := range [][2]int{{201, 151}, {100, 81}, {40, 12}, {1, 2}} {
		v := fitViewport(320, 240, size[0], size[1]-1, s.mode)
		rows := s.frameRows(frame, size[0], size[1], 35, time.Unix(2, 0))
		if len(rows) != size[1] {
			t.Fatalf("%v: canvas height %d", size, len(rows))
		}
		line := stripColor(rows[v.top+v.rows])
		if !strings.HasPrefix(line, strings.Repeat(" ", v.left)+"[") {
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
			"[half] FPS: 34.8/35 | src: 320x200px | win: 1600x1200px (texture) | term: 160x100 cells"},
		{"dummy", Frame{Width: 320, Height: 200, WinWidth: 320, WinHeight: 200, CaptureSource: CaptureDummy},
			"[half] FPS: 34.8/35 | src: 320x200px | win: 320x200px (dummy) | term: 160x100 cells"},
		{"unknown window", Frame{Width: 320, Height: 200, CaptureSource: CaptureWindow},
			"[half] FPS: 34.8/35 | src: 320x200px | win: unknown (window backpath) | term: 160x100 cells"},
		{"partial window", Frame{Width: 320, Height: 200, WinWidth: 1600, CaptureSource: CaptureSurface},
			"[half] FPS: 34.8/35 | src: 320x200px | win: unknown (surface) | term: 160x100 cells"},
		{"unknown capture", Frame{Width: 320, Height: 200, SrcWidth: 640, SrcHeight: 400, CaptureSource: 99},
			"[half] FPS: 34.8/35 | src: 640x400px | win: unknown (unknown) | term: 160x100 cells"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := s.infoLine(tc.frame, 160, 100, 35, start.Add(10*time.Second)); got != tc.want {
				t.Fatalf("info = %q, want %q", got, tc.want)
			}
		})
	}
}
