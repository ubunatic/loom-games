package tui

import (
	"fmt"
	"strings"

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
	spec   spec.SnakeSpec
	engine *snake.Engine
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
	snap := v.engine.Snapshot()

	switch snap.State {
	case snake.StateTitle:
		v.DrawTitle(c, snap)
	case snake.StateRunning, snake.StatePaused:
		v.DrawGameplay(c, snap)
	case snake.StateGameOver:
		v.DrawGameOver(c, snap)
	}
}

// DrawTitle renders the Title screen matching docs/design/v0/snake-title.ansi.
func (v *View) DrawTitle(c *loom.Canvas, snap snake.Snapshot) {
	totalCols := c.Cols()
	totalRows := c.Rows()
	if totalCols < 72 || totalRows < 22 {
		return
	}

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

	// Arena Border at (0, 1, 72, 20)
	arenaRect := loom.Rect{X: 0, Y: 1, W: 72, H: 20}
	c.DrawBorder(arenaRect, loom.BoxBorderStyleSharp, StyleBorder)

	// Inner content (arena starts at Y=1, inner Y=2 to 20)
	// Row 3 (Y=3 in 0-index): "    S N A K E"
	c.Write(4, 3, "S N A K E", StyleTitleGreen)
	// Row 4 (Y=4): "    Classic Terminal Arcade Game"
	c.Write(4, 4, "Classic Terminal Arcade Game", StyleTitleSub)

	// Row 6 (Y=6): "    Difficulty:"
	c.Write(4, 6, "Difficulty:", StyleHeading)

	// Options
	// Easy
	if snap.Difficulty == snake.DifficultyEasy {
		c.Write(4, 7, "▶ [1] Easy     (150ms)", StyleOptionActive)
	} else {
		c.Write(6, 7, "[1] Easy     (150ms)", StyleOptionNormal)
	}

	// Normal
	if snap.Difficulty == snake.DifficultyNormal {
		c.Write(4, 8, "▶ [2] Normal   (100ms)", StyleOptionActive)
	} else {
		c.Write(6, 8, "[2] Normal   (100ms)", StyleOptionNormal)
	}

	// Hard
	if snap.Difficulty == snake.DifficultyHard {
		c.Write(4, 9, "▶ [3] Hard     (60ms)", StyleOptionActive)
	} else {
		c.Write(6, 9, "[3] Hard     (60ms)", StyleOptionNormal)
	}

	// Row 11 (Y=11): "    Press [Space] or [Enter] to Start"
	c.Write(4, 11, "Press [Space] or [Enter] to Start", StyleStartPrompt)
	// Row 12 (Y=12): "    Use [1-3] to pick speed"
	c.Write(4, 12, "Use [1-3] to pick speed", StyleDimHelp)

	// Row 14 (Y=14): "    High Score: <N>"
	c.Write(4, 14, fmt.Sprintf("High Score: %d", snap.HighScore), StyleHighScore)

	// Row 21 (Y=21): Bottom key legend
	footer := v.spec.UI.KeysLegendTitle
	if len(footer) < totalCols {
		footer += strings.Repeat(" ", totalCols-len(footer))
	}
	c.Write(0, 21, footer, StyleBarFooter)
}

// DrawGameplay renders the gameplay screen matching docs/design/v0/snake-gameplay.ansi.
func (v *View) DrawGameplay(c *loom.Canvas, snap snake.Snapshot) {
	totalCols := c.Cols()
	totalRows := c.Rows()
	if totalCols < 72 || totalRows < 22 {
		return
	}

	// Top bar:
	// " Snake                               Score: 140   High: 850   Speed: Normal  "
	// or "[PAUSED]" if paused
	left := " Snake"
	statusPart := fmt.Sprintf("Score: %-5d   High: %-5d   Speed: %s  ", snap.Score, snap.HighScore, snap.Difficulty.String())
	if snap.State == snake.StatePaused {
		statusPart = fmt.Sprintf("Score: %-5d   High: %-5d   [PAUSED]  ", snap.Score, snap.HighScore)
	}
	spaces := totalCols - len(left) - len(statusPart)
	if spaces < 0 {
		spaces = 0
	}
	topBarText := left + strings.Repeat(" ", spaces) + statusPart
	c.Write(0, 0, topBarText, StyleBarHeader)

	// Arena Border
	arenaRect := loom.Rect{X: 0, Y: 1, W: 72, H: 20}
	c.DrawBorder(arenaRect, loom.BoxBorderStyleSharp, StyleBorder)

	// Draw Food: arena inner starts at (1, 2)
	foodX := 1 + snap.Food.X
	foodY := 2 + snap.Food.Y
	if foodX >= 1 && foodX < 71 && foodY >= 2 && foodY < 20 {
		c.Write(foodX, foodY, v.spec.Symbols.Food, StyleFood)
	}

	// Draw Snake Body & Head
	headGlyph := v.spec.Symbols.SnakeHeadRight
	switch snap.Direction {
	case snake.DirUp:
		headGlyph = v.spec.Symbols.SnakeHeadUp
	case snake.DirDown:
		headGlyph = v.spec.Symbols.SnakeHeadDown
	case snake.DirLeft:
		headGlyph = v.spec.Symbols.SnakeHeadLeft
	case snake.DirRight:
		headGlyph = v.spec.Symbols.SnakeHeadRight
	}

	for i, pt := range snap.Body {
		cellX := 1 + pt.X
		cellY := 2 + pt.Y
		if cellX < 1 || cellX >= 71 || cellY < 2 || cellY >= 20 {
			continue
		}
		if i == 0 {
			c.Write(cellX, cellY, headGlyph, StyleSnakeHead)
		} else {
			c.Write(cellX, cellY, v.spec.Symbols.SnakeBody, StyleSnakeBody)
		}
	}

	// Bottom bar
	footer := v.spec.UI.KeysLegendGameplay
	if len(footer) < totalCols {
		footer += strings.Repeat(" ", totalCols-len(footer))
	}
	c.Write(0, 21, footer, StyleBarFooter)
}

// DrawGameOver renders the game over modal overlay matching docs/design/v0/snake-gameover.ansi.
func (v *View) DrawGameOver(c *loom.Canvas, snap snake.Snapshot) {
	totalCols := c.Cols()
	totalRows := c.Rows()
	if totalCols < 72 || totalRows < 22 {
		return
	}

	// Top bar:
	// " Snake                            Score: 320   High: 850   [GAME OVER]  "
	left := " Snake"
	statusPart := fmt.Sprintf("Score: %-5d   High: %-5d   [GAME OVER]  ", snap.Score, snap.HighScore)
	spaces := totalCols - len(left) - len(statusPart)
	if spaces < 0 {
		spaces = 0
	}
	topBarText := left + strings.Repeat(" ", spaces) + statusPart
	c.Write(0, 0, topBarText, StyleBarHeader)

	// Arena Border
	arenaRect := loom.Rect{X: 0, Y: 1, W: 72, H: 20}
	c.DrawBorder(arenaRect, loom.BoxBorderStyleSharp, StyleBorder)

	// Draw background snake & food lightly / normally under overlay
	foodX := 1 + snap.Food.X
	foodY := 2 + snap.Food.Y
	if foodX >= 1 && foodX < 71 && foodY >= 2 && foodY < 20 {
		c.Write(foodX, foodY, v.spec.Symbols.Food, StyleFood)
	}
	for i, pt := range snap.Body {
		cellX := 1 + pt.X
		cellY := 2 + pt.Y
		if cellX < 1 || cellX >= 71 || cellY < 2 || cellY >= 20 {
			continue
		}
		if i == 0 {
			c.Write(cellX, cellY, v.spec.Symbols.SnakeHeadRight, StyleSnakeHead)
		} else {
			c.Write(cellX, cellY, v.spec.Symbols.SnakeBody, StyleSnakeBody)
		}
	}

	// Center dialog box:
	// Box at (17, 7, 38, 6)
	// ┌────────────────────────────────────┐ (W=38, H=6)
	// │              GAME OVER             │
	// │        Score: 320   Best: 850      │
	// │                                    │
	// │     [R] Play Again      [Q] Quit   │
	// └────────────────────────────────────┘
	boxRect := loom.Rect{X: 17, Y: 7, W: 38, H: 6}
	c.Fill(boxRect, loom.Cell{Text: " "})
	c.DrawBorder(boxRect, loom.BoxBorderStyleSharp, StyleGameOverBorder)

	// Box Line 1 (Y=8): "              GAME OVER               "
	c.Write(31, 8, "GAME OVER", StyleGameOverTitle)

	// Box Line 2 (Y=9): "        Score: 320   Best: 850        "
	scoreLine := fmt.Sprintf("Score: %-5d   Best: %-5d", snap.Score, snap.HighScore)
	scoreX := boxRect.X + (boxRect.W-len(scoreLine))/2
	c.Write(scoreX, 9, scoreLine, StyleGameOverScore)

	// Box Line 4 (Y=11): "     [R] Play Again      [Q] Quit     "
	c.Write(22, 11, "[R] Play Again", StyleGameOverActionPlay)
	c.Write(42, 11, "[Q] Quit", StyleGameOverActionQuit)

	// Bottom bar
	footer := v.spec.UI.KeysLegendGameOver
	if len(footer) < totalCols {
		footer += strings.Repeat(" ", totalCols-len(footer))
	}
	c.Write(0, 21, footer, StyleBarFooter)
}
