package tui

import (
	"fmt"
	"strings"
	"time"

	"ubunatic.com/loom"
	"ubunatic.com/loom-games/internal/snake"
	"ubunatic.com/loom-games/internal/spec"
)

// View manages drawing the Snake game onto a loom.Canvas.
type View struct {
	spec     spec.SnakeSpec
	engine   *snake.Engine
	metrics  *loom.RenderMetrics
	settings *settingsDialog
}

type renderingMode struct {
	spec.RenderingMode
	geometry snake.RenderGeometry
}

func (v *View) renderingMode() renderingMode {
	mode, _ := v.spec.RenderingMode(v.spec.Rendering.Mode)
	return renderingMode{
		RenderingMode: mode,
		geometry: snake.RenderGeometry{
			TerminalPointsWidth:  mode.TerminalCellPoints.Width,
			TerminalPointsHeight: mode.TerminalCellPoints.Height,
			LogicalCellWidth:     mode.LogicalCellPoints.Width,
			LogicalCellHeight:    mode.LogicalCellPoints.Height,
		},
	}
}

// NewView creates a new View renderer.
func NewView(s spec.SnakeSpec, engine *snake.Engine) *View {
	return &View{
		spec:   s,
		engine: engine,
	}
}

func (v *View) style(name string) loom.Style {
	configured := v.spec.UI.Theme[name]
	style := loom.Style{FG: loom.ColorIndex(uint8(configured.FG)), Bold: configured.Bold}
	if configured.BG != nil {
		style.BG = loom.ColorIndex(uint8(*configured.BG))
	}
	return style
}

// Draw renders the appropriate screen based on current engine state.
func (v *View) Draw(c *loom.Canvas, r loom.Rect) {
	cols, rows := c.Cols(), c.Rows()
	if r.W > 0 {
		cols = min(cols, r.W)
	}
	if r.H > 0 {
		rows = min(rows, r.H)
	}
	width, height := v.effectiveGridSize(cols, rows)
	v.engine.SetBounds(width, height)
	snap := v.engine.Snapshot()

	switch snap.State {
	case snake.StateTitle:
		v.DrawTitle(c, snap)
	case snake.StateRunning, snake.StatePaused:
		v.DrawGameplay(c, snap)
	case snake.StateGameOver:
		v.DrawGameOver(c, snap)
	}
	if v.settings != nil && v.settings.open {
		v.drawSettingsOverlay(c)
	}
}

// DrawTitle renders the Title screen matching docs/design/v0/snake-title.ansi.
func (v *View) DrawTitle(c *loom.Canvas, snap snake.Snapshot) {
	totalCols := c.Cols()
	ui := v.spec.UI
	layoutConfig := ui.Layout

	// Row 0: Top bar
	// " Snake                                                      Loom Games  "
	titleLeft := " " + ui.Title
	titleRight := "Loom Games  "
	spaces := totalCols - loom.StringWidth(titleLeft) - loom.StringWidth(titleRight)
	if spaces < 0 {
		spaces = 0
	}
	topBarText := titleLeft + strings.Repeat(" ", spaces) + titleRight
	c.Write(0, 0, topBarText, v.style("bar_header"))

	layout := v.gameplayLayout(c.Cols(), c.Rows(), snap)
	c.DrawBorder(layout.arena, loom.BoxBorderStyleSharp, v.style("border"))

	title := strings.Join(strings.Split(strings.ToUpper(strings.TrimSpace(ui.Title)), ""), " ")
	c.Write(layoutConfig.TitleX, layoutConfig.TitleY, title, v.style("title"))
	c.Write(layoutConfig.TitleX, layoutConfig.TaglineY, ui.Tagline, v.style("tagline"))

	c.Write(layoutConfig.TitleX, layoutConfig.DifficultyLabelY, ui.SettingsDifficulty+":", v.style("heading"))

	for i, option := range v.spec.Difficulty.Options {
		row := layoutConfig.DifficultyOptionsY + i
		if row >= layoutConfig.StartPromptY || row >= layout.footerY {
			break
		}
		interval := v.spec.SpeedDuration(v.spec.Rendering.Mode, option.Name, false) / time.Millisecond
		marker := "  "
		style := v.style("option_normal")
		if string(snap.Difficulty) == option.Name {
			marker = v.spec.Symbols.MenuMarker + " "
			style = v.style("option_active")
		}
		c.Write(layoutConfig.TitleX, row, fmt.Sprintf("%s[%s] %s (%dms)", marker, option.Key, option.Label, interval), style)
	}

	c.Write(layoutConfig.TitleX, layoutConfig.StartPromptY, v.uiText(ui.TitleStartPrompt), v.style("start_prompt"))
	c.Write(layoutConfig.TitleX, layoutConfig.DifficultyHintY, v.uiText(ui.DifficultyHint), v.style("dim_help"))
	if v.settings != nil && v.settings.err != "" {
		c.Write(layoutConfig.TitleX, layoutConfig.SettingsErrorY, ui.SettingsSaveError+": "+v.settings.err, v.style("dim_help"))
	}

	c.Write(layoutConfig.TitleX, layoutConfig.HighScoreY, fmt.Sprintf("%s: %d", ui.HighScoreTitleLabel, snap.HighScore), v.style("high_score"))

	// Bottom key legend follows the arena.
	footer := v.uiText(v.spec.UI.KeysLegendTitle)
	if footerWidth := loom.StringWidth(footer); footerWidth < totalCols {
		footer += strings.Repeat(" ", totalCols-footerWidth)
	}
	c.Write(0, layout.footerY, footer, v.style("bar_footer"))
}

// DrawGameplay renders the gameplay screen matching docs/design/v0/snake-gameplay.ansi.
func (v *View) DrawGameplay(c *loom.Canvas, snap snake.Snapshot) {
	totalCols := c.Cols()

	// Top bar:
	// " Snake                               Score: 140   High: 850   Speed: Normal  "
	// or "[PAUSED]" if paused
	left := " " + v.spec.UI.Title
	writeStatusHeader(c, left, v.gameplayStatus(snap, totalCols-loom.StringWidth(left)), v.spec.Symbols.Truncation, v.style("bar_header"))

	layout := v.gameplayLayout(c.Cols(), c.Rows(), snap)
	c.DrawBorder(layout.arena, loom.BoxBorderStyleSharp, v.style("border"))

	v.drawSnake(c, snap)

	// Bottom bar
	footer := v.uiText(v.spec.UI.KeysLegendGameplay)
	if footerWidth := loom.StringWidth(footer); footerWidth < totalCols {
		footer += strings.Repeat(" ", totalCols-footerWidth)
	}
	c.Write(0, layout.footerY, footer, v.style("bar_footer"))
}

// drawSnake writes a renderer-specific terminal grid into the playable arena.
func (v *View) drawSnake(c *loom.Canvas, snap snake.Snapshot) {
	mode := v.renderingMode()
	grid := snake.RenderSnake(snake.RenderMode(mode.Name), mode.geometry, snap.Width, snap.Height, snap.Body, v.renderSymbols())
	layout := v.gameplayLayout(c.Cols(), c.Rows(), snap)
	foodGrid := snake.RenderedGrid{}
	food := snake.CanvasPoint(mode.geometry, snap.Food)
	foodVisible := snap.Food.X >= 0 && snap.Food.Y >= 0 && food.X >= 0 && food.Y >= 0 && food.X < layout.innerWidth && food.Y < layout.innerHeight
	if foodVisible {
		foodGrid = snake.RenderSnake(snake.RenderMode(mode.Name), mode.geometry, snap.Width, snap.Height, []snake.Point{snap.Food}, v.renderSymbols())
	}
	for y := 0; y < grid.Height && y < layout.innerHeight; y++ {
		for x := 0; x < grid.Width && x < layout.innerWidth; x++ {
			glyph := grid.CellAt(x, y)
			if grid.MaskAt(x, y) != 0 {
				style := v.style("snake_body")
				if foodGrid.MaskAt(x, y) != 0 {
					// One terminal cell can use only one foreground color. Keep the
					// snake foreground and reveal the fruit in the background.
					style.BG = v.style("food").FG
				}
				c.Write(1+x, 2+y, glyph, style)
				continue
			}
			if foodGrid.MaskAt(x, y) != 0 {
				c.Write(1+x, 2+y, foodGrid.CellAt(x, y), v.style("food"))
			}
		}
	}
	if len(snap.Body) > 0 {
		headPoint := snap.Body[0]
		head := snake.CanvasPoint(mode.geometry, headPoint)
		if head.X >= 0 && head.X < layout.innerWidth && head.Y >= 0 && head.Y < layout.innerHeight {
			glyph := v.spec.Symbols.SnakeHeadRight
			headStyle := v.style("snake_head")
			if snake.RenderMode(mode.Name) == snake.RenderModeHalfBlock {
				mask := grid.MaskAt(head.X, head.Y)
				if headPoint.Y*mode.geometry.LogicalCellHeight%mode.geometry.TerminalPointsHeight == 0 {
					glyph = v.spec.Symbols.HalfBlockUpper
					if mask&2 != 0 {
						headStyle.BG = v.style("snake_body").FG
					}
				} else {
					glyph = v.spec.Symbols.HalfBlockLower
					if mask&1 != 0 {
						headStyle.BG = v.style("snake_body").FG
					}
				}
			} else {
				switch snap.Direction {
				case snake.DirUp:
					glyph = v.spec.Symbols.SnakeHeadUp
				case snake.DirDown:
					glyph = v.spec.Symbols.SnakeHeadDown
				case snake.DirLeft:
					glyph = v.spec.Symbols.SnakeHeadLeft
				}
			}
			c.Write(1+head.X, 2+head.Y, glyph, headStyle)
		}
	}
}

// DrawGameOver renders the game over modal overlay matching docs/design/v0/snake-gameover.ansi.
func (v *View) DrawGameOver(c *loom.Canvas, snap snake.Snapshot) {
	totalCols := c.Cols()
	left := " " + v.spec.UI.Title
	writeStatusHeader(c, left, v.gameOverStatus(snap, c.Cols()-loom.StringWidth(left)), v.spec.Symbols.Truncation, v.style("bar_header"))

	layout := v.gameplayLayout(c.Cols(), c.Rows(), snap)
	c.DrawBorder(layout.arena, loom.BoxBorderStyleSharp, v.style("border"))

	v.drawSnake(c, snap)

	boxWidth := min(v.spec.UI.Layout.GameOverWidth, max(0, layout.arena.W-2))
	boxHeight := min(v.spec.UI.Layout.GameOverHeight, max(0, layout.arena.H-2))
	if boxWidth >= 4 && boxHeight >= 3 {
		boxRect := loom.Rect{
			X: layout.arena.X + (layout.arena.W-boxWidth)/2,
			Y: layout.arena.Y + (layout.arena.H-boxHeight)/2,
			W: boxWidth,
			H: boxHeight,
		}
		c.Fill(boxRect, loom.Cell{Text: " "})
		c.DrawBorder(boxRect, loom.BoxBorderStyleSharp, v.style("game_over_border"))

		title := v.spec.UI.GameOverDialogTitle
		titleWidth := loom.StringWidth(title)
		fallbackWidth := loom.StringWidth(v.spec.UI.GameOverDialogFallbackTitle)
		if boxWidth < titleWidth+2 && boxWidth >= fallbackWidth+2 {
			title = v.spec.UI.GameOverDialogFallbackTitle
			titleWidth = fallbackWidth
		}
		if boxWidth >= titleWidth+2 {
			c.Write(boxRect.X+(boxRect.W-titleWidth)/2, boxRect.Y+1, title, v.style("game_over_title"))
		}
		if boxHeight >= 4 {
			scoreLine := fmt.Sprintf("%s: %d   %s: %d", v.spec.UI.ScoreLabel, snap.Score, v.spec.UI.GameOverBestLabel, snap.HighScore)
			scoreWidth := loom.StringWidth(scoreLine)
			if scoreWidth > boxWidth-2 {
				scoreLine = fmt.Sprintf("%s: %d", v.spec.UI.ScoreLabel, snap.Score)
				scoreWidth = loom.StringWidth(scoreLine)
			}
			if scoreWidth <= boxWidth-2 {
				scoreX := boxRect.X + (boxRect.W-scoreWidth)/2
				c.Write(scoreX, boxRect.Y+2, scoreLine, v.style("game_over_score"))
			}
		}
		if boxHeight >= 5 {
			actionY := boxRect.Y + boxRect.H - 2
			playAgain := v.uiText(v.spec.UI.GameOverPlayAgain)
			quit := v.uiText(v.spec.UI.GameOverQuit)
			compact := v.uiText(v.spec.UI.GameOverActionsCompact)
			if boxWidth >= loom.StringWidth(playAgain)+loom.StringWidth(quit)+6 {
				c.Write(boxRect.X+2, actionY, playAgain, v.style("game_over_action_play"))
				c.Write(boxRect.X+boxRect.W-loom.StringWidth(quit)-2, actionY, quit, v.style("game_over_action_quit"))
			} else if boxWidth >= loom.StringWidth(compact)+2 {
				c.Write(boxRect.X+1, actionY, compact, v.style("game_over_action_play"))
			}
		}
	}

	// Bottom bar
	footer := v.uiText(v.spec.UI.KeysLegendGameOver)
	if footerWidth := loom.StringWidth(footer); footerWidth < totalCols {
		footer += strings.Repeat(" ", totalCols-footerWidth)
	}
	c.Write(0, layout.footerY, footer, v.style("bar_footer"))
}

func (v *View) fpsText() string {
	if v.metrics == nil || v.metrics.LoomFPS <= 0 {
		return v.spec.UI.FPSUnavailable
	}
	return fmt.Sprintf("%.*f", v.spec.UI.FPSDecimals, v.metrics.LoomFPS)
}

func (v *View) gameplayStatus(snap snake.Snapshot, width int) string {
	fps := fmt.Sprintf("%s: %s", v.spec.UI.FPSLabel, v.fpsText())
	difficultyLabel := v.difficultyLabel(snap.Difficulty)
	full := fmt.Sprintf("%s: %-5d   %s: %-5d   %s: %s   %s", v.spec.UI.ScoreLabel, snap.Score, v.spec.UI.HighScoreLabel, snap.HighScore, v.spec.UI.SpeedLabel, difficultyLabel, fps)
	compact := fmt.Sprintf("%s:%d %s:%d %s:%s %s", v.spec.UI.ScoreLabelShort, snap.Score, v.spec.UI.HighScoreLabelShort, snap.HighScore, v.spec.UI.SpeedLabelShort, difficultyLabel, fps)
	if snap.State == snake.StatePaused {
		full += "   " + v.spec.UI.PausedLabel
		compact = fmt.Sprintf("%s:%d %s:%d %s %s", v.spec.UI.ScoreLabelShort, snap.Score, v.spec.UI.HighScoreLabelShort, snap.HighScore, v.spec.UI.PausedLabel, fps)
	}
	if loom.StringWidth(full) <= width {
		return full
	}
	return loom.TruncateText(compact, width, v.spec.Symbols.Truncation)
}

func (v *View) difficultyLabel(difficulty snake.Difficulty) string {
	for _, option := range v.spec.Difficulty.Options {
		if option.Name == string(difficulty) {
			return option.Label
		}
	}
	return ""
}

func (v *View) renderSymbols() snake.RenderSymbols {
	return snake.RenderSymbols{
		BodyFullCell: v.spec.Symbols.SnakeBodyFullCell,
		HalfUpper:    v.spec.Symbols.HalfBlockUpper,
		HalfLower:    v.spec.Symbols.HalfBlockLower,
		BrailleBase:  v.spec.Symbols.BrailleBase,
	}
}

func (v *View) gameOverStatus(snap snake.Snapshot, width int) string {
	fps := fmt.Sprintf("%s: %s", v.spec.UI.FPSLabel, v.fpsText())
	full := fmt.Sprintf("%s: %-5d   %s: %-5d   %s   %s", v.spec.UI.ScoreLabel, snap.Score, v.spec.UI.HighScoreLabel, snap.HighScore, v.spec.UI.GameOverLabel, fps)
	if loom.StringWidth(full) <= width {
		return full
	}
	compact := fmt.Sprintf("%s:%d %s:%d %s %s", v.spec.UI.ScoreLabelShort, snap.Score, v.spec.UI.HighScoreLabelShort, snap.HighScore, v.spec.UI.GameOverLabel, fps)
	return loom.TruncateText(compact, width, v.spec.Symbols.Truncation)
}

func (v *View) uiText(value string) string {
	keys := make([]string, 0, len(v.spec.Difficulty.Options))
	for _, option := range v.spec.Difficulty.Options {
		keys = append(keys, strings.ToUpper(option.Key))
	}
	moveKeys := strings.Join([]string{
		v.controlLabel(v.spec.Controls.MoveUp),
		v.controlLabel(v.spec.Controls.MoveDown),
		v.controlLabel(v.spec.Controls.MoveLeft),
		v.controlLabel(v.spec.Controls.MoveRight),
	}, " ")
	placeholders := map[string]string{
		"{DIFFICULTY_KEYS}": strings.Join(keys, ", "),
		"{SETTINGS_KEY}":    v.primaryControlLabel(v.spec.Controls.OpenSettings),
		"{RENDER_KEY}":      v.primaryControlLabel(v.spec.Controls.ToggleRenderingMode),
		"{QUIT_KEY}":        v.primaryControlLabel(v.spec.Controls.Quit),
		"{START_KEYS}":      v.controlLabel(v.spec.Controls.Start),
		"{PAUSE_KEYS}":      v.primaryControlLabel(v.spec.Controls.Pause),
		"{RESTART_KEY}":     v.primaryControlLabel(v.spec.Controls.Restart),
		"{MOVE_KEYS}":       moveKeys,
		"{PREVIOUS_KEYS}":   v.controlLabel(v.spec.Controls.SettingsPrevious),
		"{NEXT_KEYS}":       v.controlLabel(v.spec.Controls.SettingsNext),
		"{CONFIRM_KEYS}":    v.controlLabel(v.spec.Controls.SettingsConfirm),
		"{CANCEL_KEYS}":     v.controlLabel(v.spec.Controls.SettingsCancel),
	}
	for placeholder, replacement := range placeholders {
		value = strings.ReplaceAll(value, placeholder, replacement)
	}
	return value
}

func (v *View) primaryControlLabel(keys []string) string {
	if len(keys) == 0 {
		return ""
	}
	return v.controlLabel(keys[:1])
}

func (v *View) controlLabel(keys []string) string {
	labels := make([]string, 0, len(keys))
	seen := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		canonical := strings.ToLower(key)
		if _, exists := seen[canonical]; exists {
			continue
		}
		seen[canonical] = struct{}{}
		label := strings.ToUpper(key)
		switch canonical {
		case "space":
			label = "Space"
		case "enter":
			label = "Enter"
		case "esc":
			label = "Esc"
		case "up":
			label = v.spec.Symbols.KeyUp
		case "down":
			label = v.spec.Symbols.KeyDown
		case "left":
			label = v.spec.Symbols.KeyLeft
		case "right":
			label = v.spec.Symbols.KeyRight
		case "ctrl-c":
			label = "Ctrl-C"
		case "ctrl-q":
			label = "Ctrl-Q"
		}
		labels = append(labels, label)
	}
	return strings.Join(labels, "/")
}

func writeStatusHeader(c *loom.Canvas, left, right, truncation string, style loom.Style) {
	cols := c.Cols()
	leftWidth := loom.StringWidth(left)
	if leftWidth >= cols {
		c.Write(0, 0, loom.TruncateText(left, cols, ""), style)
		return
	}
	available := cols - leftWidth
	rightWidth := loom.StringWidth(right)
	if rightWidth > available {
		right = loom.TruncateText(right, available, truncation)
		rightWidth = loom.StringWidth(right)
	}
	spaces := max(0, available-rightWidth)
	c.Write(0, 0, left+strings.Repeat(" ", spaces)+right, style)
}

func (v *View) drawSettingsOverlay(c *loom.Canvas) {
	cols, rows := c.Cols(), c.Rows()
	if cols < 4 || rows < 3 {
		return
	}
	w := min(v.spec.UI.SettingsWidth, cols)
	h := min(v.spec.UI.SettingsHeight, rows)
	x := (cols - w) / 2
	y := (rows - h) / 2
	box := loom.Rect{X: x, Y: y, W: w, H: h}
	style := v.style("settings_panel")
	c.Fill(box, loom.Cell{Text: " ", Style: style})
	c.DrawBox(box, loom.BoxBorderStyleSharp, v.spec.UI.SettingsTitle, style)
	if w <= 4 || h <= 3 {
		return
	}
	optionLabel := ""
	if v.settings.selected >= 0 && v.settings.selected < len(v.spec.Difficulty.Options) {
		optionLabel = v.spec.Difficulty.Options[v.settings.selected].Label
	}
	contentWidth := w - 4
	difficultyLine := v.spec.UI.SettingsDifficulty + "   " + v.spec.Symbols.SettingsPreviousMark + " " + optionLabel + " " + v.spec.Symbols.SettingsNextMark
	if loom.StringWidth(difficultyLine) > contentWidth {
		difficultyLine = v.spec.Symbols.SettingsPreviousMark + " " + optionLabel + " " + v.spec.Symbols.SettingsNextMark
	}
	c.Write(x+2, y+1, loom.TruncateText(difficultyLine, contentWidth, v.spec.Symbols.Truncation), v.style("heading"))
	if h > 4 {
		c.Write(x+2, y+3, loom.TruncateText(v.uiText(v.spec.UI.SettingsChooseHelp), contentWidth, v.spec.Symbols.Truncation), v.style("dim_help"))
	}
	if h > 5 {
		c.Write(x+2, y+4, loom.TruncateText(v.uiText(v.spec.UI.SettingsSaveHelp), contentWidth, v.spec.Symbols.Truncation), v.style("dim_help"))
	}
	if h > 6 {
		c.Write(x+2, y+5, loom.TruncateText(v.uiText(v.spec.UI.SettingsCancelHelp), contentWidth, v.spec.Symbols.Truncation), v.style("dim_help"))
	}
	if v.settings.err != "" {
		message := v.spec.UI.SettingsSaveError + ": " + v.settings.err
		c.Write(x+2, y+h-2, loom.TruncateText(message, contentWidth, v.spec.Symbols.Truncation), v.style("game_over_title"))
	}
}
