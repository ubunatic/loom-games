package nativehud

import (
	"image"
	"strings"
	"testing"
)

func TestEpisodeLongLabelWrapsWithoutDroppingGlyphs(t *testing.T) {
	f := loadTestFontRenderer(t)
	label := "Knee-Deep in the Dead"
	const width = 160
	x := 20 + f.menuStyle.Main.SkullGap + f.menuStyle.EdgeInset
	lines := wrapText(label, width-x-f.menuStyle.EdgeInset, func(s string) int { w, _ := f.MeasureMenu(s, MenuTextTitle); return w })
	if len(lines) < 2 || strings.Join(lines, " ") != label {
		t.Fatalf("bad wrap %q", lines)
	}
	o := NewOverlay(image.Rect(0, 0, width, 144), 2, 3)
	f.DrawPage(o, &Menu{Page: "episode", Titles: []string{"Which Episode"}, Selected: 0, Cursor: image.NewRGBA(image.Rect(0, 0, 20, 19)), Items: []MenuItem{{Label: label}, {Label: "The Shores of Hell"}, {Label: "Inferno"}}})
	scene := image.NewRGBA(o.bounds)
	spans := o.Compose(scene)
	if len(spans) == 0 {
		t.Fatal("no episode overlay")
	}
	for _, sp := range spans {
		if sp.Col+len(sp.Cells) > width/2 || sp.Row >= 144/3 {
			t.Fatalf("outside viewport: %+v", sp)
		}
	}
}

func TestSliderUsesBackingAndKnobMask(t *testing.T) {
	f := loadTestFontRenderer(t)
	o := NewOverlay(image.Rect(0, 0, 160, 12), 2, 3)
	f.drawSlider(o, 0, 0, 132, 9, 15)
	var knobs int
	for p, c := range o.cells {
		if c.mask == 0 {
			continue
		}
		if p.Y != 1 || c.sprite != 0 || c.mask&c.backingMask != c.mask {
			t.Fatalf("bad knob at %v: %+v", p, c)
		}
		knobs++
	}
	if knobs < 2 {
		t.Fatalf("missing slider knob: %d cells", knobs)
	}
}
