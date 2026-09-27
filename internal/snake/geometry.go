package snake

// EffectiveGridSize limits the configured logical grid to the available game area.
func EffectiveGridSize(configuredWidth, configuredHeight, availableWidth, availableHeight int) (int, int) {
	return max(0, min(configuredWidth, availableWidth)), max(0, min(configuredHeight, availableHeight))
}
