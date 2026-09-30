package doom

import (
	"strings"
	"testing"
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
	if !strings.Contains(rows[0], "38;2;200;30;10") || !strings.Contains(rows[0], "48;2;200;30;10") || !strings.Contains(rows[0], "▀") {
		t.Fatalf("missing true-color half block: %q", rows[0])
	}
	if got := strings.Count(rows[0], "▀"); got > 80 || got < 1 {
		t.Fatalf("columns = %d, want 1..80", got)
	}
	if len(rows) > 24 {
		t.Fatalf("rows = %d, want at most 24", len(rows))
	}
}

func TestRenderRowsEmptyOnInvalidDimensions(t *testing.T) {
	if rows := RenderRows(Frame{}, 80, 24, RenderHalf); rows != nil {
		t.Fatalf("rows = %v, want nil", rows)
	}
}
