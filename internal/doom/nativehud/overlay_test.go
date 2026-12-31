package nativehud

import (
	"image"
	"image/color"
	"reflect"
	"testing"
)

func TestOverlayUsesOriginalSceneMeanAndExactGlyphMask(t *testing.T) {
	scene := image.NewRGBA(image.Rect(0, 0, 6, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 6; x++ {
			scene.SetRGBA(x, y, color.RGBA{R: uint8(y * 90), G: uint8(x % 2 * 90), B: 36, A: 255})
		}
	}
	o := NewOverlay(scene.Bounds(), 2, 3)
	o.put(2, 0, color.RGBA{R: 220, A: 255}, false)
	o.put(3, 1, color.RGBA{R: 120, A: 255}, false)
	o.put(4, 1, color.RGBA{}, false)
	for y := 0; y < 3; y++ {
		for x := 0; x < 2; x++ {
			o.put(x, y, color.RGBA{R: 112, A: 255}, false)
		}
	}
	want := []Span{{Row: 0, Col: 0, Cells: []Cell{
		{Glyph: ' ', BG: color.RGBA{R: 112, A: 255}},
		{Glyph: maskToSextant(1 | 1<<3), FG: color.RGBA{R: 170, A: 255}, BG: color.RGBA{R: 90, G: 45, B: 36, A: 255}},
	}}}
	if got := o.Compose(scene); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestOverlaySpriteUsesTwoColorsAndReducedTransparency(t *testing.T) {
	scene := image.NewRGBA(image.Rect(0, 0, 6, 3))
	sprite := image.NewRGBA(scene.Bounds())
	dark := color.RGBA{R: 80, A: 255}
	bright := color.RGBA{R: 240, G: 150, B: 90, A: 255}
	for y := 0; y < 3; y++ {
		for x := 0; x < 6; x++ {
			scene.SetRGBA(x, y, color.RGBA{B: uint8(6 + y*6), A: 255})
		}
		sprite.SetRGBA(0, y, dark)
		sprite.SetRGBA(1, y, bright)
		sprite.SetRGBA(3, y, bright)
	}
	o := NewOverlay(scene.Bounds(), 2, 3)
	o.DrawSprite(scene.Bounds(), sprite)
	want := []Span{{Cells: []Cell{
		{Glyph: '▌', FG: dark, BG: bright},
		{Glyph: '▌', FG: color.RGBA{B: 12, A: 255}, BG: bright},
	}}}
	if got := o.Compose(scene); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestSpriteKeepsIsoluminantBlueRim(t *testing.T) {
	scene := image.NewRGBA(image.Rect(0, 0, 2, 3))
	gray := color.RGBA{R: 29, G: 29, B: 29, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	sprite := image.NewRGBA(image.Rect(0, 0, 2, 1))
	for y := 0; y < 3; y++ {
		for x := 0; x < 2; x++ {
			scene.SetRGBA(x, y, gray)
		}
	}
	for x := 0; x < 2; x++ {
		sprite.SetRGBA(x, 0, blue)
	}
	o := NewOverlay(scene.Bounds(), 2, 3)
	o.DrawSprite(image.Rect(0, 0, 2, 1), sprite)
	got := o.Compose(scene)[0].Cells[0]
	if got != (Cell{Glyph: maskToSextant(3), FG: blue, BG: gray}) {
		t.Fatalf("blue rim merged with dark scene: %+v", got)
	}
}

func TestSpriteKeepsDimJawAgainstDarkScene(t *testing.T) {
	scene := image.NewRGBA(image.Rect(0, 0, 2, 3))
	jaw := color.RGBA{R: 38, G: 29, B: 17, A: 255}
	gray := color.RGBA{R: 30, G: 30, B: 30, A: 255}
	for y := 0; y < 3; y++ {
		for x := 0; x < 2; x++ {
			scene.SetRGBA(x, y, gray)
		}
	}
	patch := image.NewRGBA(image.Rect(0, 0, 2, 1))
	patch.SetRGBA(0, 0, jaw)
	patch.SetRGBA(1, 0, jaw)
	o := NewOverlay(scene.Bounds(), 2, 3)
	o.DrawSprite(patch.Bounds(), patch)
	if got := o.Compose(scene)[0].Cells[0]; got != (Cell{Glyph: maskToSextant(3), FG: jaw, BG: gray}) {
		t.Fatalf("jaw lost against dark gray: %+v", got)
	}
}
