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
	pixels      [6]color.RGBA
	mask        int
	sprite      int
	backing     [6]color.RGBA
	backingMask int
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

// putBacking adds widget chrome to the underlying scene for this cell.
func (o *Overlay) putBacking(x, y int, c color.RGBA) {
	if !image.Pt(x, y).In(o.bounds) {
		return
	}
	p := image.Pt(x/o.cw, y/o.ch)
	i := y%o.ch*o.cw + x%o.cw
	cell := o.cells[p]
	cell.backing[i] = c
	cell.backingMask |= 1 << i
	o.cells[p] = cell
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
				if c.backingMask&(1<<i) != 0 {
					bg[i] = c.backing[i]
				} else {
					bg[i] = scene.RGBAAt(x*o.cw+i%o.cw, y*o.ch+i/o.cw)
				}
			}
			back := meanColor(bg, all)
			var cell Cell
			if c.mask == 0 {
				cell = o.quantizeSprite(bg)
			} else if c.sprite != 0 {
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

// quantizeSprite searches the two RGB clusters exactly (at most 31 splits).
// Luminance alone groups saturated blue with dark gray, losing the logo's rim.
func (o *Overlay) quantizeSprite(p [6]color.RGBA) Cell {
	n := o.cw * o.ch
	all := (1 << n) - 1
	if varying := rgbSpread(p[:n]); !varying {
		return Cell{Glyph: ' ', BG: meanColor(p, all)}
	}
	bestError := int(^uint(0) >> 1)
	var best Cell
	// One representative of each pair of complementary masks.
	for mask := 1; mask <= all/2; mask++ {
		fg, bg := meanColor(p, mask), meanColor(p, all^mask)
		err := 0
		for i, c := range p[:n] {
			if mask&(1<<i) != 0 {
				err += rgbDistance(c, fg)
			} else {
				err += rgbDistance(c, bg)
			}
		}
		if err < bestError {
			bestError = err
			best = Cell{Glyph: o.glyph(mask), FG: fg, BG: bg}
		}
	}
	return best
}

func rgbSpread(p []color.RGBA) bool {
	for i, c := range p {
		for _, other := range p[:i] {
			if rgbDistance(c, other) >= 4*4 {
				return true
			}
		}
	}
	return false
}

func rgbDistance(a, b color.RGBA) int {
	r, g, bl := int(a.R)-int(b.R), int(a.G)-int(b.G), int(a.B)-int(b.B)
	return r*r + g*g + bl*bl
}

// blitFit is the small-height fallback for whole-page layouts. Resampling
// preserves the distinction between scene chrome, font mask and sprite pixels.
func (o *Overlay) blitFit(src *Overlay, scale float64) {
	w, h := src.bounds.Dx(), src.bounds.Dy()
	dw, dh := max(1, int(float64(w)*scale)), max(1, int(float64(h)*scale))
	x0, y0 := (o.bounds.Dx()-dw)/2, (o.bounds.Dy()-dh)/2
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			sx, sy := x*w/dw, y*h/dh
			c := src.cells[image.Pt(sx/src.cw, sy/src.ch)]
			i := sy%src.ch*src.cw + sx%src.cw
			bit := 1 << i
			if c.backingMask&bit != 0 {
				o.putBacking(x+x0, y+y0, c.backing[i])
			}
			if c.mask&bit != 0 {
				o.put(x+x0, y+y0, c.pixels[i], c.sprite&bit != 0)
			}
		}
	}
}
