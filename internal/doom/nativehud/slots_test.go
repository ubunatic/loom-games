package nativehud

import (
	"image"
	"testing"
)

func TestSlotTextAndCursorStayWithinTrough(t *testing.T) {
	f := loadTestFontRenderer(t)
	o := NewOverlay(image.Rect(0, 0, 160, 40), 2, 3)
	s := f.menuStyle.Slots
	trough := image.Rect(10, s.Trough[0], 110, s.Trough[1])
	f.drawSlotText(o, trough, s.TextAt, MenuItem{Label: "TALL Q, AND PUNCTUATION-000.", Editing: true, Cursor: true})
	cursorColor, err := parseHexRGBA(s.CursorColor)
	if err != nil {
		t.Fatal(err)
	}
	seenCursor := false
	for p, c := range o.cells {
		for i, rgb := range c.pixels {
			if c.mask&(1<<i) == 0 {
				continue
			}
			x, y := p.X*2+i%2, p.Y*3+i/2
			if !image.Pt(x, y).In(trough) {
				t.Fatalf("slot stroke at (%d,%d) escaped trough", x, y)
			}
			if rgb == cursorColor {
				seenCursor = true
				if y < s.TextAt+4 {
					t.Fatalf("cursor drawn above its baseline: %d", y)
				}
			}
		}
	}
	if !seenCursor {
		t.Fatal("fitting the label dropped the cursor")
	}
}
