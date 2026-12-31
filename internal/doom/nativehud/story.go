package nativehud

import (
	"strings"
	"unicode"
)

// DrawSceneText leaves normal gameplay clear of a permanent level title.
// Finale layout uses the full story so wrapping stays stable while it reveals.
func (f *FontRenderer) DrawSceneText(o *Overlay, m *Menu) {
	if m.Finale != "" {
		at := f.menuStyle.FinaleAt
		story := m.FinaleStory
		if story == "" {
			story = m.Finale
		}
		f.drawStory(o, story, m.Finale, at[0], at[1], false)
	}
	if m.Page == "" && m.AutomapTitle != "" {
		y := o.bounds.Dy() * f.menuStyle.AutomapTitleY / f.menuStyle.AutomapCanvasHeight
		f.drawStory(o, m.AutomapTitle, m.AutomapTitle, 0, y, false)
	}
}

func (f *FontRenderer) rawLines(text string, width int) []string {
	return wrapText(text, max(1, width), func(s string) int { w, _ := f.MeasureSTCFN(s); return w })
}

func (f *FontRenderer) drawStory(o *Overlay, full, visible string, x, y int, center bool) {
	w, h := o.bounds.Dx(), o.bounds.Dy()
	x = min(x, w/4)
	y = min(y, h-1)
	edge := min(f.menuStyle.EdgeInset, w/4)
	inset := x + edge
	if center {
		inset = 2 * edge
	}
	lines := f.rawLines(full, w-inset)
	budget := 0
	for _, r := range visible {
		if !unicode.IsSpace(r) {
			budget++
		}
	}
	n := 0
	for _, line := range lines {
		if budget == 0 {
			break
		}
		end := len(line)
		for i, r := range line {
			if !unicode.IsSpace(r) {
				if budget == 0 {
					end = i
					break
				}
				budget--
			}
		}
		lines[n] = strings.TrimRightFunc(line[:end], unicode.IsSpace)
		n++
	}
	lines = lines[:n]
	step := f.menuStyle.STCFNLineStep
	if len(lines)*step > h-y {
		// First discard decorative blank rows and excess line leading.
		compact := lines[:0]
		for _, l := range lines {
			if l != "" {
				compact = append(compact, l)
			}
		}
		lines = compact
		step = 1
		for _, l := range lines {
			_, lh := f.MeasureSTCFN(l)
			step = max(step, lh)
		}
		if len(lines)*step > h-y {
			y = 0
		}
		if cap := h / step; len(lines) > cap {
			lines = lines[len(lines)-cap:]
		}
	}
	if center {
		y = (h - len(lines)*step) / 2
	}
	for _, l := range lines {
		lx := x
		if center {
			tw, _ := f.MeasureSTCFN(l)
			lx = max(0, (w-tw)/2)
		}
		f.DrawSTCFN(o, lx, y, l)
		y += step
	}
}
