package probeb

import (
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"
)

func solidPatch(width, height int, tint color.RGBA) Patch {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetRGBA(x, y, tint)
		}
	}
	return Patch{pixels: img}
}

func syntheticMatcher() *Matcher {
	matcher := &Matcher{
		statusbar: solidPatch(frameWidth, 32, color.RGBA{R: 40, G: 50, B: 60, A: 255}),
		menu:      solidPatch(4, 4, color.RGBA{R: 200, G: 20, B: 30, A: 255}),
	}
	for digit := range matcher.digits {
		matcher.digits[digit] = solidPatch(2, 2, color.RGBA{R: uint8(digit + 1), G: 200, B: 80, A: 255})
	}
	for key := range matcher.keys {
		matcher.keys[key] = solidPatch(2, 2, color.RGBA{R: 80, G: uint8(key + 1), B: 200, A: 255})
	}
	return matcher
}

func syntheticFrame(matcher *Matcher, health, ammo int, keys [3]bool, menu bool) *image.RGBA {
	frame := image.NewRGBA(image.Rect(0, 0, frameWidth, frameHeight))
	drawPatch(frame, matcher.statusbar, 0, barTop)
	drawNumber := func(value, x, y int) {
		if value == 0 {
			drawPatch(frame, matcher.digits[0], x-14, y)
			return
		}
		for place := 0; value > 0 && place < 3; place++ {
			digit := value % 10
			value /= 10
			drawPatch(frame, matcher.digits[digit], x-14*(place+1), y)
		}
	}
	drawNumber(health, 90, 171)
	drawNumber(ammo, 44, 171)
	for slot, present := range keys {
		if present {
			drawPatch(frame, matcher.keys[slot], 239, 171+slot*10)
		}
	}
	if menu {
		drawPatch(frame, matcher.menu, 94, 2)
	}
	return frame
}

func TestMatcherFixtureErrorRate(t *testing.T) {
	matcher := syntheticMatcher()
	cases := 0
	errors := 0
	check := func(name string, frame *image.RGBA, wantStatus bool, health, ammo int, keys [3]bool) {
		t.Helper()
		cases++
		got := matcher.Recognize(frame)
		matches := got.HasStatusBar == wantStatus
		if health >= 0 {
			matches = matches && got.Health == health
		}
		if ammo >= 0 {
			matches = matches && got.Ammo == ammo
		}
		matches = matches && got.Keys == keys
		if !matches {
			errors++
			t.Errorf("%s: got %+v", name, got)
		}
	}
	for _, health := range []int{0, 7, 42, 100, 200} {
		check(fmt.Sprintf("health-%d", health), syntheticFrame(matcher, health, 50, [3]bool{}, false), true, health, -1, [3]bool{})
	}
	for _, ammo := range []int{0, 123} {
		check(fmt.Sprintf("ammo-%d", ammo), syntheticFrame(matcher, 100, ammo, [3]bool{}, false), true, -1, ammo, [3]bool{})
	}
	for slot := 0; slot < 3; slot++ {
		check(fmt.Sprintf("key-%d-empty", slot), syntheticFrame(matcher, 100, 50, [3]bool{}, false), true, -1, -1, [3]bool{})
		keys := [3]bool{}
		keys[slot] = true
		check(fmt.Sprintf("key-%d-present", slot), syntheticFrame(matcher, 100, 50, keys, false), true, -1, -1, keys)
	}
	check("menu-over-game", syntheticFrame(matcher, 100, 50, [3]bool{}, true), false, -1, -1, [3]bool{})
	check("intermission", image.NewRGBA(image.Rect(0, 0, frameWidth, frameHeight)), false, -1, -1, [3]bool{})
	check("title", image.NewRGBA(image.Rect(0, 0, frameWidth, frameHeight)), false, -1, -1, [3]bool{})
	rate := float64(errors) / float64(cases)
	t.Logf("synthetic matcher error_rate=%.4f cases=%d errors=%d", rate, cases, errors)
	if errors != 0 {
		t.Fatalf("error rate %.4f across %d cases", rate, cases)
	}
}

func TestPatchScoreRecognizesFlashedPaletteWithGammaShift(t *testing.T) {
	base := color.RGBA{R: 10, G: 20, B: 30, A: 255}
	flashed := color.RGBA{R: 220, G: 40, B: 10, A: 255}
	frameColor := color.RGBA{R: 223, G: 37, B: 12, A: 255}
	patch := Patch{pixels: image.NewRGBA(image.Rect(0, 0, 2, 2)), indices: image.NewGray(image.Rect(0, 0, 2, 2))}
	frame := image.NewRGBA(image.Rect(0, 0, 2, 2))
	basePalette := make(color.Palette, 256)
	flashPalette := make(color.Palette, 256)
	basePalette[7], flashPalette[7] = base, flashed
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			patch.pixels.SetRGBA(x, y, base)
			patch.indices.SetGray(x, y, color.Gray{Y: 7})
			frame.SetRGBA(x, y, frameColor)
		}
	}
	matcher := Matcher{palettes: []color.Palette{basePalette, flashPalette}}
	if got := matcher.patchScore(frame, patch, 0, 0); got != 1 {
		t.Fatalf("flash palette score = %.2f, want 1", got)
	}
}

func TestRealFrameFixtures(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	wadPath := os.Getenv("LOOM_DOOM_IWAD")
	if wadPath == "" {
		wadPath = filepath.Join(home, ".local/share/games/doom/doom1.wad")
	}
	wad, err := OpenWAD(wadPath)
	if err != nil {
		t.Skipf("real-frame fixtures require Doom IWAD: %v", err)
	}
	matcher, err := NewMatcher(wad)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		status bool
		health int
		ammo   int
	}{
		{name: "real-e1m1-h100-a50.png", status: true, health: 100, ammo: 50},
		{name: "real-title.png", status: false, health: -1, ammo: -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, err := os.Open(filepath.Join("testdata", tc.name))
			if err != nil {
				t.Fatal(err)
			}
			frame, _, err := image.Decode(file)
			closeErr := file.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
			rgba, ok := frame.(*image.RGBA)
			if !ok {
				rgba = frameToRGBA(frame)
			}
			statusScore := matcher.patchScore(rgba, matcher.statusbar, 0, barTop)
			got := matcher.Recognize(rgba)
			t.Logf("statusbar template score = %.3f; result=%+v", statusScore, got)
			if got.HasStatusBar != tc.status || got.Health != tc.health || got.Ammo != tc.ammo {
				t.Fatalf("Recognize() = %+v, want status=%t health=%d ammo=%d", got, tc.status, tc.health, tc.ammo)
			}
		})
	}
}

func frameToRGBA(source image.Image) *image.RGBA {
	bounds := source.Bounds()
	destination := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			destination.Set(x, y, source.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}
	return destination
}

func BenchmarkRecognizeFrame(b *testing.B) {
	home, err := os.UserHomeDir()
	if err != nil {
		b.Fatal(err)
	}
	wad, err := OpenWAD(filepath.Join(home, ".local/share/games/doom/doom1.wad"))
	if err != nil {
		b.Skipf("local Doom IWAD needed for benchmark: %v", err)
	}
	patches, err := wad.requiredPatches("STBAR", "STTPRCNT", "STTNUM0", "STTNUM1", "STTNUM2", "STTNUM3", "STTNUM4", "STTNUM5", "STTNUM6", "STTNUM7", "STTNUM8", "STTNUM9", "STKEYS0", "STKEYS1", "STKEYS2", "STKEYS3", "STKEYS4", "STKEYS5")
	if err != nil {
		b.Fatal(err)
	}
	matcher, err := NewMatcher(wad)
	if err != nil {
		b.Fatal(err)
	}
	frame := wad.composeStatusbar(patches, 100, 123, [3]bool{true, false, true})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		matcher.Recognize(frame)
	}
}
