package snake_test

import (
	"math/rand"
	"testing"

	"loom-games/internal/snake"
	"loom-games/internal/spec"
)

func newTestEngine() (*snake.Engine, spec.SnakeSpec) {
	s, _ := spec.LoadSnakeSpec()
	e := snake.NewEngine(s, 100)
	e.SetRNG(rand.New(rand.NewSource(42)))
	return e, s
}

func TestEngineInitialState(t *testing.T) {
	e, _ := newTestEngine()
	snap := e.Snapshot()

	if snap.State != snake.StateTitle {
		t.Fatalf("expected StateTitle, got %v", snap.State)
	}
	if snap.Score != 0 {
		t.Fatalf("expected 0 score, got %d", snap.Score)
	}
	if snap.HighScore != 100 {
		t.Fatalf("expected 100 high score, got %d", snap.HighScore)
	}
	if len(snap.Body) != 4 {
		t.Fatalf("expected initial snake length 4, got %d", len(snap.Body))
	}
}

func TestEngineStartAndMovement(t *testing.T) {
	e, _ := newTestEngine()
	e.Start(snake.DifficultyNormal)

	snap := e.Snapshot()
	if snap.State != snake.StateRunning {
		t.Fatalf("expected StateRunning, got %v", snap.State)
	}

	initialHead := snap.Body[0]
	changed, over := e.Tick()
	if !changed || over {
		t.Fatalf("expected tick to succeed without game over")
	}

	newSnap := e.Snapshot()
	newHead := newSnap.Body[0]
	if newHead.X != initialHead.X+1 || newHead.Y != initialHead.Y {
		t.Fatalf("expected head to move right (+1, 0), got (%d, %d)", newHead.X, newHead.Y)
	}
}

func TestEngineDirectionChangeAndReverseRejection(t *testing.T) {
	e, _ := newTestEngine()
	e.Start(snake.DifficultyNormal)
	e.Body[0].X--
	e.Body[1].X--
	e.Body[2].X--
	e.Body[3].X--

	// Currently moving Right. Reject DirLeft.
	if e.ChangeDirection(snake.DirLeft) {
		t.Errorf("expected 180-degree reversal Left while moving Right to be rejected")
	}

	// Accept DirDown, but wait for the next even dot position before turning.
	if !e.ChangeDirection(snake.DirDown) {
		t.Errorf("expected DirDown to be accepted")
	}

	e.Tick()
	snap := e.Snapshot()
	if snap.Direction != snake.DirRight || snap.Body[0].X%2 != 0 {
		t.Fatalf("turn began off the 2-dot alignment: direction=%v head=%+v", snap.Direction, snap.Body[0])
	}
	if snap.Body[0].X != 36 || snap.Body[0].Y != 8 {
		t.Fatalf("deferred turn did not advance one dot along the current track: head=%+v", snap.Body[0])
	}
	e.Tick()
	snap = e.Snapshot()
	if snap.Direction != snake.DirDown {
		t.Errorf("expected direction to be DirDown, got %v", snap.Direction)
	}

	// While moving Down, reject DirUp
	if e.ChangeDirection(snake.DirUp) {
		t.Errorf("expected DirUp to be rejected while moving Down")
	}
}

func TestEngineWallCollision(t *testing.T) {
	e, _ := newTestEngine()
	e.Start(snake.DifficultyNormal)

	// Move right until hitting wall
	snap := e.Snapshot()
	stepsToWall := e.Width - snap.Body[0].X

	for i := 0; i < stepsToWall-1; i++ {
		_, over := e.Tick()
		if over {
			t.Fatalf("game over prematurely at step %d", i)
		}
	}

	_, over := e.Tick()
	if !over {
		t.Fatalf("expected game over upon hitting wall")
	}
	if e.Snapshot().State != snake.StateGameOver {
		t.Fatalf("expected StateGameOver, got %v", e.Snapshot().State)
	}
}

func TestEngineMidpointRemainsPlayableAfterSmallerPresentationBounds(t *testing.T) {
	e, s := newTestEngine()
	s.Grid.Width = 100
	s.Grid.Height = 20
	e = snake.NewEngine(s, 0)
	e.SetRNG(rand.New(rand.NewSource(42)))
	e.SetBounds(100, 20)
	e.Start(snake.DifficultyNormal)

	for e.Snapshot().Body[0].X <= 50 {
		_, over := e.Tick()
		if over {
			t.Fatal("game over before the head crossed the 50-cell midpoint")
		}
	}

	e.SetBounds(50, 20)
	if got := e.Snapshot(); got.State != snake.StateRunning {
		t.Fatalf("state after a half-width presentation layout change = %v, want StateRunning", got.State)
	}

	e.SetBounds(100, 20)
	for e.Snapshot().Body[0].X < 99 {
		_, over := e.Tick()
		if over {
			t.Fatal("game over while crossing the midpoint within the 100-cell logical grid")
		}
	}
	if _, over := e.Tick(); !over {
		t.Fatal("expected game over after crossing the actual logical right wall")
	}
}

func TestEngineSelfCollision(t *testing.T) {
	e, _ := newTestEngine()
	e.Start(snake.DifficultyNormal)

	// Make snake longer manually for easy collision test
	// e.g. head at (10, 10), body looping around
	// (10,10) -> move Down (10,11) -> Left (9,11) -> Up (9,10) -> Right (10,10)
	e.Body = []snake.Point{
		{X: 10, Y: 10},
		{X: 9, Y: 10},
		{X: 9, Y: 11},
		{X: 10, Y: 11},
		{X: 11, Y: 11},
	}
	e.Direction = snake.DirRight
	e.NextDirection = snake.DirRight

	// Next tick head moves right to (11, 10).
	// Turn Down: moves to (11, 11) -> hits body!
	e.ChangeDirection(snake.DirDown)
	_, over := e.Tick()
	if !over {
		t.Fatalf("expected self-collision game over")
	}
}

func PointManual(pts ...snake.Point) []snake.Point {
	return pts
}

func TestEngineFoodConsumptionAndScore(t *testing.T) {
	e, s := newTestEngine()
	e.Start(snake.DifficultyNormal)

	snap := e.Snapshot()
	head := snap.Body[0]

	// Place food directly in front of snake (head.X + 1, head.Y)
	e.Food = snake.Point{X: head.X + 1, Y: head.Y}

	initialLen := len(snap.Body)
	_, over := e.Tick()
	if over {
		t.Fatalf("unexpected game over")
	}

	newSnap := e.Snapshot()
	if len(newSnap.Body) != initialLen+1 {
		t.Fatalf("expected snake to grow to %d, got %d", initialLen+1, len(newSnap.Body))
	}
	if newSnap.Score != s.Scores.PointsPerFood {
		t.Fatalf("expected score %d, got %d", s.Scores.PointsPerFood, newSnap.Score)
	}
}

func TestEnginePauseResume(t *testing.T) {
	e, _ := newTestEngine()
	e.Start(snake.DifficultyNormal)

	e.Pause()
	if e.Snapshot().State != snake.StatePaused {
		t.Fatalf("expected StatePaused, got %v", e.Snapshot().State)
	}

	changed, _ := e.Tick()
	if changed {
		t.Fatalf("expected Tick() to do nothing while paused")
	}

	e.Pause()
	if e.Snapshot().State != snake.StateRunning {
		t.Fatalf("expected StateRunning after unpausing, got %v", e.Snapshot().State)
	}
}

func TestEngineFoodSpawningNeverOverlapsNewHead(t *testing.T) {
	e, _ := newTestEngine()
	e.Start(snake.DifficultyNormal)

	snap := e.Snapshot()
	head := snap.Body[0]

	// Target food at next head position
	e.Food = snake.Point{X: head.X + 1, Y: head.Y}

	_, over := e.Tick()
	if over {
		t.Fatalf("unexpected game over")
	}

	newSnap := e.Snapshot()
	newHead := newSnap.Body[0]

	// The new food spawned must not be at the new head or anywhere in body
	for i, pt := range newSnap.Body {
		if pt == newSnap.Food {
			t.Fatalf("spawned food at (%d, %d) overlaps body segment %d", newSnap.Food.X, newSnap.Food.Y, i)
		}
	}
	if newSnap.Food == newHead {
		t.Fatalf("spawned food overlaps newly moved head at (%d, %d)", newHead.X, newHead.Y)
	}
}

func TestEngineFullBoardVictoryHandling(t *testing.T) {
	s, _ := spec.LoadSnakeSpec()
	s.Grid.Width = 2
	s.Grid.Height = 2
	e := snake.NewEngine(s, 0)
	// Grid is 2x2 = 4 cells total.
	e.Body = []snake.Point{
		{X: 0, Y: 0},
		{X: 0, Y: 1},
		{X: 1, Y: 1},
	}
	e.Direction = snake.DirRight
	e.NextDirection = snake.DirRight
	e.Food = snake.Point{X: 1, Y: 0}
	e.State = snake.StateRunning

	// Snake eats the last free cell (1, 0) -> body length 4 filling all 4 cells.
	_, over := e.Tick()
	if !over {
		t.Fatalf("expected game over when board is completely filled")
	}
	snap := e.Snapshot()
	if snap.State != snake.StateGameOver {
		t.Fatalf("expected StateGameOver on full board, got %v", snap.State)
	}
	if snap.Food.X != -1 || snap.Food.Y != -1 {
		t.Fatalf("expected food to be (-1, -1) when board is filled, got %v", snap.Food)
	}
}

func TestEngineSetBoundsKeepsActiveLogicalGridStable(t *testing.T) {
	e, _ := newTestEngine()
	e.SetBounds(40, 12)
	e.Start(snake.DifficultyNormal)

	snap := e.Snapshot()
	if snap.Width != 40 || snap.Height != 12 {
		t.Fatalf("initial logical bounds = %dx%d, want 40x12", snap.Width, snap.Height)
	}
	if snap.State != snake.StateRunning {
		t.Fatalf("state after start = %v, want StateRunning", snap.State)
	}
	for i, p := range snap.Body {
		if p.X < 0 || p.X >= snap.Width || p.Y < 0 || p.Y >= snap.Height {
			t.Errorf("body segment %d at %+v is outside %dx%d grid", i, p, snap.Width, snap.Height)
		}
		if p == snap.Food {
			t.Errorf("food at %+v overlaps body segment %d", snap.Food, i)
		}
	}
	if snap.Food.X < 0 || snap.Food.X >= snap.Width || snap.Food.Y < 0 || snap.Food.Y >= snap.Height {
		t.Fatalf("food at %+v is outside %dx%d grid", snap.Food, snap.Width, snap.Height)
	}

	e.SetBounds(34, 12)
	snap = e.Snapshot()
	if snap.State != snake.StateRunning {
		t.Fatalf("state after presentation bounds shrink = %v, want StateRunning", snap.State)
	}
	if snap.Width != 40 || snap.Height != 12 {
		t.Fatalf("active logical bounds changed to %dx%d, want 40x12", snap.Width, snap.Height)
	}
	for i, p := range snap.Body {
		if p.X < 0 || p.X >= snap.Width || p.Y < 0 || p.Y >= snap.Height {
			t.Errorf("body segment %d at %+v is outside %dx%d grid", i, p, snap.Width, snap.Height)
		}
	}
}
