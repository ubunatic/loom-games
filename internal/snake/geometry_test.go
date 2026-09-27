package snake_test

import (
	"testing"

	"loom-games/internal/snake"
)

func TestEffectiveGridSizeFitsConfiguredAndRenderedViewport(t *testing.T) {
	tests := []struct {
		name             string
		mode             snake.RenderMode
		configuredWidth  int
		configuredHeight int
		viewportWidth    int
		viewportHeight   int
		wantWidth        int
		wantHeight       int
	}{
		{
			name:             "braille viewport limits logical grid",
			mode:             snake.RenderModeBraille,
			configuredWidth:  100,
			configuredHeight: 40,
			viewportWidth:    20,
			viewportHeight:   5,
			wantWidth:        40,
			wantHeight:       20,
		},
		{
			name:             "half-block viewport limits logical grid",
			mode:             snake.RenderModeHalfBlock,
			configuredWidth:  100,
			configuredHeight: 40,
			viewportWidth:    20,
			viewportHeight:   5,
			wantWidth:        20,
			wantHeight:       10,
		},
		{
			name:             "spec limits a larger viewport",
			mode:             snake.RenderModeHalfBlock,
			configuredWidth:  13,
			configuredHeight: 7,
			viewportWidth:    20,
			viewportHeight:   10,
			wantWidth:        13,
			wantHeight:       7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			width, height := snake.EffectiveGridSize(tt.mode, tt.configuredWidth, tt.configuredHeight, tt.viewportWidth, tt.viewportHeight)
			if width != tt.wantWidth || height != tt.wantHeight {
				t.Fatalf("EffectiveGridSize() = %dx%d, want %dx%d", width, height, tt.wantWidth, tt.wantHeight)
			}
			grid := snake.RenderSnake(tt.mode, width, height, nil)
			if grid.Width > tt.viewportWidth || grid.Height > tt.viewportHeight {
				t.Fatalf("rendered grid %dx%d exceeds viewport %dx%d", grid.Width, grid.Height, tt.viewportWidth, tt.viewportHeight)
			}
		})
	}
}
