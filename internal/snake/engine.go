package snake

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"loom-games/internal/spec"
)

// Engine manages the pure state machine and physics for the Snake game.
type Engine struct {
	mu sync.Mutex

	spec spec.SnakeSpec
	rng  *rand.Rand

	Width  int
	Height int

	State      State
	Difficulty Difficulty
	Score      int
	HighScore  int

	// Body[0] is the head, Body[len-1] is the tail.
	Body []Point

	Direction     Direction
	NextDirection Direction

	Food Point
}

// NewEngine creates an initialized Snake game engine with the given spec and high score.
func NewEngine(s spec.SnakeSpec, highScore int) *Engine {
	w := s.Grid.Width
	if w <= 0 {
		w = 70
	}
	h := s.Grid.Height
	if h <= 0 {
		h = 20
	}

	e := &Engine{
		spec:       s,
		rng:        rand.New(rand.NewSource(time.Now().UnixNano())),
		Width:      w,
		Height:     h,
		State:      StateTitle,
		Difficulty: DifficultyNormal,
		HighScore:  highScore,
	}
	e.Reset()
	return e
}

// SetRNG sets a custom random number generator (e.g. for deterministic unit tests).
func (e *Engine) SetRNG(r *rand.Rand) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.rng = r
}

// SetBounds updates the playable grid to the area currently available to the renderer.
func (e *Engine) SetBounds(width, height int) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	if e.Width == width && e.Height == height {
		return
	}
	e.Width = width
	e.Height = height

	if e.State == StateTitle {
		e.initializeSnakeLocked()
		if len(e.Body) > 0 {
			e.spawnFoodLocked()
		}
		return
	}
	if e.State != StateRunning && e.State != StatePaused {
		return
	}

	visibleBody := make([]Point, 0, len(e.Body))
	for _, p := range e.Body {
		if e.inBoundsLocked(p) {
			visibleBody = append(visibleBody, p)
		}
	}
	if len(visibleBody) != len(e.Body) {
		e.Body = visibleBody
		e.endForInvalidBoundsLocked()
		return
	}
	if !e.inBoundsLocked(e.Food) || e.bodyContainsLocked(e.Food) {
		e.spawnFoodLocked()
	}
}

// CheckInvariants reports whether the engine's body and food fit its effective grid.
func (e *Engine) CheckInvariants() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.checkInvariantsLocked()
}

func (e *Engine) checkInvariantsLocked() error {
	if e.Width < 0 || e.Height < 0 {
		return fmt.Errorf("grid dimensions must be non-negative, got %dx%d", e.Width, e.Height)
	}
	seen := make(map[Point]bool, len(e.Body))
	for i, p := range e.Body {
		if !e.inBoundsLocked(p) {
			return fmt.Errorf("body segment %d at %+v is outside %dx%d grid", i, p, e.Width, e.Height)
		}
		if seen[p] {
			return fmt.Errorf("body segment %d duplicates position %+v", i, p)
		}
		seen[p] = true
	}
	if e.Food == (Point{X: -1, Y: -1}) {
		if e.State != StateGameOver {
			return fmt.Errorf("food is unset while game state is %v", e.State)
		}
		return nil
	}
	if !e.inBoundsLocked(e.Food) {
		return fmt.Errorf("food at %+v is outside %dx%d grid", e.Food, e.Width, e.Height)
	}
	if seen[e.Food] {
		return fmt.Errorf("food at %+v overlaps the snake body", e.Food)
	}
	return nil
}

// Reset resets the snake, score, and state back to a fresh game ready to start.
func (e *Engine) Reset() {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.Score = 0
	e.Direction = DirRight
	e.NextDirection = DirRight

	e.initializeSnakeLocked()
	if len(e.Body) > 0 {
		e.spawnFoodLocked()
	}
}

// Start transitions from Title or Game Over into Running state with selected difficulty.
func (e *Engine) Start(diff Difficulty) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.Difficulty = diff
	e.Score = 0
	e.Direction = DirRight
	e.NextDirection = DirRight

	if !e.initializeSnakeLocked() {
		return
	}
	e.State = StateRunning
	e.spawnFoodLocked()
}

func (e *Engine) initializeSnakeLocked() bool {
	if e.Width <= 0 || e.Height <= 0 {
		e.Body = nil
		e.Food = Point{X: -1, Y: -1}
		e.State = StateGameOver
		return false
	}

	length := min(4, e.Width)
	headX := (e.Width + length - 1) / 2
	midY := (e.Height / 2) &^ 1
	e.Body = make([]Point, length)
	for i := range e.Body {
		e.Body[i] = Point{X: headX - i, Y: midY}
	}
	return true
}

func (e *Engine) inBoundsLocked(p Point) bool {
	return p.X >= 0 && p.X < e.Width && p.Y >= 0 && p.Y < e.Height
}

func (e *Engine) bodyContainsLocked(p Point) bool {
	for _, segment := range e.Body {
		if segment == p {
			return true
		}
	}
	return false
}

func (e *Engine) endForInvalidBoundsLocked() {
	e.State = StateGameOver
	e.Food = Point{X: -1, Y: -1}
	if e.Score > e.HighScore {
		e.HighScore = e.Score
	}
}

// Pause toggles between StateRunning and StatePaused.
func (e *Engine) Pause() {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.State == StateRunning {
		e.State = StatePaused
	} else if e.State == StatePaused {
		e.State = StateRunning
	}
}

// SetDifficulty sets the difficulty in Title screen.
func (e *Engine) SetDifficulty(diff Difficulty) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Difficulty = diff
}

// ChangeDirection buffers the next movement direction if it is not an immediate 180-degree reversal.
func (e *Engine) ChangeDirection(dir Direction) bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.State != StateRunning {
		return false
	}

	if e.Direction.Opposite(dir) {
		return false
	}

	e.NextDirection = dir
	return true
}

// Tick advances the game simulation by one step.
func (e *Engine) Tick() (changed bool, gameOver bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.State != StateRunning {
		return false, false
	}

	if e.Direction == e.NextDirection || RenderMode(e.spec.Rendering.Mode) != RenderModeBraille || e.turnAlignedLocked() {
		e.Direction = e.NextDirection
	}
	dx, dy := e.Direction.Delta()
	head := e.Body[0]
	newHead := Point{X: head.X + dx, Y: head.Y + dy}

	// Check wall collision
	if newHead.X < 0 || newHead.X >= e.Width || newHead.Y < 0 || newHead.Y >= e.Height {
		e.State = StateGameOver
		if e.Score > e.HighScore {
			e.HighScore = e.Score
		}
		return true, true
	}

	// Check eating food
	eatingFood := (newHead.X == e.Food.X && newHead.Y == e.Food.Y)

	// Check self-collision (ignoring tail if not eating food, because tail moves forward)
	bodyCheckLen := len(e.Body)
	if !eatingFood {
		bodyCheckLen--
	}
	for i := 0; i < bodyCheckLen; i++ {
		if e.Body[i].X == newHead.X && e.Body[i].Y == newHead.Y {
			e.State = StateGameOver
			if e.Score > e.HighScore {
				e.HighScore = e.Score
			}
			return true, true
		}
	}

	// Move snake body: prepend newHead
	newBody := make([]Point, 0, len(e.Body)+1)
	newBody = append(newBody, newHead)
	if eatingFood {
		newBody = append(newBody, e.Body...)
		pts := e.spec.Scores.PointsPerFood
		if pts <= 0 {
			pts = 10
		}
		e.Score += pts
		if e.Score > e.HighScore {
			e.HighScore = e.Score
		}
		e.Body = newBody
		e.spawnFoodLocked()
	} else {
		newBody = append(newBody, e.Body[:len(e.Body)-1]...)
		e.Body = newBody
	}

	return true, e.State == StateGameOver
}

func (e *Engine) turnAlignedLocked() bool {
	head := e.Body[0]
	return head.X%2 == 0 && head.Y%2 == 0
}

// spawnFoodLocked places food on a randomly chosen unoccupied cell.
func (e *Engine) spawnFoodLocked() {
	occupied := make(map[Point]bool, len(e.Body))
	for _, p := range e.Body {
		occupied[p] = true
	}

	var freeCells []Point
	for y := 0; y < e.Height; y++ {
		for x := 0; x < e.Width; x++ {
			pt := Point{X: x, Y: y}
			if !occupied[pt] {
				freeCells = append(freeCells, pt)
			}
		}
	}

	if len(freeCells) == 0 {
		e.Food = Point{X: -1, Y: -1}
		e.State = StateGameOver // The snake filled the board.
		if e.Score > e.HighScore {
			e.HighScore = e.Score
		}
		return
	}

	idx := e.rng.Intn(len(freeCells))
	e.Food = freeCells[idx]
}

// GetSnapshot returns a thread-safe snapshot of the current state for rendering.
type Snapshot struct {
	State      State
	Difficulty Difficulty
	Score      int
	HighScore  int
	Width      int
	Height     int
	Direction  Direction
	Body       []Point
	Food       Point
}

func (e *Engine) Snapshot() Snapshot {
	e.mu.Lock()
	defer e.mu.Unlock()

	bodyCopy := make([]Point, len(e.Body))
	copy(bodyCopy, e.Body)

	return Snapshot{
		State:      e.State,
		Difficulty: e.Difficulty,
		Score:      e.Score,
		HighScore:  e.HighScore,
		Width:      e.Width,
		Height:     e.Height,
		Direction:  e.Direction,
		Body:       bodyCopy,
		Food:       e.Food,
	}
}
