package spec_test

import (
	"testing"

	"loom-games/internal/spec"
)

func TestLoadSnakeSpec(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatalf("LoadSnakeSpec failed: %v", err)
	}

	if s.Grid.Width != 70 || s.Grid.Height != 18 {
		t.Errorf("expected 70x18 grid, got %dx%d", s.Grid.Width, s.Grid.Height)
	}

	if s.SpeedsMS.Easy != 150 || s.SpeedsMS.Normal != 100 || s.SpeedsMS.Hard != 60 {
		t.Errorf("unexpected speeds: %+v", s.SpeedsMS)
	}

	if s.Scores.PointsPerFood != 10 {
		t.Errorf("expected 10 points per food, got %d", s.Scores.PointsPerFood)
	}

	if s.Symbols.SnakeBody == "" || s.Symbols.Food == "" {
		t.Errorf("missing symbol configuration: %+v", s.Symbols)
	}
}
