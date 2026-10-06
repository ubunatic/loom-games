package snake_test

import (
	"testing"

	"ubunatic.com/loom-games/internal/snake"
)

func TestEffectiveGridSizeFitsConfiguredAndRenderedViewport(t *testing.T) {
	tests := []struct {
		name             string
		configuredWidth  int
		configuredHeight int
		availableWidth   int
		availableHeight  int
		wantWidth        int
		wantHeight       int
	}{
		{
			name:             "available game area limits grid",
			configuredWidth:  100,
			configuredHeight: 40,
			availableWidth:   20,
			availableHeight:  5,
			wantWidth:        20,
			wantHeight:       5,
		},
		{
			name:             "spec limits a larger viewport",
			configuredWidth:  13,
			configuredHeight: 7,
			availableWidth:   20,
			availableHeight:  10,
			wantWidth:        13,
			wantHeight:       7,
		},
		{
			name:             "no available area",
			configuredWidth:  13,
			configuredHeight: 7,
			availableWidth:   0,
			availableHeight:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			width, height := snake.EffectiveGridSize(tt.configuredWidth, tt.configuredHeight, tt.availableWidth, tt.availableHeight)
			if width != tt.wantWidth || height != tt.wantHeight {
				t.Fatalf("EffectiveGridSize() = %dx%d, want %dx%d", width, height, tt.wantWidth, tt.wantHeight)
			}
			if width > tt.availableWidth || height > tt.availableHeight {
				t.Fatalf("effective grid %dx%d exceeds available game area %dx%d", width, height, tt.availableWidth, tt.availableHeight)
			}
		})
	}
}
