package nativehud

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"unicode"

	"ubunatic.com/loom-games/internal/spec"
)

// MenuTextMode selects which glyph sizing rule DrawMenu applies.
type MenuTextMode int

const (
	// MenuTextTitle uses 10px big caps for uppercase/punctuation and 8px small-caps for lowercase.
	MenuTextTitle MenuTextMode = iota
	// MenuTextBig uses 10px big caps for every character.
	MenuTextBig
	// MenuTextSmall uses 8px small-caps for every character.
	MenuTextSmall
)

type stcfnCompiled struct {
	w, h int
	top  int
	// pix stores palette index + 1; 0 means transparent.
	pix []uint8
}

// FontRenderer draws RAW STCFN* HUD text and beveled red menu text directly
// into an RGBA subpixel buffer using spec/doom-native-fonts.yaml and the
// bevel lighting parameters from spec/doom-native-hud.yaml.
type FontRenderer struct {
	palette      []color.RGBA
	stcfnSpace   int
	stcfn        map[rune]stcfnCompiled
	menuGap      int
	menuSmallOff int
	menuShadow   int
	menuBig      map[rune][]string
	menuSmall    map[rune][]string
	bevel        spec.NativeHUDBig
}

// NewFontRenderer builds a FontRenderer from validated native font and HUD bevel specs.
func NewFontRenderer(fonts spec.DoomNativeFontsSpec, bevel spec.NativeHUDBig) (*FontRenderer, error) {
	pal := make([]color.RGBA, len(fonts.STCFNPalette))
	for i, hexStr := range fonts.STCFNPalette {
		c, err := parseHexRGBA(hexStr)
		if err != nil {
			return nil, fmt.Errorf("nativehud: stcfn palette[%d]: %w", i, err)
		}
		pal[i] = c
	}
	stcfn := make(map[rune]stcfnCompiled, len(fonts.FontSTCFN))
	for k, g := range fonts.FontSTCFN {
		rs := []rune(k)
		if len(rs) != 1 {
			continue
		}
		pix := make([]uint8, g.W*g.H)
		for y, row := range g.Rows {
			for x := 0; x < g.W; x++ {
				ch := row[x]
				if ch == '.' {
					continue
				}
				idx, err := strconv.ParseUint(string(ch), 16, 8)
				if err != nil || int(idx) >= len(pal) {
					return nil, fmt.Errorf("nativehud: stcfn[%q] invalid index %q", k, ch)
				}
				pix[y*g.W+x] = uint8(idx + 1)
			}
		}
		stcfn[rs[0]] = stcfnCompiled{w: g.W, h: g.H, top: g.Top, pix: pix}
	}
	return &FontRenderer{
		palette:      pal,
		stcfnSpace:   fonts.STCFNSpaceWidth,
		stcfn:        stcfn,
		menuGap:      fonts.MenuGap,
		menuSmallOff: fonts.MenuSmallYOffset,
		menuShadow:   fonts.MenuShadowDrop,
		menuBig:      compileRuneRows(fonts.FontMenuBig),
		menuSmall:    compileRuneRows(fonts.FontMenuSmall),
		bevel:        bevel,
	}, nil
}

func compileRuneRows(src map[string][]string) map[rune][]string {
	out := make(map[rune][]string, len(src))
	for k, rows := range src {
		rs := []rune(k)
		if len(rs) == 1 {
			out[rs[0]] = rows
		}
	}
	return out
}

func (f *FontRenderer) lookupSTCFN(r rune) (stcfnCompiled, bool) {
	if g, ok := f.stcfn[r]; ok {
		return g, true
	}
	g, ok := f.stcfn[unicode.ToUpper(r)]
	return g, ok
}

// MeasureSTCFN returns the pixel width and max height of text in STCFN* font units.
func (f *FontRenderer) MeasureSTCFN(text string) (int, int) {
	w, h := 0, 0
	for _, r := range text {
		g, ok := f.lookupSTCFN(r)
		if !ok {
			w += f.stcfnSpace
			continue
		}
		w += g.w
		if g.h > h {
			h = g.h
		}
	}
	return w, h
}

// DrawSTCFNRGBA composites RAW STCFN* glyphs onto a tightly packed RGBA byte slice
// (4 bytes per pixel) with transparent cutout over existing scene pixels.
func (f *FontRenderer) DrawSTCFNRGBA(buf []byte, strideW, strideH, x0, y0 int, text string) int {
	pen := x0
	for _, r := range text {
		g, ok := f.lookupSTCFN(r)
		if !ok {
			pen += f.stcfnSpace
			continue
		}
		for gy := 0; gy < g.h; gy++ {
			py := y0 + gy
			if py < 0 || py >= strideH {
				continue
			}
			for gx := 0; gx < g.w; gx++ {
				px := pen + gx
				if px < 0 || px >= strideW {
					continue
				}
				ci := g.pix[gy*g.w+gx]
				if ci == 0 {
					continue
				}
				c := f.palette[ci-1]
				off := (py*strideW + px) * 4
				buf[off] = c.R
				buf[off+1] = c.G
				buf[off+2] = c.B
				buf[off+3] = 255
			}
		}
		pen += g.w
	}
	return pen
}

func (f *FontRenderer) menuGlyph(r rune, mode MenuTextMode) ([]string, int) {
	switch mode {
	case MenuTextBig:
		if g, ok := f.menuBig[unicode.ToUpper(r)]; ok {
			return g, 0
		}
	case MenuTextSmall:
		if g, ok := f.menuSmall[unicode.ToUpper(r)]; ok {
			return g, f.menuSmallOff
		}
	default:
		if unicode.IsUpper(r) || strings.ContainsRune("!:.-", r) {
			if g, ok := f.menuBig[r]; ok {
				return g, 0
			}
		} else {
			if g, ok := f.menuSmall[unicode.ToUpper(r)]; ok {
				return g, f.menuSmallOff
			}
		}
	}
	if sp, ok := f.menuBig[' ']; ok {
		return sp, 0
	}
	return nil, 0
}

// MeasureMenu returns the subpixel width and height of text rendered with DrawMenuRGBA.
func (f *FontRenderer) MeasureMenu(text string, mode MenuTextMode) (int, int) {
	w := 0
	for i, r := range text {
		g, _ := f.menuGlyph(r, mode)
		if len(g) == 0 {
			continue
		}
		w += len(g[0])
		if i < len(text)-1 {
			w += f.menuGap
		}
	}
	return w, 10
}

// DrawMenuRGBA renders beveled red Big + Small-caps menu text onto a tightly
// packed RGBA byte slice using the exact font_big bevel rules and partial-cell
// averaging so 2x3 sextants stay smooth.
func (f *FontRenderer) DrawMenuRGBA(buf []byte, strideW, strideH, x0, y0 int, text string, mode MenuTextMode) int {
	type glyphCoord struct{ ix, iy int }
	fill := make(map[point]glyphCoord)
	pen := x0
	for _, r := range text {
		g, oy := f.menuGlyph(r, mode)
		if len(g) == 0 {
			continue
		}
		gw := len(g[0])
		for iy, row := range g {
			for ix := 0; ix < gw; ix++ {
				if row[ix] != '#' {
					continue
				}
				px, py := pen+ix, y0+oy+iy
				if px >= 0 && px < strideW && py >= 0 && py < strideH {
					fill[point{px, py}] = glyphCoord{ix, iy}
				}
			}
		}
		pen += gw + f.menuGap
	}

	// Tight bottom-right drop shadow darkened relative to background.
	if f.menuShadow > 0 {
		shadow := make(map[point]struct{}, len(fill))
		for p := range fill {
			np := point{p.x + 1, p.y + 1}
			if _, ok := fill[np]; ok {
				continue
			}
			if np.x >= 0 && np.x < strideW && np.y >= 0 && np.y < strideH {
				shadow[np] = struct{}{}
			}
		}
		for p := range shadow {
			off := (p.y*strideW + p.x) * 4
			buf[off] = clampSub(buf[off], f.menuShadow)
			buf[off+1] = clampSub(buf[off+1], f.menuShadow)
			buf[off+2] = clampSub(buf[off+2], f.menuShadow)
		}
	}

	// Deterministic bevel shading matching Renderer.drawBigDigits.
	rnd := newMT19937(11)
	rg := make(map[point]int, len(fill))
	for p, ij := range fill {
		_, hasUp := fill[point{p.x, p.y - 1}]
		_, hasLeft := fill[point{p.x - 1, p.y}]
		_, hasDown := fill[point{p.x, p.y + 1}]
		_, hasRight := fill[point{p.x + 1, p.y}]
		v := f.bevel.RedBase - f.bevel.RedRow*ij.iy
		if !hasUp {
			v += f.bevel.RedTop
		} else if !hasLeft {
			v += f.bevel.RedLeft
		}
		if !hasDown {
			v -= f.bevel.RedBottom
		} else if !hasRight {
			v -= f.bevel.RedRight
		}
		if f.bevel.RedNoise > 0 {
			v += rnd.randint(-f.bevel.RedNoise, f.bevel.RedNoise)
		}
		if v < f.bevel.RedLow {
			v = f.bevel.RedLow
		} else if v > f.bevel.RedHigh {
			v = f.bevel.RedHigh
		}
		rg[p] = v
	}

	// Partial-cell averaging matching Renderer.drawBigDigits.
	for cy := 0; cy < strideH; cy += 3 {
		for cx := 0; cx < strideW; cx += 2 {
			var red []point
			for b := 0; b < 3; b++ {
				for a := 0; a < 2; a++ {
					p := point{cx + a, cy + b}
					if _, ok := rg[p]; ok {
						red = append(red, p)
					}
				}
			}
			if len(red) > 0 && len(red) < 6 {
				sum := 0
				for _, p := range red {
					sum += rg[p]
				}
				avg := pyRound(float64(sum) / float64(len(red)))
				for _, p := range red {
					rg[p] = avg
				}
			}
		}
	}

	for p, v := range rg {
		off := (p.y*strideW + p.x) * 4
		buf[off] = clampByte(v)
		buf[off+1] = 0
		buf[off+2] = 0
		buf[off+3] = 255
	}
	return pen
}

func parseHexRGBA(s string) (color.RGBA, error) {
	if len(s) != 7 || s[0] != '#' {
		return color.RGBA{}, fmt.Errorf("invalid hex color %q", s)
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return color.RGBA{}, fmt.Errorf("invalid hex color %q: %w", s, err)
	}
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}, nil
}

func clampSub(v uint8, d int) uint8 {
	out := int(v) - d
	if out < 0 {
		return 0
	}
	return uint8(out)
}
