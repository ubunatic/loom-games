package nativehud

import (
	"image"
	"math"
)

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
