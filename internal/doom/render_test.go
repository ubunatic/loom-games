package doom

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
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
	for _, keys := range []string{"rrriix", "RRRIIZ"} {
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

func TestRenderControlToggles(t *testing.T) {
	for _, keys := range []string{"sfm", "SFM"} {
		s := renderState{mode: RenderHalf}
		for _, key := range []byte(keys) {
			s.handleKey(key)
		}
		if !s.scaled || !s.fullwidth || !s.mouse || s.mode != RenderHalf {
			t.Fatalf("controls did not toggle independently: %+v", s)
		}
		for _, key := range []byte(keys) {
			s.handleKey(key)
		}
		if s.scaled || s.fullwidth || s.mouse {
			t.Fatalf("controls did not toggle back: %+v", s)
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
		{"safe", renderState{mode: RenderQuad}, 54, 34, "safe"},
		{"scaled", renderState{mode: RenderQuad, scaled: true}, 54, 34, "scaled"},
		{"fullwidth safe", renderState{mode: RenderQuad, fullwidth: true}, 169, 53, "fullwidth"},
		{"fullwidth scaled", renderState{mode: RenderSix, scaled: true, fullwidth: true}, 169, 53, "fullwidth"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.state
			s.info = true
			s.measured = 35
			v := s.viewport(frame.Width, frame.Height, tc.cols, tc.rows-s.statusHeight(tc.cols, tc.rows))
			if v.cols > tc.cols || v.rows > tc.rows-s.statusHeight(tc.cols, tc.rows) || v.cols < 1 || v.rows < 1 {
				t.Fatalf("viewport overflow: %+v", v)
			}
			if s.fullwidth && (v.cols != tc.cols || v.left != 0) {
				t.Fatalf("fullwidth did not stretch: %+v", v)
			}
			if tc.name == "safe" && (v.width != 80 || v.height != 50) {
				t.Fatalf("safe scaling did not use integer divisor 4: %+v", v)
			}
			if tc.name == "scaled" && (v.width != 102 || v.height != 64) {
				t.Fatalf("scaled fit = %+v", v)
			}
			line := s.infoLine(frame, tc.cols, tc.rows, 35, time.Now())
			for _, want := range []string{"35.0/35 FPS", "win: 320x200px (dummy)", tc.label, "[r] mode  [s] scale  [f] fullwidth  [m] mouse  [F10/q] quit"} {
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
	s := renderState{mode: RenderHalf, info: true}
	rows := s.frameRows(frame, 300, 101, 35, time.Now())
	for _, want := range []string{"term: 300x101", "used: 160x50", "[F10/q] quit"} {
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
			s.handleKey(key)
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
	keys := make(chan byte, 2)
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
		x, y := 1, 2
		if mode == RenderQuad {
			x = 2
		} else if mode == RenderSix {
			x, y = 2, 3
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
				s := renderState{mode: mode}
				if got := s.viewport(320, 200, tc.cols, tc.rows); got != want {
					t.Fatalf("interactive viewport = %+v, want %+v", got, want)
				}
				s.fullwidth = true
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
			s := renderState{mode: mode, info: true}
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
		s := renderState{mode: tc.mode, scaled: true}
		if got := s.viewport(320, 200, 169, 51); got != tc.want {
			t.Fatalf("%s scaled = %+v, want %+v", tc.mode, got, tc.want)
		}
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
			"[half | truecolor] 34.8/35 FPS | src: 320x200px | win: 1600x1200px (texture) | term: 160x100"},
		{"dummy", Frame{Width: 320, Height: 200, WinWidth: 320, WinHeight: 200, CaptureSource: CaptureDummy},
			"[half | truecolor] 34.8/35 FPS | src: 320x200px | win: 320x200px (dummy) | term: 160x100"},
		{"unknown window", Frame{Width: 320, Height: 200, CaptureSource: CaptureWindow},
			"[half | truecolor] 34.8/35 FPS | src: 320x200px | win: unknown (window backpath) | term: 160x100"},
		{"partial window", Frame{Width: 320, Height: 200, WinWidth: 1600, CaptureSource: CaptureSurface},
			"[half | truecolor] 34.8/35 FPS | src: 320x200px | win: unknown (surface) | term: 160x100"},
		{"unknown capture", Frame{Width: 320, Height: 200, SrcWidth: 640, SrcHeight: 400, CaptureSource: 99},
			"[half | truecolor] 34.8/35 FPS | src: 640x400px | win: unknown (unknown) | term: 160x100"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := s.infoLine(tc.frame, 160, 100, 35, start.Add(10*time.Second)); !strings.HasPrefix(got, tc.want+" | used:") {
				t.Fatalf("info = %q, want %q", got, tc.want)
			}
		})
	}
}
