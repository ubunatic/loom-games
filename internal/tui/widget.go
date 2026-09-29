package tui

import (
	"time"

	"codeberg.org/ubunatic/loom"
	"loom-games/internal/snake"
	"loom-games/internal/spec"
	"loom-games/internal/storage"
)

// GameWidget implements loom.Widget and loom.Ticker to host the Snake game.
type GameWidget struct {
	spec   spec.SnakeSpec
	engine *snake.Engine
	view   *View

	// Invalidate callback provided by loom pane
	invalidate func()
}

// NewGameWidget creates an interactive GameWidget backed by Snake spec and engine.
func NewGameWidget(s spec.SnakeSpec, engine *snake.Engine) *GameWidget {
	gw := &GameWidget{
		spec:   s,
		engine: engine,
		view:   NewView(s, engine),
	}
	return gw
}

// SetInvalidate connects loom Pane's redraw trigger.
func (gw *GameWidget) SetInvalidate(fn func()) {
	gw.invalidate = fn
}

// Draw delegates rendering to the View.
func (gw *GameWidget) Draw(c *loom.Canvas, r loom.Rect) {
	gw.view.Draw(c, r)
}

// TickInterval returns the ticker cadence duration based on current state & difficulty.
func (gw *GameWidget) TickInterval() time.Duration {
	snap := gw.engine.Snapshot()
	if snap.State != snake.StateRunning {
		return 0 // Stop ticking when in Title, Paused, or Game Over
	}
	vertical := snap.Direction == snake.DirUp || snap.Direction == snake.DirDown
	return gw.spec.SpeedDuration(gw.spec.Rendering.Mode, snap.Difficulty.String(), vertical)
}

// Tick is called periodically by loom Pane.
func (gw *GameWidget) Tick(now time.Time) {
	changed, over := gw.engine.Tick()
	if over {
		_ = storage.SaveIfHigher(gw.engine.Snapshot().HighScore)
	}
	if changed && gw.invalidate != nil {
		gw.invalidate()
	}
}

// PaneRequest declares terminal capabilities needed.
func (gw *GameWidget) PaneRequest() loom.PaneRequest {
	return loom.PaneRequest{
		OwnsQuit: true, // We want full control over 'q', 'Ctrl-C', and 'Esc'
	}
}

// ContentHeight estimates the required height.
func (gw *GameWidget) ContentHeight() int {
	return 22
}

// ContentWidth estimates the required width.
func (gw *GameWidget) ContentWidth() int {
	return 72
}

// HandleKey processes keyboard input. Returns quit=true to exit the game.
func (gw *GameWidget) HandleKey(e loom.KeyEvent) (quit bool) {
	snap := gw.engine.Snapshot()

	// Global Quit keys
	if e.Is("ctrl-c", "ctrl-q") {
		_ = storage.SaveIfHigher(snap.HighScore)
		return true
	}
	if e.Is(gw.spec.Controls.ToggleRenderingMode...) {
		gw.toggleRenderingMode()
		return false
	}

	switch snap.State {
	case snake.StateTitle:
		return gw.handleKeyTitle(e)
	case snake.StateRunning:
		return gw.handleKeyRunning(e)
	case snake.StatePaused:
		return gw.handleKeyPaused(e)
	case snake.StateGameOver:
		return gw.handleKeyGameOver(e)
	}

	return false
}

func (gw *GameWidget) toggleRenderingMode() {
	mode, ok := gw.spec.NextRenderingMode(gw.spec.Rendering.Mode)
	if !ok {
		return
	}

	gw.spec.Rendering.Mode = mode.Name
	gw.view = NewView(gw.spec, gw.engine)
	if gw.invalidate != nil {
		gw.invalidate()
	}
}

func (gw *GameWidget) handleKeyTitle(e loom.KeyEvent) (quit bool) {
	if e.Is("q", "Q", "esc") {
		return true
	}

	// Difficulty selection [1-3]
	if e.Is("1") {
		gw.setDifficulty(snake.DifficultyEasy)
		return false
	}
	if e.Is("2") {
		gw.setDifficulty(snake.DifficultyNormal)
		return false
	}
	if e.Is("3") {
		gw.setDifficulty(snake.DifficultyHard)
		return false
	}

	// Start game
	if e.Is("space", "enter") || e.Text == " " {
		gw.engine.Start(gw.engine.Snapshot().Difficulty)
		return false
	}

	return false
}

func (gw *GameWidget) setDifficulty(difficulty snake.Difficulty) {
	gw.engine.SetDifficulty(difficulty)
	_ = storage.SaveDifficulty(difficulty.Name())
}

func (gw *GameWidget) handleKeyRunning(e loom.KeyEvent) (quit bool) {
	if e.Is("q", "Q", "esc") {
		_ = storage.SaveIfHigher(gw.engine.Snapshot().HighScore)
		return true
	}

	if e.Is("space") || e.Text == " " || e.Is("p", "P") {
		gw.engine.Pause()
		return false
	}

	if e.Is("r", "R") {
		_ = storage.SaveIfHigher(gw.engine.Snapshot().HighScore)
		gw.engine.Start(gw.engine.Snapshot().Difficulty)
		return false
	}

	// Direction controls: Arrow keys, WASD, Vim hjkl
	if e.Is("up", "w", "W", "k", "K") {
		gw.engine.ChangeDirection(snake.DirUp)
		return false
	}
	if e.Is("down", "s", "S", "j", "J") {
		gw.engine.ChangeDirection(snake.DirDown)
		return false
	}
	if e.Is("left", "a", "A", "h", "H") {
		gw.engine.ChangeDirection(snake.DirLeft)
		return false
	}
	if e.Is("right", "d", "D", "l", "L") {
		gw.engine.ChangeDirection(snake.DirRight)
		return false
	}

	return false
}

func (gw *GameWidget) handleKeyPaused(e loom.KeyEvent) (quit bool) {
	if e.Is("q", "Q", "esc") {
		_ = storage.SaveIfHigher(gw.engine.Snapshot().HighScore)
		return true
	}

	if e.Is("space", "enter") || e.Text == " " || e.Is("p", "P") {
		gw.engine.Pause()
		return false
	}

	if e.Is("r", "R") {
		_ = storage.SaveIfHigher(gw.engine.Snapshot().HighScore)
		gw.engine.Start(gw.engine.Snapshot().Difficulty)
		return false
	}

	return false
}

func (gw *GameWidget) handleKeyGameOver(e loom.KeyEvent) (quit bool) {
	if e.Is("q", "Q", "esc") {
		_ = storage.SaveIfHigher(gw.engine.Snapshot().HighScore)
		return true
	}

	if e.Is("r", "R", "space", "enter") || e.Text == " " {
		gw.engine.Start(gw.engine.Snapshot().Difficulty)
		return false
	}

	return false
}

// HandleMouse satisfies loom.Widget.
func (gw *GameWidget) HandleMouse(e loom.MouseEvent) (quit bool) {
	return false
}
