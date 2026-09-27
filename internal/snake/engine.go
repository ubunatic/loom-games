package snake

import (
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

// Reset resets the snake, score, and state back to a fresh game ready to start.
func (e *Engine) Reset() {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.Score = 0
	e.Direction = DirRight
	e.NextDirection = DirRight

	// Start snake horizontally in the middle
	midY := e.Height / 2
	midX := e.Width / 2

	// Head at midX, tail to the left
	e.Body = []Point{
		{X: midX, Y: midY},
		{X: midX - 1, Y: midY},
		{X: midX - 2, Y: midY},
		{X: midX - 3, Y: midY},
	}

	e.spawnFoodLocked()
}

// Start transitions from Title or Game Over into Running state with selected difficulty.
func (e *Engine) Start(diff Difficulty) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.Difficulty = diff
	e.Score = 0
	e.Direction = DirRight
	e.NextDirection = DirRight

	midY := e.Height / 2
	midX := e.Width / 2

	e.Body = []Point{
		{X: midX, Y: midY},
		{X: midX - 1, Y: midY},
		{X: midX - 2, Y: midY},
		{X: midX - 3, Y: midY},
	}

	e.spawnFoodLocked()
	e.State = StateRunning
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

	e.Direction = e.NextDirection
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
