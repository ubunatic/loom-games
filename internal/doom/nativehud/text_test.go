package nativehud

import (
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

func TestSTCFNDrawsRawWithTransparency(t *testing.T) {
	fr := loadTestFontRenderer(t)
	w, h := 120, 16
	buf := make([]byte, w*h*4)
	// Fill with sentinel background color.
	for i := 0; i < len(buf); i += 4 {
		buf[i], buf[i+1], buf[i+2], buf[i+3] = 10, 20, 30, 255
	}
	tw, th := fr.MeasureSTCFN("Picked up a medikit.")
	if tw <= 0 || th <= 0 {
		t.Fatalf("unexpected MeasureSTCFN: %dx%d", tw, th)
	}
	fr.DrawSTCFNRGBA(buf, w, h, 2, 2, "A")
	changed, unchanged := 0, 0
	for i := 0; i < len(buf); i += 4 {
		if buf[i] == 10 && buf[i+1] == 20 && buf[i+2] == 30 {
			unchanged++
		} else {
			changed++
		}
	}
	if changed == 0 {
		t.Fatalf("DrawSTCFNRGBA did not modify any pixels")
	}
	if unchanged == 0 {
		t.Fatalf("DrawSTCFNRGBA did not leave transparent background pixels intact")
	}
}

func TestMenuTextBevelAndShadow(t *testing.T) {
	fr := loadTestFontRenderer(t)
	w, h := 120, 20
	buf := make([]byte, w*h*4)
	for i := 0; i < len(buf); i += 4 {
		buf[i], buf[i+1], buf[i+2], buf[i+3] = 60, 60, 60, 255
	}
	tw, th := fr.MeasureMenu("New Game", MenuTextTitle)
	if tw <= 0 || th != 10 {
		t.Fatalf("unexpected MeasureMenu: %dx%d", tw, th)
	}
	fr.DrawMenuRGBA(buf, w, h, 4, 4, "New Game", MenuTextTitle)
	reds, shadows := 0, 0
	for i := 0; i < len(buf); i += 4 {
		r, g, b := buf[i], buf[i+1], buf[i+2]
		if r >= 112 && g == 0 && b == 0 {
			reds++
		} else if r == 22 && g == 22 && b == 22 {
			shadows++
		}
	}
	if reds == 0 {
		t.Fatalf("DrawMenuRGBA produced no beveled red pixels")
	}
	if shadows == 0 {
		t.Fatalf("DrawMenuRGBA produced no relative drop-shadow pixels")
	}
}
