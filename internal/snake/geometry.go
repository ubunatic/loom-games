package snake

// EffectiveGridSize returns the largest logical grid that fits both the configured
// dimensions and the terminal-cell viewport for the selected renderer.
func EffectiveGridSize(mode RenderMode, configuredWidth, configuredHeight, viewportWidth, viewportHeight int) (int, int) {
	width := maxDimension(configuredWidth, viewportWidth, func(candidate int) int {
		return RenderSnake(mode, candidate, 1, nil).Width
	})
	height := maxDimension(configuredHeight, viewportHeight, func(candidate int) int {
		return RenderSnake(mode, 1, candidate, nil).Height
	})
	return width, height
}

func maxDimension(configured, viewport int, renderedSize func(int) int) int {
	if configured <= 0 || viewport <= 0 {
		return 0
	}

	low, high := 0, configured
	for low < high {
		middle := low + (high-low+1)/2
		if renderedSize(middle) <= viewport {
			low = middle
		} else {
			high = middle - 1
		}
	}
	return low
}
