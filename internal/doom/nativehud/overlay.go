package nativehud

import (
	"image"
	"image/color"
)

// Overlay collects opaque UI subpixels by cell. Coordinates are relative to
// the viewport, not to the underlying (potentially differently sized) frame.
type Overlay struct {
	bounds image.Rectangle
	cw, ch int
	cells  map[image.Point]overlayCell
}

type overlayCell struct {
	pixels [6]color.RGBA
	mask   int
	sprite int
}

// NewOverlay accepts the terminal renderer's 2×3, 2×2 or 1×2 cell geometry.
func NewOverlay(bounds image.Rectangle, cw, ch int) *Overlay {
	return &Overlay{bounds: bounds, cw: cw, ch: ch, cells: make(map[image.Point]overlayCell)}
}

func (o *Overlay) put(x, y int, c color.RGBA, sprite bool) {
	p := image.Pt(x, y)
	if c.A == 0 || !p.In(o.bounds) {
		return
	}
	q := image.Pt(x/o.cw, y/o.ch)
	i := y%o.ch*o.cw + x%o.cw
	cell := o.cells[q]
	cell.pixels[i] = c
	cell.mask |= 1 << i
	if sprite {
		cell.sprite |= 1 << i
	} else {
		cell.sprite &^= 1 << i
	}
	o.cells[q] = cell
}

// DrawSprite blits a transparent WAD patch, nearest-neighbor when resized.
// A sprite cell can spend both colors on the original artwork, unlike text.
func (o *Overlay) DrawSprite(dst image.Rectangle, src *image.RGBA) {
	if src == nil || src.Bounds().Empty() || dst.Empty() {
		return
	}
	b := src.Bounds()
	clip := dst.Intersect(o.bounds)
	for y := clip.Min.Y; y < clip.Max.Y; y++ {
		for x := clip.Min.X; x < clip.Max.X; x++ {
			sx := b.Min.X + (x-dst.Min.X)*b.Dx()/dst.Dx()
			sy := b.Min.Y + (y-dst.Min.Y)*b.Dy()/dst.Dy()
			o.put(x, y, src.RGBAAt(sx, sy), true)
		}
	}
}

// Compose emits only touched cell runs, for splicing over the already-rendered
// scene. Read the original scaled scene (not its quantized FG/BG) for an
// unbiased mean. Transparency never changes the scene outside a touched cell.
func (o *Overlay) Compose(scene *image.RGBA) []Span {
	if len(o.cells) == 0 {
		return nil
	}
	var spans []Span
	for y := 0; y*o.ch < o.bounds.Max.Y; y++ {
		start := len(spans)
		for x := 0; x*o.cw < o.bounds.Max.X; x++ {
			c, ok := o.cells[image.Pt(x, y)]
			if !ok {
				continue
			}
			n := o.cw * o.ch
			all := (1 << n) - 1
			var bg [6]color.RGBA
			for i := 0; i < n; i++ {
				bg[i] = scene.RGBAAt(x*o.cw+i%o.cw, y*o.ch+i/o.cw)
			}
			back := meanColor(bg, all)
			var cell Cell
			if c.sprite != 0 {
				for i := 0; i < n; i++ {
					if c.mask&(1<<i) == 0 {
						c.pixels[i] = back
					}
				}
				cell = o.quantizeSprite(c.pixels)
			} else {
				fg := meanColor(c.pixels, c.mask)
				if c.mask == all {
					cell = Cell{Glyph: ' ', BG: fg}
				} else {
					cell = Cell{Glyph: o.glyph(c.mask), FG: fg, BG: back}
				}
			}
			if len(spans) == start || spans[len(spans)-1].Col+len(spans[len(spans)-1].Cells) != x {
				spans = append(spans, Span{Row: y, Col: x, Kind: SpanScene})
			}
			last := &spans[len(spans)-1]
			last.Cells = append(last.Cells, cell)
		}
	}
	return spans
}

func meanColor(p [6]color.RGBA, mask int) color.RGBA {
	var r, g, b, n int
	for i, c := range p {
		if mask&(1<<i) != 0 {
			r, g, b, n = r+int(c.R), g+int(c.G), b+int(c.B), n+1
		}
	}
	return color.RGBA{R: uint8(pyRound(float64(r) / float64(n))), G: uint8(pyRound(float64(g) / float64(n))), B: uint8(pyRound(float64(b) / float64(n))), A: 255}
}

func (o *Overlay) glyph(mask int) rune {
	switch {
	case o.cw == 1:
		return []rune(" ▀▄█")[mask]
	case o.ch == 2:
		return []rune(" ▘▝▀▖▌▞▛▗▚▐▜▄▙▟█")[mask]
	default:
		return maskToSextant(mask)
	}
}

// Match the reference preview's two-cluster luminance split, including its
// near-flat cutoff. Both colors are RGB means, not luminance colors.
func (o *Overlay) quantizeSprite(p [6]color.RGBA) Cell {
	n := o.cw * o.ch
	all := (1 << n) - 1
	var luma [6]int
	lo, hi := 255000, 0
	for i, c := range p[:n] {
		luma[i] = 299*int(c.R) + 587*int(c.G) + 114*int(c.B)
		lo, hi = min(lo, luma[i]), max(hi, luma[i])
	}
	if hi-lo < 4000 {
		return Cell{Glyph: ' ', BG: meanColor(p, all)}
	}
	bits := 0
	for i, l := range luma[:n] {
		if 2*l >= lo+hi {
			bits |= 1 << i
		}
	}
	return Cell{Glyph: o.glyph(bits), FG: meanColor(p, bits), BG: meanColor(p, all^bits)}
}
