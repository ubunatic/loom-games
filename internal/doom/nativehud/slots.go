package nativehud

import (
	"image"
	"image/color"
	"strings"
	"unicode/utf8"
)

func (f *FontRenderer) drawSlots(o *Overlay, m *Menu) {
	s := f.menuStyle.Slots
	left, center, right := m.SlotTiles[0], m.SlotTiles[1], m.SlotTiles[2]
	caps := left.Rect.Dx() + right.Rect.Dx()
	minimum := caps + center.Rect.Dx()
	// Keep WAD tiles 1:1 when possible. Narrow bars use fewer repeats of the center tile.
	canvasW := min(o.bounds.Dx(), s.Size[0])
	gap := f.menuStyle.Main.SkullGap
	skullW := m.Cursor.Rect.Dx()
	edge := f.menuStyle.EdgeInset
	title := m.Titles[0]
	titleW, _ := f.MeasureMenu(title, MenuTextTitle)
	canvasW = max(canvasW, skullW+gap+minimum+2*edge, titleW+2*edge)
	x := max(skullW+gap+edge, s.BarsAt[0]-(s.Size[0]-canvasW)/2)
	x = (x + o.cw - 1) / o.cw * o.cw
	n := max(1, (min(s.BarWidth, canvasW-x-edge)-caps)/center.Rect.Dx())
	width := caps + n*center.Rect.Dx()
	canvasW = max(canvasW, x+width+edge)
	step := max(s.RowStep, center.Rect.Dy()+s.PatchOffset)
	step = (step + o.ch - 1) / o.ch * o.ch
	designH := max(s.Size[1], s.BarsAt[1]+(len(m.Items)-1)*step+center.Rect.Dy()+s.PatchOffset+o.ch-1)
	w, h := o.bounds.Dx(), o.bounds.Dy()
	for _, it := range m.Items {
		if sw, _ := f.MeasureSTCFN(it.Label); !it.Editing && sw > width-2*s.TextInset {
			f.compactSlots(o, m)
			return
		}
	}
	if canvasW > w || designH > h {
		f.compactSlots(o, m)
		return
	}
	dst := o
	x0, y0 := (w-canvasW)/2, (h-designH)/2
	f.DrawMenu(dst, x0+(canvasW-titleW)/2, y0+s.TitleY, title, MenuTextTitle, true)
	firstY := (y0 + s.BarsAt[1] + o.ch - 1) / o.ch * o.ch
	bx := (x0 + x) / o.cw * o.cw
	for i, it := range m.Items {
		y := firstY + i*step
		focus := i == m.Selected
		px := bx
		f.drawSlotTile(dst, left, px, y, focus)
		px += left.Rect.Dx()
		for range n {
			f.drawSlotTile(dst, center, px, y, focus)
			px += center.Rect.Dx()
		}
		f.drawSlotTile(dst, right, px, y, focus)
		inner := image.Rect(bx+s.TextInset, y+s.Trough[0], bx+width-s.TextInset, y+s.Trough[1])
		f.drawSlotText(dst, inner, y+s.TextAt, it)
		if focus {
			p := image.Pt(bx-skullW-gap, y+s.SkullYOffset)
			dst.DrawSprite(image.Rectangle{Min: p, Max: p.Add(m.Cursor.Rect.Size())}, m.Cursor)
		}
	}
}

func (f *FontRenderer) drawSlotTile(o *Overlay, p *image.RGBA, x, y int, focus bool) {
	s := f.menuStyle.Slots
	for py := 0; py < p.Rect.Dy(); py++ {
		dy := py + s.PatchOffset
		for px := 0; px < p.Rect.Dx(); px++ {
			c := p.RGBAAt(px, py)
			if c.A == 0 {
				continue
			}
			if focus && dy >= s.Trough[0] && dy < s.Trough[1] {
				c = liftSlot(c, s.FocusLift)
			}
			o.putBacking(x+px, y+dy, c)
		}
	}
}

// Fit the entire slot description, reserving room for the blinking WAD
// underscore in both blink phases. Keep all strokes inside the trough cells.
func (f *FontRenderer) drawSlotText(o *Overlay, inner image.Rectangle, y int, it MenuItem) {
	text := it.Label
	w, _ := f.MeasureSTCFN(text)
	if it.Editing {
		w, _ = f.MeasureSTCFN(text + "_")
	}
	// Edit fields scroll horizontally to keep the insertion point visible.
	// Non-editing descriptions are wrapped by the compact slot layout.
	if it.Editing {
		for w > inner.Dx() && text != "" {
			_, n := utf8.DecodeRuneInString(text)
			text = text[n:]
			w, _ = f.MeasureSTCFN(text + "_")
		}
	}
	pen, _ := f.MeasureSTCFN(text)
	if it.Cursor {
		text += "_"
	}
	cursor, _ := parseHexRGBA(f.menuStyle.Slots.CursorColor)
	f.stcfnStrokes(inner.Min.X, y, text, func(x, y int, c color.RGBA) {
		if !image.Pt(x, y).In(inner) {
			return
		}
		if it.Cursor && x >= inner.Min.X+pen {
			c = cursor
		}
		o.put(x, y, c, false)
	})
}

func (f *FontRenderer) compactSlots(o *Overlay, m *Menu) {
	s := f.menuStyle.Slots
	w, h := o.bounds.Dx(), o.bounds.Dy()
	l, c, r := m.SlotTiles[0], m.SlotTiles[1], m.SlotTiles[2]
	gap := f.menuStyle.Main.SkullGap
	x := min(alignUp(m.Cursor.Rect.Dx()+gap+f.menuStyle.EdgeInset, o.cw), w/3)
	n := (min(s.BarWidth, w-x-f.menuStyle.EdgeInset) - l.Rect.Dx() - r.Rect.Dx()) / c.Rect.Dx()
	if n < 1 {
		return
	}
	width := l.Rect.Dx() + n*c.Rect.Dx() + r.Rect.Dx()
	textW := width - 2*s.TextInset
	title := m.Titles[0]
	tw, th := f.MeasureMenu(title, MenuTextTitle)
	top := alignUp(th, o.ch)
	if h < top+alignUp(s.Trough[1]-s.Trough[0], o.ch) {
		top = 0
	} else {
		f.DrawMenu(o, (w-tw)/2, 0, title, MenuTextTitle, true)
	}
	type row struct {
		lines  []string
		height int
	}
	rows := make([]row, len(m.Items))
	heights := make([]int, len(rows))
	trough := alignUp(s.Trough[1]-s.Trough[0], o.ch)
	for i, it := range m.Items {
		lines := []string{it.Label}
		if !it.Editing {
			lines = f.rawLines(strings.ReplaceAll(it.Label, "\n", " "), textW)
		}
		if maxLines := max(1, (h-top)/trough); len(lines) > maxLines {
			lines = lines[:maxLines]
		}
		rows[i] = row{lines, len(lines) * trough}
	}
	bevel := alignUp(s.Trough[0], o.ch)
	for _, bands := range []int{2, 1, 0} {
		total := top
		for i, r := range rows {
			heights[i] = r.height + bands*bevel
			total += heights[i]
		}
		if total <= h || bands == 0 {
			break
		}
	}
	first, last := visibleItems(heights, m.Selected, h-top)
	y := top
	for i := first; i < last; i++ {
		it := m.Items[i]
		extra := heights[i] - rows[i].height
		above := min(bevel, extra)
		for dy := 0; dy < heights[i]; dy++ {
			sourceY := dy - s.PatchOffset
			if dy >= above && dy < above+rows[i].height {
				sourceY = s.Trough[0] - s.PatchOffset + (dy-above)%trough
			}
			if dy >= above+rows[i].height {
				sourceY = c.Rect.Dy() - (heights[i] - dy)
			}
			for dx := 0; dx < width; dx++ {
				patch, px := c, (dx-l.Rect.Dx())%c.Rect.Dx()
				if dx < l.Rect.Dx() {
					patch, px = l, dx
				} else if dx >= width-r.Rect.Dx() {
					patch, px = r, dx-(width-r.Rect.Dx())
				}
				rgb := patch.RGBAAt(px, sourceY)
				if rgb.A == 0 {
					continue
				}
				if i == m.Selected && dy >= above && dy < above+rows[i].height {
					rgb = liftSlot(rgb, s.FocusLift)
				}
				o.putBacking(x+dx, y+dy, rgb)
			}
		}
		for j, line := range rows[i].lines {
			lineY := y + above + j*trough
			style := it
			style.Label = line
			f.drawSlotText(o, image.Rect(x+s.TextInset, lineY, x+width-s.TextInset, lineY+trough), lineY+s.TextAt-s.Trough[0], style)
		}
		if i == m.Selected {
			f.compactSkull(o, m.Cursor, x, y, heights[i])
		}
		y += heights[i]
	}
}

func liftSlot(c color.RGBA, lift [3]int) color.RGBA {
	c.R = clampByte(int(c.R) + lift[0])
	c.G = clampByte(int(c.G) + lift[1])
	c.B = clampByte(int(c.B) + lift[2])
	return c
}
