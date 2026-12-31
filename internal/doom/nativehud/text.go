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
// into an overlay using spec/doom-native-fonts.yaml and the
// bevel lighting parameters from spec/doom-native-hud.yaml.
type FontRenderer struct {
	palette      []color.RGBA
	stcfnSpace   int
	stcfn        map[rune]stcfnCompiled
	menuGap      int
	menuSmallOff int
	menuStyle    spec.NativeMenuStyle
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
		menuStyle:    fonts.Menu,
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

// MeasureSTCFN returns the width and bottom extent from the line origin,
// including WAD top offsets and the baseline step between lines.
func (f *FontRenderer) MeasureSTCFN(text string) (int, int) {
	width, lineW, y, height := 0, 0, 0, 0
	for _, r := range text {
		if r == '\n' {
			width = max(width, lineW)
			lineW = 0
			y += f.menuStyle.STCFNLineStep
			continue
		}
		g, ok := f.lookupSTCFN(r)
		if !ok {
			lineW += f.stcfnSpace
			continue
		}
		lineW += g.w
		height = max(height, y+g.h-g.top)
	}
	return max(width, lineW), height
}

// DrawSTCFN adds raw glyph strokes, excluding the WAD's baked dark outlines.
func (f *FontRenderer) DrawSTCFN(o *Overlay, x, y int, text string) {
	f.stcfnStrokes(x, y, text, func(x, y int, c color.RGBA) { o.put(x, y, c, false) })
}

func (f *FontRenderer) stcfnStrokes(x, y int, text string, put func(int, int, color.RGBA)) {
	pen := x
	for _, r := range text {
		if r == '\n' {
			pen = x
			y += f.menuStyle.STCFNLineStep
			continue
		}
		g, ok := f.lookupSTCFN(r)
		if !ok {
			pen += f.stcfnSpace
			continue
		}
		for i, ci := range g.pix {
			if ci == 0 {
				continue
			}
			c := f.palette[ci-1]
			if int(c.R) > f.menuStyle.STCFNOutlineMaxRed {
				put(pen+i%g.w, y-g.top+i/g.w, c)
			}
		}
		pen += g.w
	}
}

// HasMenuGlyph reports whether a rune has a glyph of the selected size.
func (f *FontRenderer) HasMenuGlyph(r rune, mode MenuTextMode) bool {
	g, _ := f.lookupMenuGlyph(r, mode)
	return len(g) != 0
}

func (f *FontRenderer) menuGlyph(r rune, mode MenuTextMode) ([]string, int) {
	if g, y := f.lookupMenuGlyph(r, mode); g != nil {
		return g, y
	}
	return f.menuBig['?'], 0
}

func (f *FontRenderer) lookupMenuGlyph(r rune, mode MenuTextMode) ([]string, int) {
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
		if unicode.IsUpper(r) || strings.ContainsRune("!:.-'?,", r) {
			if g, ok := f.menuBig[r]; ok {
				return g, 0
			}
		} else {
			if g, ok := f.menuSmall[unicode.ToUpper(r)]; ok {
				return g, f.menuSmallOff
			}
		}
	}
	return nil, 0
}

// MeasureMenu returns the subpixel width and height of a menu label.
func (f *FontRenderer) MeasureMenu(text string, mode MenuTextMode) (int, int) {
	w, h := 0, 0
	for _, r := range text {
		g, oy := f.menuGlyph(r, mode)
		if len(g) == 0 {
			continue
		}
		w += len(g[0]) + f.menuGap
		h = max(h, oy+len(g))
	}
	return max(0, w-f.menuGap), h
}

// DrawMenu adds beveled text to the UI mask. Only glyph strokes (no shadow) are
// emitted; cells average these colors independently of the scene.
func (f *FontRenderer) DrawMenu(o *Overlay, x, y int, text string, mode MenuTextMode, selected bool) {
	f.menuStrokes(x, y, text, mode, selected, func(x, y int, c color.RGBA) { o.put(x, y, c, false) })
}

func (f *FontRenderer) menuStrokes(x, y int, text string, mode MenuTextMode, selected bool, put func(int, int, color.RGBA)) {
	fill := make(map[point]int)
	var order []point
	for _, r := range text {
		g, oy := f.menuGlyph(r, mode)
		if len(g) == 0 {
			continue
		}
		for iy, row := range g {
			for ix, bit := range row {
				if bit == '#' {
					p := point{x + ix, y + oy + iy}
					fill[p] = iy
					order = append(order, p)
				}
			}
		}
		x += len(g[0]) + f.menuGap
	}
	base, high := f.bevel.RedBase, f.bevel.RedHigh
	var green, blue uint8
	if selected {
		style := f.menuStyle.Selected
		base, high = style.Base, style.High
		green, blue = uint8(style.Green), uint8(style.Blue)
	}
	rnd := newMT19937(f.menuStyle.BevelSeed)
	for _, p := range order {
		_, hasUp := fill[point{p.x, p.y - 1}]
		_, hasLeft := fill[point{p.x - 1, p.y}]
		_, hasDown := fill[point{p.x, p.y + 1}]
		_, hasRight := fill[point{p.x + 1, p.y}]
		v := base - f.bevel.RedRow*fill[p]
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
		v += rnd.randint(-f.menuStyle.BevelNoise, f.menuStyle.BevelNoise)
		put(p.x, p.y, color.RGBA{R: uint8(min(high, max(v, f.bevel.RedLow))), G: green, B: blue, A: 255})
	}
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
