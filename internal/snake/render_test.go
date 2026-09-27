package snake_test

import (
	"strings"
	"testing"

	"loom-games/internal/snake"
)

func TestBrailleRendererSShape(t *testing.T) {
	body := append(horizontal(0, 12, 0), vertical(12, 1, 4)...)
	body = append(body, horizontal(2, 12, 4)...)
	body = append(body, vertical(2, 5, 8)...)
	body = append(body, horizontal(2, 13, 8)...)

	grid := snake.RenderSnake(snake.RenderModeBraille, 14, 10, body)
	if grid.Width != 7 || grid.Height != 3 {
		t.Fatalf("Braille geometry = %dx%d, want 7x3", grid.Width, grid.Height)
	}
	want := []string{
		"⠛⠛⠛⠛⠛⠛⣿",
		" ⣿⠛⠛⠛⠛⠛",
		" ⠛⠛⠛⠛⠛⠛",
	}
	for y, row := range want {
		if got := grid.Row(y); got != row {
			t.Errorf("S row %d = %q, want %q", y, got, row)
		}
	}
}

func TestBrailleRendererTailShrinksByDot(t *testing.T) {
	tests := []struct {
		name string
		end  int
		want string
	}{
		{name: "four dots", end: 6, want: "⣿⣿"},
		{name: "three dots", end: 5, want: "⣿⠿"},
		{name: "two dots", end: 4, want: "⣿⠛"},
		{name: "one dot", end: 3, want: "⣿⠉"},
		{name: "gone", end: 2, want: "⣿"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grid := snake.RenderSnake(snake.RenderModeBraille, 2, 8, vertical(0, 0, tt.end))
			if got := strings.TrimSpace(grid.Row(0)) + strings.TrimSpace(grid.Row(1)); got != strings.TrimSpace(tt.want) {
				t.Errorf("tail = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHalfBlockRendererSShape(t *testing.T) {
	body := append(horizontal(0, 6, 0), vertical(6, 1, 4)...)
	body = append(body, horizontal(1, 6, 4)...)
	body = append(body, vertical(1, 5, 8)...)
	body = append(body, horizontal(1, 7, 8)...)

	grid := snake.RenderSnake(snake.RenderModeHalfBlock, 8, 9, body)
	if grid.Width != 8 || grid.Height != 5 {
		t.Fatalf("half-block geometry = %dx%d, want 8x5", grid.Width, grid.Height)
	}
	want := []string{
		"▀▀▀▀▀▀█ ",
		"      █ ",
		" █▀▀▀▀▀ ",
		" █      ",
		" ▀▀▀▀▀▀▀",
	}
	for y, row := range want {
		if got := grid.Row(y); got != row {
			t.Errorf("S row %d = %q, want %q", y, got, row)
		}
		if strings.Trim(grid.Row(y), " ") != "" && strings.ContainsAny(grid.Row(y), "⠁⠂⠄") {
			t.Errorf("half-block row %d contains Braille: %q", y, grid.Row(y))
		}
	}
}

func TestRenderersUseIndependentTerminalGeometry(t *testing.T) {
	body := []snake.Point{{X: 69, Y: 17}}
	braille := snake.RenderSnake(snake.RenderModeBraille, 70, 18, body)
	halfBlock := snake.RenderSnake(snake.RenderModeHalfBlock, 70, 18, body)
	if braille.Width != 35 || braille.Height != 5 {
		t.Errorf("Braille geometry = %dx%d, want 35x5", braille.Width, braille.Height)
	}
	if halfBlock.Width != 70 || halfBlock.Height != 9 {
		t.Errorf("half-block geometry = %dx%d, want 70x9", halfBlock.Width, halfBlock.Height)
	}
}

func horizontal(from, to, y int) []snake.Point {
	points := make([]snake.Point, 0, to-from+1)
	for x := from; x <= to; x++ {
		points = append(points, snake.Point{X: x, Y: y})
	}
	return points
}

func vertical(x, from, to int) []snake.Point {
	points := make([]snake.Point, 0, to-from+1)
	for y := from; y <= to; y++ {
		points = append(points, snake.Point{X: x, Y: y})
	}
	return points
}
