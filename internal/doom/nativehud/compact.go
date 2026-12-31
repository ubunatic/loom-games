package nativehud

import (
	"image"

	"ubunatic.com/loom-games/internal/spec"
)

// visibleItems returns a contiguous window of whole items. Move its start
// only as far as necessary to bring the current selection into view.
func visibleItems(heights []int, selected, budget int) (first, last int) {
	if len(heights) == 0 {
		return 0, 0
	}
	selected = min(max(selected, 0), len(heights)-1)
	used := 0
	for last < len(heights) {
		used += heights[last]
		if used > budget {
			if last > selected {
				break
			}
			for first < last && used > budget {
				used -= heights[first]
				first++
			}
			if used > budget {
				return first, first
			}
		}
		last++
	}
	return first, last
}

func alignUp(n, unit int) int { return (n + unit - 1) / unit * unit }

func (f *FontRenderer) compactTextPage(o *Overlay, m *Menu, p spec.NativeMenuPage) {
	w, h := o.bounds.Dx(), o.bounds.Dy()
	edge := min(f.menuStyle.EdgeInset, w/4)
	gap := f.menuStyle.Main.SkullGap
	x := min(p.ItemsAt[0], max(edge, w/4))
	if m.Cursor != nil {
		x = max(x, m.Cursor.Rect.Dx()+gap+edge)
	}
	x = min(x, w/2)
	sl := f.menuStyle.Slider
	type line struct {
		text   string
		x      int
		bright bool
	}
	type row struct {
		lines  []line
		height int
		slider bool
	}
	var rows []row
	var heights []int
	mode := MenuTextTitle
	if m.Page == "options" {
		mode = MenuTextBig
	}
	measure := func(s string) int { w, _ := f.MeasureMenu(s, MenuTextTitle); return w }
	_, lineH := f.MeasureMenu("A", MenuTextBig)
	for i, it := range m.Items {
		var r row
		for _, l := range wrapText(it.Label, max(1, w-x-edge), measure) {
			r.lines = append(r.lines, line{l, x, i == m.Selected})
		}
		r.height = len(r.lines) * lineH
		if it.Toggle != "" {
			end := r.lines[len(r.lines)-1]
			tx := x + measure(end.text) + f.menuStyle.ToggleGap
			if tx+measure(it.Toggle) > w-edge {
				tx = x
				r.height += lineH
			}
			r.lines = append(r.lines, line{it.Toggle, tx, it.Toggle == "ON"})
		}
		r.slider = it.Max > 0 && w-x-edge > 2*sl.Inset+sl.KnobWidth
		if r.slider {
			r.height = alignUp(r.height, o.ch) + sl.Size[1]
		}
		rows = append(rows, r)
		heights = append(heights, alignUp(r.height, o.ch))
	}
	var titles []string
	titleWidth := func(s string) int { n, _ := f.MeasureMenu(s, mode); return n }
	for _, title := range m.Titles {
		titles = append(titles, wrapText(title, max(1, w-2*edge), titleWidth)...)
	}
	selected := min(max(m.Selected, 0), len(heights)-1)
	required := 0
	if selected >= 0 {
		required = heights[selected]
	}
	// Drop excess title rows only when they would hide the selected item.
	if cap := max(0, (h-required)/lineH); len(titles) > cap {
		titles = titles[len(titles)-cap:]
	}
	titleH := len(titles) * lineH
	if m.Page == "main" && m.Logo != nil {
		total := 0
		for _, height := range heights {
			total += height
		}
		ideal := min(m.Logo.Rect.Dy(), m.Logo.Rect.Dy()*(w-2*edge)/m.Logo.Rect.Dx())
		lh := min(ideal, max(f.menuStyle.CompactLogoMin, h-total))
		lh = min(lh, max(0, h-required))
		lw := m.Logo.Rect.Dx() * lh / m.Logo.Rect.Dy()
		o.DrawSprite(image.Rect((w-lw)/2, 0, (w-lw)/2+lw, lh), m.Logo)
		titleH = lh
	}
	for i, l := range titles {
		f.DrawMenu(o, (w-titleWidth(l))/2, i*lineH, l, mode, true)
	}
	y := alignUp(titleH, o.ch)
	first, last := visibleItems(heights, m.Selected, h-y)
	for i := first; i < last; i++ {
		r := rows[i]
		ly := y
		for j, l := range r.lines {
			if j > 0 && l.x == x {
				ly += lineH
			}
			f.DrawMenu(o, l.x, ly, l.text, MenuTextTitle, l.bright)
		}
		if i == m.Selected {
			f.compactSkull(o, m.Cursor, x, y, heights[i])
		}
		if r.slider {
			sy := y + heights[i] - alignUp(sl.Size[1], o.ch)
			f.drawSlider(o, x, sy, min(sl.Size[0], w-x-edge), m.Items[i].Value, m.Items[i].Max)
		}
		y += heights[i]
	}
}

func (f *FontRenderer) compactSkull(o *Overlay, skull *image.RGBA, x, y, height int) {
	if skull == nil {
		return
	}
	gap := f.menuStyle.Main.SkullGap
	h := min(skull.Rect.Dy(), height)
	w := min(max(0, x-gap), skull.Rect.Dx()*h/skull.Rect.Dy())
	left := x - gap - w
	o.DrawSprite(image.Rect(left, y+(height-h)/2, left+w, y+(height-h)/2+h), skull)
}
