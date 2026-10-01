package spec_test

import (
	"reflect"
	"testing"
	"time"

	"loom-games/internal/snake"
	"loom-games/internal/spec"
)

func TestLoadSnakeSpec(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatalf("LoadSnakeSpec failed: %v", err)
	}

	braille, ok := s.RenderingMode("braille")
	if !ok {
		t.Fatal("Braille mode missing from spec")
	}
	if s.Grid.Width != 70 || s.Grid.Height != 36 {
		t.Errorf("expected shared 70x36 game grid, got %dx%d", s.Grid.Width, s.Grid.Height)
	}
	if s.Rendering.Mode != "half-block" {
		t.Errorf("default rendering mode = %q, want half-block", s.Rendering.Mode)
	}
	if s.Difficulty.Default != "normal" {
		t.Errorf("difficulty default = %q, want normal", s.Difficulty.Default)
	}
	wantDifficulties := []spec.DifficultyOption{
		{Name: "easy", Label: "Easy", Key: "1"},
		{Name: "normal", Label: "Normal", Key: "2"},
		{Name: "hard", Label: "Hard", Key: "3"},
	}
	if len(s.Difficulty.Options) != len(wantDifficulties) {
		t.Fatalf("difficulty options = %v, want %v", s.Difficulty.Options, wantDifficulties)
	}
	for i, want := range wantDifficulties {
		if got := s.Difficulty.Options[i]; got != want {
			t.Errorf("difficulty option %d = %q, want %q", i, got, want)
		}
	}
	if got, want := s.DifficultyNames(), []string{"easy", "normal", "hard"}; !reflect.DeepEqual(got, want) {
		t.Errorf("difficulty values = %v, want %v", got, want)
	}
	if got := snake.NewEngine(s, 0).Snapshot().Difficulty; got != snake.DifficultyNormal {
		t.Errorf("engine startup difficulty = %v, want the spec default Normal", got)
	}
	if braille.TerminalCellPoints.Width != 2 || braille.TerminalCellPoints.Height != 4 || braille.LogicalCellPoints.Width != 2 || braille.LogicalCellPoints.Height != 2 {
		t.Errorf("Braille geometry = terminal %+v, logical %+v; want 2x4 terminal and 2x2 logical", braille.TerminalCellPoints, braille.LogicalCellPoints)
	}
	if next, ok := s.NextRenderingMode("braille"); !ok || next.Name != "half-block" {
		t.Errorf("next rendering mode = %+v, want half-block", next)
	}

	if got := s.SpeedDuration("braille", "Hard", false); got != 60*time.Millisecond {
		t.Errorf("Braille horizontal hard speed = %v, want 60ms", got)
	}
	if got := s.SpeedDuration("braille", "Hard", true); got != 60*time.Millisecond {
		t.Errorf("Braille vertical hard speed = %v, want 60ms", got)
	}
	if got := s.SpeedDuration("half-block", "Easy", true); got != 150*time.Millisecond {
		t.Errorf("half-block vertical easy speed = %v, want 150ms", got)
	}

	if s.Scores.PointsPerFood != 10 {
		t.Errorf("expected 10 points per food, got %d", s.Scores.PointsPerFood)
	}

	if s.Symbols.SnakeBody == "" {
		t.Errorf("missing symbol configuration: %+v", s.Symbols)
	}
}

func TestLoadDoomSpec(t *testing.T) {
	s, err := spec.LoadDoomSpec()
	if err != nil {
		t.Fatalf("LoadDoomSpec failed: %v", err)
	}
	b := s.HUD.Background
	if b.Dim < 0 || b.Dim > 1 || b.Opacity < 0 || b.Opacity > 1 {
		t.Fatalf("HUD dim and opacity must be within [0,1]: %+v", b)
	}
	if len(b.Panel) != 3 {
		t.Fatalf("HUD panel has %d channels, want 3", len(b.Panel))
	}
	for i, channel := range b.Panel {
		if channel < 0 || channel > 255 {
			t.Errorf("HUD panel channel %d = %d, outside [0,255]", i, channel)
		}
	}
}
