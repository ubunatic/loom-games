package snake

// Point represents a 2D coordinate on the game grid (0-indexed).
type Point struct {
	X int
	Y int
}

// Direction represents the current movement direction of the snake.
type Direction int

const (
	DirUp Direction = iota
	DirDown
	DirLeft
	DirRight
)

// Opposite returns true if other is the exact opposite of d.
func (d Direction) Opposite(other Direction) bool {
	switch d {
	case DirUp:
		return other == DirDown
	case DirDown:
		return other == DirUp
	case DirLeft:
		return other == DirRight
	case DirRight:
		return other == DirLeft
	}
	return false
}

// Delta returns the (dx, dy) movement offset for the direction.
func (d Direction) Delta() (dx, dy int) {
	switch d {
	case DirUp:
		return 0, -1
	case DirDown:
		return 0, 1
	case DirLeft:
		return -1, 0
	case DirRight:
		return 1, 0
	}
	return 0, 0
}

// State represents the high-level game state.
type State int

const (
	StateTitle State = iota
	StateRunning
	StatePaused
	StateGameOver
)

// Difficulty represents the game speed and difficulty setting.
type Difficulty int

const (
	DifficultyEasy Difficulty = iota
	DifficultyNormal
	DifficultyHard
)

// String returns the name of the difficulty.
func (d Difficulty) String() string {
	switch d {
	case DifficultyEasy:
		return "Easy"
	case DifficultyHard:
		return "Hard"
	default:
		return "Normal"
	}
}

// Name returns the spec and config representation of a difficulty.
func (d Difficulty) Name() string {
	switch d {
	case DifficultyEasy:
		return "easy"
	case DifficultyHard:
		return "hard"
	default:
		return "normal"
	}
}

// ParseDifficulty converts a spec or config value to a game difficulty.
func ParseDifficulty(value string) (Difficulty, bool) {
	switch value {
	case "easy":
		return DifficultyEasy, true
	case "normal":
		return DifficultyNormal, true
	case "hard":
		return DifficultyHard, true
	default:
		return 0, false
	}
}
