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
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4), Sequence: 80}
	start := time.Unix(100, 0)
	for _, mode := range []RenderMode{RenderHalf, RenderQuad, RenderSix} {
		s := renderState{mode: mode, info: true, started: start, rendered: 70, skipped: 3}
		line := s.infoLine(frame, 160, 100, 35, start.Add(2*time.Second))
		for _, want := range []string{"FPS 35.0/35", string(mode), "160x100 cells", "rendered 70 capture 40 skipped 3", "scale"} {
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
				if len([]rune(last)) > size[0] {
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
