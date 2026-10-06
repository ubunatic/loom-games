package tui_test

import (
	"strings"
	"testing"

	"ubunatic.com/loom"
	"ubunatic.com/loom-games/internal/snake"
	"ubunatic.com/loom-games/internal/spec"
	"ubunatic.com/loom-games/internal/tui"
)

func TestViewsRendering(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatalf("LoadSnakeSpec failed: %v", err)
	}

	engine := snake.NewEngine(s, 850)
	view := tui.NewView(s, engine)

	canvas := loom.NewCanvas(s.UI.Layout.ContentWidth, s.UI.Layout.ContentHeight)

	// Test Title screen rendering
	view.Draw(canvas, canvas.Bounds())
	row0 := canvas.Row(0)
	if !strings.Contains(row0, "Snake") || !strings.Contains(row0, "Loom Games") {
		t.Errorf("title row 0 mismatch: %s", row0)
	}
	row3 := canvas.Row(s.UI.Layout.TitleY)
	if !strings.Contains(row3, "S N A K E") {
		t.Errorf("title row 3 mismatch: %s", row3)
	}
	if highScoreRow := canvas.Row(s.UI.Layout.HighScoreY); !strings.Contains(highScoreRow, s.UI.HighScoreTitleLabel+":") {
		t.Errorf("title high-score row was overwritten: %s", highScoreRow)
	}
	if footer := canvas.Row(canvas.Rows() - 1); !strings.Contains(footer, "[Space/Enter] Play") {
		t.Errorf("title footer mismatch: %s", footer)
	}
	if footer := canvas.Row(canvas.Rows() - 1); !strings.Contains(footer, "[O] Settings") || !strings.Contains(footer, "[M] Render") || !strings.Contains(footer, "[Q] Quit") {
		t.Errorf("title footer hides controls at the default width: %s", footer)
	}

	// Test Gameplay screen rendering
	engine.Start(snake.Difficulty("normal"))
	engine.Score = 140
	canvas.Clear()
	view.Draw(canvas, canvas.Bounds())
	gpRow0 := canvas.Row(0)
	if !strings.Contains(gpRow0, s.UI.ScoreLabel+": 140") || !strings.Contains(gpRow0, s.UI.HighScoreLabel+": 850") {
		t.Errorf("gameplay row 0 mismatch: %s", gpRow0)
	}

	// Test GameOver screen rendering
	engine.Tick()
	// Force Game Over
	engine.Start(snake.Difficulty("normal"))
	engine.Score = 320
	// move snake into wall
	for i := 0; i < 150 && engine.Snapshot().State != snake.StateGameOver; i++ {
		engine.Tick()
	}
	canvas.Clear()
	view.Draw(canvas, canvas.Bounds())
	goRow0 := canvas.Row(0)
	if !strings.Contains(goRow0, s.UI.GameOverLabel) {
		t.Errorf("gameover row 0 mismatch: %s", goRow0)
	}
	gameOverVisible := false
	for y := 0; y < canvas.Rows(); y++ {
		gameOverVisible = gameOverVisible || strings.Contains(canvas.Row(y), s.UI.GameOverDialogTitle)
	}
	if !gameOverVisible {
		t.Error("gameover dialog title was not visible")
	}
}

func TestGameplayBoundsFollowSpecAndPaneSize(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatalf("LoadSnakeSpec failed: %v", err)
	}
	s.Grid.Width = 1000
	s.Grid.Height = 1000

	engine := snake.NewEngine(s, 0)
	view := tui.NewView(s, engine)
	canvas := loom.NewCanvas(42, 12)
	view.Draw(canvas, canvas.Bounds())
	engine.Start(snake.Difficulty("normal"))
	canvas.Clear()
	view.Draw(canvas, canvas.Bounds())

	snap := engine.Snapshot()
	if snap.Width != 40 || snap.Height != 16 {
		t.Fatalf("effective grid = %dx%d, want 40x16 for the shared game grid in a 42x12 pane", snap.Width, snap.Height)
	}
	for i, p := range snap.Body {
		if p.X < 0 || p.X >= snap.Width || p.Y < 0 || p.Y >= snap.Height {
			t.Fatalf("body segment %d at %+v is outside effective grid %dx%d", i, p, snap.Width, snap.Height)
		}
	}
	if snap.Food.X < 0 || snap.Food.X >= snap.Width || snap.Food.Y < 0 || snap.Food.Y >= snap.Height {
		t.Fatalf("food at %+v is outside effective grid %dx%d", snap.Food, snap.Width, snap.Height)
	}
	for i, p := range snap.Body {
		if p == snap.Food {
			t.Fatalf("food at %+v overlaps body segment %d", snap.Food, i)
		}
	}
}

func TestFPSUsesLoomMetricsAndFitsNarrowHeader(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatal(err)
	}
	engine := snake.NewEngine(s, 0)
	engine.Start(snake.Difficulty("hard"))
	widget := tui.NewGameWidget(s, engine)
	metrics := &loom.RenderMetrics{LoomFPS: 37.4}
	widget.SetRenderMetrics(metrics)

	wide := loom.NewCanvas(s.UI.Layout.ContentWidth, s.UI.Layout.ContentHeight)
	widget.Draw(wide, wide.Bounds())
	if row := wide.Row(0); !strings.Contains(row, "FPS: 37.4") {
		t.Fatalf("gameplay header did not render measured Loom FPS: %s", row)
	}
	widget.HandleKey(loom.KeyEvent{Text: s.Controls.ToggleRenderingMode[0]})
	wide.Clear()
	widget.Draw(wide, wide.Bounds())
	if row := wide.Row(0); !strings.Contains(row, "FPS: 37.4") {
		t.Fatalf("render-mode change lost Loom FPS metrics: %s", row)
	}
	metrics.LoomFPS = 0
	wide.Clear()
	widget.Draw(wide, wide.Bounds())
	if row := wide.Row(0); !strings.Contains(row, "FPS: "+s.UI.FPSUnavailable) {
		t.Fatalf("unavailable FPS did not use spec text %q: %s", s.UI.FPSUnavailable, row)
	}

	metrics.LoomFPS = 37.4
	narrow := loom.NewCanvas(42, 12)
	narrow.Clear()
	widget.Draw(narrow, narrow.Bounds())
	if row := narrow.Row(0); !strings.Contains(row, "FPS: 37.4") {
		t.Fatalf("narrow gameplay header lost FPS: %s", row)
	}
}

func TestSettingsOverlayUsesSpecCopyAndFitsNarrowCanvas(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatal(err)
	}
	s.UI.SettingsTitle = "Options"
	engine := snake.NewEngine(s, 0)
	engine.Start(snake.Difficulty("normal"))
	widget := tui.NewGameWidget(s, engine)
	widget.HandleKey(loom.KeyEvent{Text: s.Controls.OpenSettings[0]})

	canvas := loom.NewCanvas(34, 12)
	widget.Draw(canvas, canvas.Bounds())
	text := strings.Builder{}
	for y := 0; y < canvas.Rows(); y++ {
		text.WriteString(canvas.Row(y))
		text.WriteByte('\n')
	}
	if !strings.Contains(text.String(), "Options") || !strings.Contains(text.String(), "Difficulty") {
		t.Fatalf("settings overlay did not use spec labels: %s", text.String())
	}
}

func TestNarrowSettingsShowsSelectedDifficulty(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatal(err)
	}
	for _, option := range s.Difficulty.Options {
		t.Run(option.Name, func(t *testing.T) {
			engine := snake.NewEngine(s, 0)
			engine.SetDifficulty(snake.Difficulty(option.Name))
			widget := tui.NewGameWidget(s, engine)
			widget.HandleKey(loom.KeyEvent{Text: s.Controls.OpenSettings[0]})
			canvas := loom.NewCanvas(20, 8)
			widget.Draw(canvas, canvas.Bounds())
			if row := canvas.Row(1); !strings.Contains(row, "< "+option.Label+" >") {
				t.Fatalf("narrow settings hides the selected difficulty: %s", row)
			}
		})
	}
}
