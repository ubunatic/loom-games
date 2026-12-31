package nativehud

import (
	"image"
	"strings"
	"testing"

	"ubunatic.com/loom-games/internal/spec"
)

func loadTestFontRenderer(t *testing.T) *FontRenderer {
	t.Helper()
	fonts, err := spec.LoadDoomNativeFontsSpec()
	if err != nil {
		t.Fatalf("LoadDoomNativeFontsSpec: %v", err)
	}
	hud, err := spec.LoadDoomNativeHUDSpec()
	if err != nil {
		t.Fatalf("LoadDoomNativeHUDSpec: %v", err)
	}
	fr, err := NewFontRenderer(fonts, hud.Big)
	if err != nil {
		t.Fatalf("NewFontRenderer: %v", err)
	}
	return fr
}

func TestSTCFNDrawsRawWithoutOutline(t *testing.T) {
	fr := loadTestFontRenderer(t)
	o := NewOverlay(image.Rect(0, 0, 120, 18), 2, 3)
	fr.DrawSTCFN(o, 0, 0, "A")
	g, _ := fr.lookupSTCFN('A')
	for i, ci := range g.pix {
		x, y := i%g.w, i/g.w
		c := o.cells[image.Pt(x/2, y/3)]
		bit := 1 << (y%3*2 + x%2)
		want := ci != 0 && fr.palette[ci-1].R > 80
		if got := c.mask&bit != 0; got != want {
			t.Fatalf("stroke at %d,%d = %t want %t", x, y, got, want)
		}
	}
}

func TestMenuTextBevelWithoutShadow(t *testing.T) {
	fr := loadTestFontRenderer(t)
	w, h := fr.MeasureMenu("A", MenuTextTitle)
	if w <= 0 || h != 10 {
		t.Fatalf("unexpected MeasureMenu: %dx%d", w, h)
	}
	o := NewOverlay(image.Rect(0, 0, 24, 18), 2, 3)
	fr.DrawMenu(o, 2, 3, "A", MenuTextTitle, true)
	var count int
	tones := make(map[uint8]bool)
	for p, c := range o.cells {
		for i, rgb := range c.pixels {
			if c.mask&(1<<i) == 0 {
				continue
			}
			x, y := p.X*2+i%2-2, p.Y*3+i/2-3
			if x < 0 || y < 0 || x >= w || y >= h || fr.menuBig['A'][y][x] != '#' {
				t.Fatalf("extra pixels outside glyph: %d,%d", x, y)
			}
			if rgb.G != 18 || rgb.B != 12 || rgb.R < 112 {
				t.Fatalf("unexpected selected color: %v", rgb)
			}
			tones[rgb.R] = true
			count++
		}
	}
	var want int
	for _, row := range fr.menuBig['A'] {
		want += strings.Count(row, "#")
	}
	if count != want || len(tones) < 2 {
		t.Fatalf("strokes %d/%d and %d tones", count, want, len(tones))
	}
}

func TestSTCFNPunctuationUsesPatchTop(t *testing.T) {
	f := loadTestFontRenderer(t)
	for _, r := range ".,-_" {
		g, ok := f.lookupSTCFN(r)
		if !ok || g.top >= 0 {
			t.Fatalf("bad punctuation fixture for %q", r)
		}
		o := NewOverlay(image.Rect(0, 0, 30, 18), 2, 3)
		f.DrawSTCFN(o, 0, 0, string(r))
		w, h := f.MeasureSTCFN(string(r))
		if w != g.w || h != g.h-g.top {
			t.Fatalf("%q measured %dx%d", r, w, h)
		}
		for i, ci := range g.pix {
			if ci == 0 || f.palette[ci-1].R <= 80 {
				continue
			}
			x, y := i%g.w, i/g.w-g.top
			c := o.cells[image.Pt(x/2, y/3)]
			if c.mask&(1<<(y%3*2+x%2)) == 0 {
				t.Fatalf("%q missing stroke at %d,%d", r, x, y)
			}
		}
	}
}
