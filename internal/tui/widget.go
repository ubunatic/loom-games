package tui

import (
	"strings"
	"time"

	"ubunatic.com/loom"
	"ubunatic.com/loom-games/internal/snake"
	"ubunatic.com/loom-games/internal/spec"
	"ubunatic.com/loom-games/internal/storage"
)

// GameWidget implements loom.Widget and loom.Ticker to host the Snake game.
type GameWidget struct {
	spec     spec.SnakeSpec
	engine   *snake.Engine
	view     *View
	settings settingsDialog
	metrics  *loom.RenderMetrics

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
	gw.view.settings = &gw.settings
	return gw
}

// SetRenderMetrics connects Loom's completed-frame measurements to the view.
func (gw *GameWidget) SetRenderMetrics(metrics *loom.RenderMetrics) {
	gw.metrics = metrics
	gw.view.metrics = metrics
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
	if gw.settings.open {
		return 0
	}
	snap := gw.engine.Snapshot()
	if snap.State != snake.StateRunning {
		return 0 // Stop ticking when in Title, Paused, or Game Over
	}
	vertical := snap.Direction == snake.DirUp || snap.Direction == snake.DirDown
	return gw.spec.SpeedDuration(gw.spec.Rendering.Mode, string(snap.Difficulty), vertical)
}

// Tick is called periodically by loom Pane.
func (gw *GameWidget) Tick(now time.Time) {
	if gw.settings.open {
		return
	}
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
	return gw.spec.UI.Layout.ContentHeight
}

// ContentWidth estimates the required width.
func (gw *GameWidget) ContentWidth() int {
	return gw.spec.UI.Layout.ContentWidth
}

// ConsumeKey adapts the game's keyboard handler to Loom's event interface.
func (gw *GameWidget) ConsumeKey(e loom.KeyEvent) loom.EventResult {
	return loom.EventResult{Consumed: true, Quit: gw.HandleKey(e)}
}

// ConsumeMouse adapts the game's mouse handler to Loom's event interface.
func (gw *GameWidget) ConsumeMouse(e loom.MouseEvent) loom.EventResult {
	return loom.EventResult{Consumed: true, Quit: gw.HandleMouse(e)}
}

// HandleKey processes keyboard input. Returns quit=true to exit the game.
func (gw *GameWidget) HandleKey(e loom.KeyEvent) (quit bool) {
	snap := gw.engine.Snapshot()

	// Global Quit keys
	if keyMatches(e, gw.spec.Controls.QuitGlobal) {
		_ = storage.SaveIfHigher(snap.HighScore)
		return true
	}
	if gw.settings.open {
		gw.handleSettingsKey(e)
		return false
	}
	if keyMatches(e, gw.spec.Controls.OpenSettings) {
		gw.openSettings()
		return false
	}
	if keyMatches(e, gw.spec.Controls.ToggleRenderingMode) {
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

func (gw *GameWidget) openSettings() {
	selected := 0
	current := string(gw.engine.Snapshot().Difficulty)
	for i, option := range gw.spec.Difficulty.Options {
		if option.Name == current {
			selected = i
			break
		}
	}
	gw.settings.open = true
	gw.settings.selected = selected
	gw.settings.err = ""
	gw.invalidateView()
}

func (gw *GameWidget) handleSettingsKey(e loom.KeyEvent) {
	options := gw.spec.Difficulty.Options
	if keyMatches(e, gw.spec.Controls.SettingsCancel) {
		gw.settings.open = false
		gw.settings.err = ""
		gw.invalidateView()
		return
	}
	if keyMatches(e, gw.spec.Controls.SettingsPrevious) && len(options) > 0 {
		gw.settings.selected = (gw.settings.selected + len(options) - 1) % len(options)
		gw.settings.err = ""
		gw.invalidateView()
		return
	}
	if keyMatches(e, gw.spec.Controls.SettingsNext) && len(options) > 0 {
		gw.settings.selected = (gw.settings.selected + 1) % len(options)
		gw.settings.err = ""
		gw.invalidateView()
		return
	}
	if keyMatches(e, gw.spec.Controls.SettingsConfirm) && gw.settings.selected < len(options) {
		gw.selectDifficulty(options[gw.settings.selected].Name)
		if gw.settings.err == "" {
			gw.settings.open = false
		}
		gw.invalidateView()
	}
}

func (gw *GameWidget) selectDifficulty(name string) {
	if _, ok := gw.spec.DifficultyOption(name); !ok {
		gw.settings.err = strings.ReplaceAll(gw.spec.UI.UnknownDifficultyError, "{DIFFICULTY}", name)
		gw.invalidateView()
		return
	}
	if err := storage.SaveDifficulty(name); err != nil {
		gw.settings.err = err.Error()
		gw.invalidateView()
		return
	}
	gw.engine.SetDifficulty(snake.Difficulty(name))
	gw.settings.err = ""
	gw.invalidateView()
}

func (gw *GameWidget) invalidateView() {
	if gw.invalidate != nil {
		gw.invalidate()
	}
}

func (gw *GameWidget) toggleRenderingMode() {
	mode, ok := gw.spec.NextRenderingMode(gw.spec.Rendering.Mode)
	if !ok {
		return
	}

	gw.spec.Rendering.Mode = mode.Name
	gw.view = NewView(gw.spec, gw.engine)
	gw.view.settings = &gw.settings
	gw.view.metrics = gw.metrics
	if gw.invalidate != nil {
		gw.invalidate()
	}
}

func (gw *GameWidget) handleKeyTitle(e loom.KeyEvent) (quit bool) {
	if keyMatches(e, gw.spec.Controls.Quit) {
		return true
	}

	options := gw.spec.Difficulty.Options
	if len(options) > 0 && (keyMatches(e, gw.spec.Controls.SettingsPrevious) || keyMatches(e, gw.spec.Controls.SettingsNext)) {
		current := string(gw.engine.Snapshot().Difficulty)
		selected := 0
		for i, option := range options {
			if option.Name == current {
				selected = i
				break
			}
		}
		if keyMatches(e, gw.spec.Controls.SettingsPrevious) {
			selected = (selected + len(options) - 1) % len(options)
		} else {
			selected = (selected + 1) % len(options)
		}
		gw.selectDifficulty(options[selected].Name)
		return false
	}

	for _, option := range gw.spec.Difficulty.Options {
		if keyMatches(e, []string{option.Key}) {
			gw.selectDifficulty(option.Name)
			return false
		}
	}

	// Start game
	if keyMatches(e, gw.spec.Controls.Start) {
		gw.engine.Start(gw.engine.Snapshot().Difficulty)
		return false
	}

	return false
}

func (gw *GameWidget) handleKeyRunning(e loom.KeyEvent) (quit bool) {
	if keyMatches(e, gw.spec.Controls.Quit) {
		_ = storage.SaveIfHigher(gw.engine.Snapshot().HighScore)
		return true
	}

	if keyMatches(e, gw.spec.Controls.Pause) {
		gw.engine.Pause()
		return false
	}

	if keyMatches(e, gw.spec.Controls.Restart) {
		_ = storage.SaveIfHigher(gw.engine.Snapshot().HighScore)
		gw.engine.Start(gw.engine.Snapshot().Difficulty)
		return false
	}

	// Direction controls: Arrow keys, WASD, Vim hjkl
	if keyMatches(e, gw.spec.Controls.MoveUp) {
		gw.engine.ChangeDirection(snake.DirUp)
		return false
	}
	if keyMatches(e, gw.spec.Controls.MoveDown) {
		gw.engine.ChangeDirection(snake.DirDown)
		return false
	}
	if keyMatches(e, gw.spec.Controls.MoveLeft) {
		gw.engine.ChangeDirection(snake.DirLeft)
		return false
	}
	if keyMatches(e, gw.spec.Controls.MoveRight) {
		gw.engine.ChangeDirection(snake.DirRight)
		return false
	}

	return false
}

func (gw *GameWidget) handleKeyPaused(e loom.KeyEvent) (quit bool) {
	if keyMatches(e, gw.spec.Controls.Quit) {
		_ = storage.SaveIfHigher(gw.engine.Snapshot().HighScore)
		return true
	}

	if keyMatches(e, gw.spec.Controls.Pause) {
		gw.engine.Pause()
		return false
	}

	if keyMatches(e, gw.spec.Controls.Restart) {
		_ = storage.SaveIfHigher(gw.engine.Snapshot().HighScore)
		gw.engine.Start(gw.engine.Snapshot().Difficulty)
		return false
	}

	return false
}

func (gw *GameWidget) handleKeyGameOver(e loom.KeyEvent) (quit bool) {
	if keyMatches(e, gw.spec.Controls.Quit) {
		_ = storage.SaveIfHigher(gw.engine.Snapshot().HighScore)
		return true
	}

	if keyMatches(e, gw.spec.Controls.Restart) || keyMatches(e, gw.spec.Controls.Start) {
		gw.engine.Start(gw.engine.Snapshot().Difficulty)
		return false
	}

	return false
}

// HandleMouse satisfies loom.Widget.
func (gw *GameWidget) HandleMouse(e loom.MouseEvent) (quit bool) {
	return false
}

func keyMatches(e loom.KeyEvent, keys []string) bool {
	if e.Is(keys...) {
		return true
	}
	if e.Text == " " {
		for _, key := range keys {
			if key == "space" {
				return true
			}
		}
	}
	return false
}
