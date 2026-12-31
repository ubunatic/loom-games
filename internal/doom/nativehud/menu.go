package nativehud

import (
	"image"
	"math"
	"strings"
	"ubunatic.com/loom-games/internal/spec"
)

// Menu is the engine's semantic overlay snapshot. Load/save and other
// exported text remain baked until their native treatment is implemented.
type Menu struct {
	Page              string      `json:"page"`
	Titles            []string    `json:"titles"`
	Items             []MenuItem  `json:"items"`
	Selected          int         `json:"selected"`
	Prompt            string      `json:"prompt"`
	LevelTitle        string      `json:"level_title"`
	AutomapTitle      string      `json:"automap_title"`
	IntermissionTitle string      `json:"intermission_title"`
	Finale            string      `json:"finale"`
	Logo, Cursor      *image.RGBA `json:"-"`
}

type MenuItem struct {
	Label   string `json:"label"`
	Toggle  string `json:"toggle"`
	Value   int    `json:"value"`
	Max     int    `json:"max"`
	Editing bool   `json:"editing"`
}

// DrawPage returns whether this page was replaced by native UI.
func (f *FontRenderer) DrawPage(o *Overlay, m *Menu) bool {
	switch m.Page {
	case "main":
		labels := make([]string, len(m.Items))
		for i, it := range m.Items {
			labels[i] = it.Label
		}
		f.DrawMainMenu(o, labels, m.Selected, m.Logo, m.Cursor)
	case "prompt":
		f.drawPrompt(o, m.Prompt)
	default:
		page, ok := f.menuStyle.Pages[m.Page]
		if !ok {
			return false
		}
		f.drawTextPage(o, m, page)
	}
	return true
}

// DrawMainMenu uses the reference layout at 1:1 when it fits. On small
// viewports, fit the authored layout as a unit rather than clipping the logo
// or menu items at the original 320×200 framebuffer coordinates.
func (f *FontRenderer) DrawMainMenu(o *Overlay, labels []string, selected int, logo, skull *image.RGBA) {
	m := f.menuStyle.Main
	w, h := o.bounds.Dx(), o.bounds.Dy()
	scale := min(1.0, float64(w)/float64(m.Size[0]), float64(h)/float64(m.Size[1]))
	s := func(n int) int { return int(math.Round(float64(n) * scale)) }
	x0, y0 := (w-s(m.Size[0]))/2, (h-s(m.Size[1]))/2
	if logo != nil {
		b := logo.Bounds()
		// Default to exact patch pixels, but fit larger replacement artwork
		// within the title region (preserving aspect ratio).
		fit := min(1.0, float64(m.Size[0])/float64(b.Dx()), float64(m.ItemsAt[1]+m.SkullYOffset-m.LogoY)/float64(b.Dy()))
		lw := s(int(math.Round(fit * float64(b.Dx()))))
		lh := s(int(math.Round(fit * float64(b.Dy()))))
		x, y := (w-lw)/2, y0+s(m.LogoY)
		o.DrawSprite(image.Rect(x, y, x+lw, y+lh), logo)
	}
	for i, label := range labels {
		x, y := x0+s(m.ItemsAt[0]), y0+s(m.ItemsAt[1]+i*m.ItemStep)
		if i == selected && skull != nil {
			b := skull.Bounds()
			xs, ys := x-s(b.Dx()+m.SkullGap), y0+s(m.ItemsAt[1]+i*m.ItemStep+m.SkullYOffset)
			o.DrawSprite(image.Rect(xs, ys, xs+s(b.Dx()), ys+s(b.Dy())), skull)
		}
		if scale == 1 {
			f.DrawMenu(o, x, y, label, MenuTextTitle, i == selected)
		} else {
			f.drawMenuScaled(o, x, y, scale, label, i == selected)
		}
	}
}

// drawTextPage keeps 10/8px glyphs on narrow screens by wrapping before
// falling back to scaling the whole layout on vertically constrained terminals.
func (f *FontRenderer) drawTextPage(o *Overlay, m *Menu, p spec.NativeMenuPage) {
	w, h := o.bounds.Dx(), o.bounds.Dy()
	edge := min(f.menuStyle.EdgeInset, w/4)
	cw := min(w, p.Size[0])
	gap := f.menuStyle.Main.SkullGap
	skullW := 0
	if m.Cursor != nil {
		skullW = m.Cursor.Rect.Dx()
	}
	x := min(p.ItemsAt[0], max(skullW+gap+edge, p.ItemsAt[0]-(p.Size[0]-cw)/2))
	x = min(x, cw-edge-1)
	type line struct {
		text   string
		mode   MenuTextMode
		x, y   int
		bright bool
	}
	var lines []line
	var sliders []struct{ x, y, val, max int }
	y := p.TitleY
	titleMode := MenuTextTitle
	if m.Page == "options" {
		titleMode = MenuTextBig
	}
	for _, title := range m.Titles {
		for _, s := range wrapText(title, max(1, cw-2*edge), func(t string) int { w, _ := f.MeasureMenu(t, titleMode); return w }) {
			tw, _ := f.MeasureMenu(s, titleMode)
			lines = append(lines, line{s, titleMode, (cw - tw) / 2, y, true})
			y += p.TitleStep
		}
	}
	y = max(p.ItemsAt[1], y)
	skullY := -1
	for i, it := range m.Items {
		if i == m.Selected {
			skullY = y + f.menuStyle.Main.SkullYOffset
		}
		measure := func(s string) int { w, _ := f.MeasureMenu(s, MenuTextTitle); return w }
		available := max(1, cw-x-edge)
		for _, l := range wrapText(it.Label, available, measure) {
			lines = append(lines, line{l, MenuTextTitle, x, y, i == m.Selected})
			y += p.ItemStep
		}
		if it.Toggle != "" {
			end := lines[len(lines)-1]
			tx, ty := x+measure(end.text)+f.menuStyle.ToggleGap, end.y
			if tx+measure(it.Toggle) > cw-edge {
				tx, ty = x, y
				y += p.ItemStep
			}
			lines = append(lines, line{it.Toggle, MenuTextTitle, tx, ty, it.Toggle == "ON"})
		}
		if it.Max > 0 {
			sl := f.menuStyle.Slider
			sy := y - p.ItemStep + sl.YOffset
			sliders = append(sliders, struct{ x, y, val, max int }{x, sy, it.Value, it.Max})
			y = max(y+sl.YOffset, sy+sl.Size[1]+2*o.ch-1)
		}
	}
	designH := max(p.Size[1], y+edge)
	scale := min(1.0, float64(h)/float64(designH))
	// The final fallback scales the same masks and slider/skull shapes together.
	dst := o
	if scale < 1 {
		dst = NewOverlay(image.Rect(0, 0, cw, designH), o.cw, o.ch)
	}
	x0, y0 := 0, 0
	if dst == o {
		x0, y0 = (w-cw)/2, (h-designH)/2
	}
	for _, l := range lines {
		f.DrawMenu(dst, x0+l.x, y0+l.y, l.text, l.mode, l.bright)
	}
	if skullY >= 0 && m.Cursor != nil {
		s := image.Pt(x0+x-skullW-gap, y0+skullY)
		dst.DrawSprite(image.Rectangle{Min: s, Max: s.Add(m.Cursor.Rect.Size())}, m.Cursor)
	}
	for _, s := range sliders {
		sy := ((y0 + s.y + o.ch - 1) / o.ch) * o.ch
		f.drawSlider(dst, x0+s.x, sy, min(cw-s.x-edge, f.menuStyle.Slider.Size[0]), s.val, s.max)
	}
	if dst != o {
		o.blitFit(dst, scale)
	}
}

func (f *FontRenderer) drawPrompt(o *Overlay, text string) {
	w, h := o.bounds.Dx(), o.bounds.Dy()
	edge := min(f.menuStyle.EdgeInset, w/4)
	lines := wrapText(text, max(1, w-2*edge), func(s string) int { w, _ := f.MeasureSTCFN(s); return w })
	step := f.menuStyle.STCFNLineStep
	height := len(lines) * step
	dst := o
	if height > h {
		dst = NewOverlay(image.Rect(0, 0, w, height), o.cw, o.ch)
	}
	y := (dst.bounds.Dy() - height) / 2
	for _, l := range lines {
		tw, _ := f.MeasureSTCFN(l)
		f.DrawSTCFN(dst, (w-tw)/2, y, l)
		y += step
	}
	if dst != o {
		o.blitFit(dst, float64(h)/float64(height))
	}
}

func wrapText(text string, width int, measure func(string) int) []string {
	var out []string
	for _, paragraph := range strings.Split(text, "\n") {
		line := ""
		for _, word := range strings.Fields(paragraph) {
			if line != "" && measure(line+" "+word) > width {
				out = append(out, line)
				line = ""
			}
			if line != "" {
				line += " "
			}
			for _, r := range word {
				if line != "" && measure(line+string(r)) > width {
					out = append(out, line)
					line = ""
				}
				line += string(r)
			}
		}
		out = append(out, line)
	}
	return out
}

func (f *FontRenderer) drawSlider(o *Overlay, x, y, w, value, maximum int) {
	s := f.menuStyle.Slider
	h := s.Size[1]
	if w <= 2*s.Inset+s.KnobWidth {
		return
	}
	frame, _ := parseHexRGBA(s.Frame)
	interior, _ := parseHexRGBA(s.Interior)
	track, _ := parseHexRGBA(s.Track)
	top, _ := parseHexRGBA(s.KnobTop)
	bottom, _ := parseHexRGBA(s.KnobBottom)
	k := s.Inset + pyRound(float64(w-2*s.Inset-s.KnobWidth)*float64(min(max(value, 0), maximum))/float64(maximum))
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			c := interior
			switch {
			case dx == 0 || dx == w-1 || dy == 0 || dy == h-1:
				c = frame
			case dx >= s.Inset && dx < w-s.Inset && dy >= s.Inset && dy < h-s.Inset:
				c = track
				if dx >= k && dx < k+s.KnobWidth {
					knob := bottom
					if dy < h/2 {
						knob = top
					}
					o.put(x+dx, y+dy, knob, false)
				}
			}
			o.putBacking(x+dx, y+dy, c)
		}
	}
}

func (f *FontRenderer) drawMenuScaled(o *Overlay, x, y int, scale float64, text string, selected bool) {
	w, h := f.MeasureMenu(text, MenuTextTitle)
	if w == 0 || h == 0 {
		return
	}
	// Use the original glyphs for bevel edges and sample only their mask.
	src := image.NewRGBA(image.Rect(0, 0, w, h))
	f.menuStrokes(0, 0, text, MenuTextTitle, selected, src.SetRGBA)
	dw := max(1, int(math.Round(float64(w)*scale)))
	dh := max(1, int(math.Round(float64(h)*scale)))
	for dy := 0; dy < dh; dy++ {
		for dx := 0; dx < dw; dx++ {
			o.put(x+dx, y+dy, src.RGBAAt(dx*w/dw, dy*h/dh), false)
		}
	}
}

// DrawMessage puts a HUD message at the native spec's viewport-relative origin.
func (f *FontRenderer) DrawMessage(o *Overlay, text string) {
	p := f.menuStyle.MessageAt
	f.DrawSTCFN(o, p[0], p[1], text)
}

// LegacyItemStep is the virtual row step of menu metadata from older engines.
func (f *FontRenderer) LegacyItemStep() int { return f.menuStyle.LegacyItemStep }
