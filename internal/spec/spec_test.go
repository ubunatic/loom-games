package spec_test

import (
	"testing"

	"ubunatic.com/loom-games/internal/snake"
	"ubunatic.com/loom-games/internal/spec"
)

func TestLoadSnakeSpec(t *testing.T) {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		t.Fatalf("LoadSnakeSpec failed: %v", err)
	}

	if s.Grid.Width <= 0 || s.Grid.Height <= 0 {
		t.Errorf("game grid must be positive, got %dx%d", s.Grid.Width, s.Grid.Height)
	}
	if _, ok := s.RenderingMode(s.Rendering.Mode); !ok {
		t.Fatalf("default rendering mode %q is not defined", s.Rendering.Mode)
	}
	if _, ok := s.DifficultyOption(s.Difficulty.Default); !ok {
		t.Errorf("difficulty default %q is not defined by options", s.Difficulty.Default)
	}
	if got := snake.NewEngine(s, 0).Snapshot().Difficulty; got != snake.Difficulty(s.Difficulty.Default) {
		t.Errorf("engine startup difficulty = %v, want the spec default %q", got, s.Difficulty.Default)
	}
	if len(s.Rendering.Modes) > 1 {
		if next, ok := s.NextRenderingMode(s.Rendering.Mode); !ok || next.Name == s.Rendering.Mode {
			t.Errorf("next rendering mode = %+v, want a mode after %q", next, s.Rendering.Mode)
		}
	}

	for _, mode := range s.Rendering.Modes {
		for _, option := range s.Difficulty.Options {
			if got := s.SpeedDuration(mode.Name, option.Name, false); got <= 0 {
				t.Errorf("%s horizontal %s speed = %v, want a configured positive duration", mode.Name, option.Name, got)
			}
			if got := s.SpeedDuration(mode.Name, option.Name, true); got <= 0 {
				t.Errorf("%s vertical %s speed = %v, want a configured positive duration", mode.Name, option.Name, got)
			}
		}
	}

	if s.Scores.PointsPerFood <= 0 {
		t.Errorf("points per food must be positive, got %d", s.Scores.PointsPerFood)
	}

	if s.Symbols.SnakeBodyFullCell == "" || s.Symbols.SnakeHeadUp == "" || s.Symbols.SnakeHeadDown == "" || s.Symbols.SnakeHeadLeft == "" || s.Symbols.SnakeHeadRight == "" || s.Symbols.HalfBlockUpper == "" || s.Symbols.HalfBlockLower == "" || s.Symbols.BrailleBase == "" || s.Symbols.MenuMarker == "" || s.Symbols.KeyUp == "" || s.Symbols.KeyDown == "" || s.Symbols.KeyLeft == "" || s.Symbols.KeyRight == "" || s.Symbols.SettingsPreviousMark == "" || s.Symbols.SettingsNextMark == "" || s.Symbols.Truncation == "" {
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
