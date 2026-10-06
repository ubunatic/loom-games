package tui

import (
	"testing"

	"ubunatic.com/loom"
	"ubunatic.com/loom-games/internal/snake"
	"ubunatic.com/loom-games/internal/spec"
)

func TestFoodUsesActiveRendererGeometry(t *testing.T) {
	tests := []struct {
		name string
		mode string
		food snake.Point
	}{
		{name: "braille", mode: "braille", food: snake.Point{X: 4, Y: 1}},
		{name: "half block lower pixel", mode: "half-block", food: snake.Point{X: 4, Y: 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := spec.LoadSnakeSpec()
			if err != nil {
				t.Fatalf("LoadSnakeSpec failed: %v", err)
			}
			s.Rendering.Mode = tt.mode
			engine := snake.NewEngine(s, 0)
			engine.Food = tt.food
			view := NewView(s, engine)
			canvas := loom.NewCanvas(s.UI.Layout.ContentWidth, s.UI.Layout.ContentHeight)
			snap := engine.Snapshot()
			view.DrawGameplay(canvas, snap)

			mode := view.renderingMode()
			foodCell := snake.CanvasPoint(mode.geometry, tt.food)
			want := snake.RenderSnake(snake.RenderMode(mode.Name), mode.geometry, snap.Width, snap.Height, []snake.Point{tt.food}, view.renderSymbols()).CellAt(foodCell.X, foodCell.Y)
			cells := loom.ParseANSI(canvas.Row(2 + foodCell.Y))
			if got := cells[1+foodCell.X].Text; got != want {
				t.Errorf("food glyph = %q, want renderer glyph %q", got, want)
			}
		})
	}
}

func TestSnakeForegroundComposesOverFruitBackground(t *testing.T) {
	tests := []struct {
		name  string
		mode  string
		snake snake.Point
		food  snake.Point
	}{
		{name: "half block", mode: "half-block", snake: snake.Point{X: 4, Y: 0}, food: snake.Point{X: 4, Y: 1}},
		{name: "braille", mode: "braille", snake: snake.Point{X: 4, Y: 0}, food: snake.Point{X: 4, Y: 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := spec.LoadSnakeSpec()
			if err != nil {
				t.Fatalf("LoadSnakeSpec failed: %v", err)
			}
			s.Rendering.Mode = tt.mode
			engine := snake.NewEngine(s, 0)
			engine.Body = []snake.Point{{X: 0, Y: 0}, tt.snake}
			engine.Food = tt.food
			view := NewView(s, engine)
			canvas := loom.NewCanvas(s.UI.Layout.ContentWidth, s.UI.Layout.ContentHeight)
			snap := engine.Snapshot()
			view.DrawGameplay(canvas, snap)

			mode := view.renderingMode()
			cell := snake.CanvasPoint(mode.geometry, tt.snake)
			want := snake.RenderSnake(snake.RenderMode(mode.Name), mode.geometry, snap.Width, snap.Height, []snake.Point{tt.snake}, view.renderSymbols()).CellAt(cell.X, cell.Y)
			// Assert the composed cell independently of the terminal's color
			// profile, which may intentionally omit SGR codes in CI.
			got := canvas.Get(1+cell.X, 2+cell.Y)
			if got.Text != want {
				t.Errorf("composed glyph = %q, want snake glyph %q", got.Text, want)
			}
			if got.Style.FG != view.style("snake_body").FG || got.Style.BG != view.style("food").FG {
				t.Errorf("composed style = %+v, want snake foreground with fruit background", got.Style)
			}
		})
	}
}

func TestDrawSnakeUsesSpecHeadSymbolAndTheme(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatal(err)
	}
	s.Symbols.SnakeHeadUp = "^"
	engine := snake.NewEngine(s, 0)
	engine.Body = []snake.Point{{X: 4, Y: 2}}
	engine.Direction = snake.DirUp
	view := NewView(s, engine)
	canvas := loom.NewCanvas(s.UI.Layout.ContentWidth, s.UI.Layout.ContentHeight)
	view.DrawGameplay(canvas, engine.Snapshot())

	mode := view.renderingMode()
	cell := snake.CanvasPoint(mode.geometry, engine.Snapshot().Body[0])
	got := canvas.Get(1+cell.X, 2+cell.Y)
	if got.Text != s.Symbols.HalfBlockUpper {
		t.Fatalf("head symbol = %q, want half-block upper symbol %q", got.Text, s.Symbols.HalfBlockUpper)
	}
	if got.Style.FG != view.style("snake_head").FG {
		t.Fatalf("head foreground = %v, want spec theme %v", got.Style.FG, view.style("snake_head").FG)
	}
}
