package tui

import (
	"fmt"
	"strings"
	"time"

	"codeberg.org/ubunatic/loom"
	"loom-games/internal/snake"
	"loom-games/internal/spec"
)

// Style palette matching v0 ANSI mocks
var (
	// Top and bottom bar style: FG 231 (white), BG 236 (dark grey)
	StyleBarHeader = loom.Style{
		FG:   loom.ColorIndex(231),
		BG:   loom.ColorIndex(236),
		Bold: true,
	}

	StyleBarFooter = loom.Style{
		FG: loom.ColorIndex(250),
		BG: loom.ColorIndex(236),
	}

	// Border style: FG 244 (medium grey)
	StyleBorder = loom.Style{
		FG: loom.ColorIndex(244),
	}

	// Title screen styles
	StyleTitleGreen = loom.Style{
		FG:   loom.ColorIndex(46),
		Bold: true,
	}
	StyleTitleSub = loom.Style{
		FG: loom.ColorIndex(250),
	}
	StyleHeading = loom.Style{
		FG:   loom.ColorIndex(231),
		Bold: true,
	}
	StyleOptionNormal = loom.Style{
		FG: loom.ColorIndex(244),
	}
	StyleOptionActive = loom.Style{
		FG:   loom.ColorIndex(226),
		Bold: true,
	}
	StyleStartPrompt = loom.Style{
		FG:   loom.ColorIndex(51),
		Bold: true,
	}
	StyleDimHelp = loom.Style{
		FG: loom.ColorIndex(244),
	}
	StyleHighScore = loom.Style{
		FG: loom.ColorIndex(240),
	}

	// Gameplay styles
	StyleSnakeHead = loom.Style{
		FG:   loom.ColorIndex(226),
		Bold: true,
	}
	StyleSnakeBody = loom.Style{
		FG: loom.ColorIndex(46),
	}
	StyleFood = loom.Style{
		FG:   loom.ColorIndex(196),
		Bold: true,
	}

	// Game Over styles
	StyleGameOverBorder = loom.Style{
		FG: loom.ColorIndex(196),
	}
	StyleGameOverTitle = loom.Style{
		FG:   loom.ColorIndex(196),
		Bold: true,
	}
	StyleGameOverScore = loom.Style{
		FG: loom.ColorIndex(231),
	}
	StyleGameOverActionPlay = loom.Style{
		FG:   loom.ColorIndex(46),
		Bold: true,
	}
	StyleGameOverActionQuit = loom.Style{
		FG: loom.ColorIndex(244),
	}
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

	// Row 0: Top bar
	// " Snake                                                      Loom Games  "
	titleLeft := " Snake"
	titleRight := "Loom Games  "
	spaces := totalCols - len(titleLeft) - len(titleRight)
	if spaces < 0 {
		spaces = 0
	}
	topBarText := titleLeft + strings.Repeat(" ", spaces) + titleRight
	c.Write(0, 0, topBarText, StyleBarHeader)

	layout := v.gameplayLayout(c.Cols(), c.Rows(), snap)
	c.DrawBorder(layout.arena, loom.BoxBorderStyleSharp, StyleBorder)

	// Inner content (arena starts at Y=1, inner Y=2 to 20)
	// Row 3 (Y=3 in 0-index): "    S N A K E"
	c.Write(4, 3, "S N A K E", StyleTitleGreen)
	// Row 4 (Y=4): "    Classic Terminal Arcade Game"
	c.Write(4, 4, "Classic Terminal Arcade Game", StyleTitleSub)

	// Row 6 (Y=6): "    Difficulty:"
	c.Write(4, 6, v.spec.UI.SettingsDifficulty+":", StyleHeading)

	for i, option := range v.spec.Difficulty.Options {
		if i >= max(0, layout.footerY-8) {
			break
		}
		difficulty, _ := snake.ParseDifficulty(option.Name)
		interval := v.spec.SpeedDuration(v.spec.Rendering.Mode, difficulty.String(), false) / time.Millisecond
		marker := "  "
		style := StyleOptionNormal
		if snap.Difficulty == difficulty {
			marker = "▶ "
			style = StyleOptionActive
		}
		c.Write(4, 7+i, fmt.Sprintf("%s[%s] %s (%dms)", marker, option.Key, option.Label, interval), style)
	}

	// Row 11 (Y=11): start prompt.
	c.Write(4, 11, v.spec.UI.TitleStartPrompt, StyleStartPrompt)
	// Row 12 (Y=12): "    Use [1-3] to pick speed"
	c.Write(4, 12, v.uiText(v.spec.UI.DifficultyHint), StyleDimHelp)
	if v.settings != nil && v.settings.err != "" {
		c.Write(4, 15, v.spec.UI.SettingsSaveError+": "+v.settings.err, StyleDimHelp)
	}

	// Row 14 (Y=14): "    High Score: <N>"
	c.Write(4, 14, fmt.Sprintf("%s: %d", v.spec.UI.HighScoreTitleLabel, snap.HighScore), StyleHighScore)

	// Bottom key legend follows the arena.
	footer := v.uiText(v.spec.UI.KeysLegendTitle)
	if len(footer) < totalCols {
		footer += strings.Repeat(" ", totalCols-len(footer))
	}
	c.Write(0, layout.footerY, footer, StyleBarFooter)
}

// DrawGameplay renders the gameplay screen matching docs/design/v0/snake-gameplay.ansi.
func (v *View) DrawGameplay(c *loom.Canvas, snap snake.Snapshot) {
	totalCols := c.Cols()

	// Top bar:
	// " Snake                               Score: 140   High: 850   Speed: Normal  "
	// or "[PAUSED]" if paused
	left := " Snake"
	writeStatusHeader(c, left, v.gameplayStatus(snap, totalCols-loom.StringWidth(left)))

	layout := v.gameplayLayout(c.Cols(), c.Rows(), snap)
	c.DrawBorder(layout.arena, loom.BoxBorderStyleSharp, StyleBorder)

	v.drawSnake(c, snap)

	// Bottom bar
	footer := v.uiText(v.spec.UI.KeysLegendGameplay)
	if len(footer) < totalCols {
		footer += strings.Repeat(" ", totalCols-len(footer))
	}
	c.Write(0, layout.footerY, footer, StyleBarFooter)
}

// drawSnake writes a renderer-specific terminal grid into the playable arena.
func (v *View) drawSnake(c *loom.Canvas, snap snake.Snapshot) {
	mode := v.renderingMode()
	grid := snake.RenderSnake(snake.RenderMode(mode.Name), mode.geometry, snap.Width, snap.Height, snap.Body)
	layout := v.gameplayLayout(c.Cols(), c.Rows(), snap)
	foodGrid := snake.RenderedGrid{}
	food := snake.CanvasPoint(mode.geometry, snap.Food)
	foodVisible := snap.Food.X >= 0 && snap.Food.Y >= 0 && food.X >= 0 && food.Y >= 0 && food.X < layout.innerWidth && food.Y < layout.innerHeight
	if foodVisible {
		foodGrid = snake.RenderSnake(snake.RenderMode(mode.Name), mode.geometry, snap.Width, snap.Height, []snake.Point{snap.Food})
	}
	for y := 0; y < grid.Height && y < layout.innerHeight; y++ {
		for x := 0; x < grid.Width && x < layout.innerWidth; x++ {
			glyph := grid.CellAt(x, y)
			if grid.MaskAt(x, y) != 0 {
				style := StyleSnakeBody
				if foodGrid.MaskAt(x, y) != 0 {
					// One terminal cell can use only one foreground color. Keep the
					// snake green in the foreground and reveal the fruit as red behind it.
					style.BG = StyleFood.FG
				}
				c.Write(1+x, 2+y, glyph, style)
				continue
			}
			if foodGrid.MaskAt(x, y) != 0 {
				c.Write(1+x, 2+y, foodGrid.CellAt(x, y), StyleFood)
			}
		}
	}
}

// DrawGameOver renders the game over modal overlay matching docs/design/v0/snake-gameover.ansi.
func (v *View) DrawGameOver(c *loom.Canvas, snap snake.Snapshot) {
	totalCols := c.Cols()
	left := " Snake"
	writeStatusHeader(c, left, v.gameOverStatus(snap, c.Cols()-loom.StringWidth(left)))

	layout := v.gameplayLayout(c.Cols(), c.Rows(), snap)
	c.DrawBorder(layout.arena, loom.BoxBorderStyleSharp, StyleBorder)

	v.drawSnake(c, snap)

	boxWidth := min(38, max(0, layout.arena.W-2))
	boxHeight := min(6, max(0, layout.arena.H-2))
	if boxWidth >= 4 && boxHeight >= 3 {
		boxRect := loom.Rect{
			X: layout.arena.X + (layout.arena.W-boxWidth)/2,
			Y: layout.arena.Y + (layout.arena.H-boxHeight)/2,
			W: boxWidth,
			H: boxHeight,
		}
		c.Fill(boxRect, loom.Cell{Text: " "})
		c.DrawBorder(boxRect, loom.BoxBorderStyleSharp, StyleGameOverBorder)

		title := "GAME OVER"
		if boxWidth < len(title)+2 && boxWidth >= len("OVER")+2 {
			title = "OVER"
		}
		if boxWidth >= len(title)+2 {
			c.Write(boxRect.X+(boxRect.W-len(title))/2, boxRect.Y+1, title, StyleGameOverTitle)
		}
		if boxHeight >= 4 {
			scoreLine := fmt.Sprintf("Score: %d   Best: %d", snap.Score, snap.HighScore)
			if len(scoreLine) > boxWidth-2 {
				scoreLine = fmt.Sprintf("Score: %d", snap.Score)
			}
			if len(scoreLine) <= boxWidth-2 {
				scoreX := boxRect.X + (boxRect.W-len(scoreLine))/2
				c.Write(scoreX, boxRect.Y+2, scoreLine, StyleGameOverScore)
			}
		}
		if boxHeight >= 5 {
			actionY := boxRect.Y + boxRect.H - 2
			if boxWidth >= 28 {
				c.Write(boxRect.X+2, actionY, "[R] Play Again", StyleGameOverActionPlay)
				c.Write(boxRect.X+boxRect.W-len("[Q] Quit")-2, actionY, "[Q] Quit", StyleGameOverActionQuit)
			} else if boxWidth >= len("R: Play Q: Quit")+2 {
				c.Write(boxRect.X+1, actionY, "R: Play Q: Quit", StyleGameOverActionPlay)
			}
		}
	}

	// Bottom bar
	footer := v.uiText(v.spec.UI.KeysLegendGameOver)
	if len(footer) < totalCols {
		footer += strings.Repeat(" ", totalCols-len(footer))
	}
	c.Write(0, layout.footerY, footer, StyleBarFooter)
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
	return loom.TruncateText(compact, width, "…")
}

func (v *View) difficultyLabel(difficulty snake.Difficulty) string {
	for _, option := range v.spec.Difficulty.Options {
		if option.Name == difficulty.Name() {
			return option.Label
		}
	}
	return ""
}

func (v *View) gameOverStatus(snap snake.Snapshot, width int) string {
	fps := fmt.Sprintf("%s: %s", v.spec.UI.FPSLabel, v.fpsText())
	full := fmt.Sprintf("%s: %-5d   %s: %-5d   %s   %s", v.spec.UI.ScoreLabel, snap.Score, v.spec.UI.HighScoreLabel, snap.HighScore, v.spec.UI.GameOverLabel, fps)
	if loom.StringWidth(full) <= width {
		return full
	}
	compact := fmt.Sprintf("%s:%d %s:%d %s %s", v.spec.UI.ScoreLabelShort, snap.Score, v.spec.UI.HighScoreLabelShort, snap.HighScore, v.spec.UI.GameOverLabel, fps)
	return loom.TruncateText(compact, width, "…")
}

func (v *View) uiText(value string) string {
	keys := make([]string, 0, len(v.spec.Difficulty.Options))
	for _, option := range v.spec.Difficulty.Options {
		keys = append(keys, strings.ToUpper(option.Key))
	}
	settingsKey := ""
	if len(v.spec.Controls.OpenSettings) > 0 {
		settingsKey = strings.ToUpper(v.spec.Controls.OpenSettings[0])
	}
	value = strings.ReplaceAll(value, "{DIFFICULTY_KEYS}", strings.Join(keys, ", "))
	return strings.ReplaceAll(value, "{SETTINGS_KEY}", settingsKey)
}

func writeStatusHeader(c *loom.Canvas, left, right string) {
	cols := c.Cols()
	leftWidth := loom.StringWidth(left)
	if leftWidth >= cols {
		c.Write(0, 0, loom.TruncateText(left, cols, ""), StyleBarHeader)
		return
	}
	available := cols - leftWidth
	rightWidth := loom.StringWidth(right)
	if rightWidth > available {
		right = loom.TruncateText(right, available, "…")
		rightWidth = loom.StringWidth(right)
	}
	spaces := max(0, available-rightWidth)
	c.Write(0, 0, left+strings.Repeat(" ", spaces)+right, StyleBarHeader)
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
	style := loom.Style{FG: loom.ColorIndex(250), BG: loom.ColorIndex(236)}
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
	difficultyLine := v.spec.UI.SettingsDifficulty + "   < " + optionLabel + " >"
	if loom.StringWidth(difficultyLine) > contentWidth {
		difficultyLine = "< " + optionLabel + " >"
	}
	c.Write(x+2, y+1, loom.TruncateText(difficultyLine, contentWidth, "…"), StyleHeading)
	if h > 4 {
		c.Write(x+2, y+3, loom.TruncateText(v.spec.UI.SettingsChooseHelp, contentWidth, "…"), StyleDimHelp)
	}
	if h > 5 {
		c.Write(x+2, y+4, loom.TruncateText(v.spec.UI.SettingsSaveHelp, contentWidth, "…"), StyleDimHelp)
	}
	if h > 6 {
		c.Write(x+2, y+5, loom.TruncateText(v.spec.UI.SettingsCancelHelp, contentWidth, "…"), StyleDimHelp)
	}
	if v.settings.err != "" {
		message := v.spec.UI.SettingsSaveError + ": " + v.settings.err
		c.Write(x+2, y+h-2, loom.TruncateText(message, contentWidth, "…"), StyleGameOverTitle)
	}
}
