package probeb

import (
	"fmt"
	"image"
	"image/color"
)

const (
	barThreshold   = 0.82
	patchThreshold = 0.92
	menuThreshold  = 0.97
	rgbTolerance   = 8 // accommodates the captured fixture's gamma-adjusted RGB values
)

type Result struct {
	HasStatusBar bool
	Reason       string
	Health       int
	Ammo         int
	Keys         [3]bool
}

type Matcher struct {
	statusbar Patch
	menu      Patch
	digits    [10]Patch
	keys      [6]Patch
	palettes  []color.Palette
}

func NewMatcher(wad *WAD) (*Matcher, error) {
	matcher := &Matcher{palettes: wad.palettes}
	var err error
	if matcher.statusbar, err = wad.patch("STBAR"); err != nil {
		return nil, err
	}
	maskStatusbarOverlays(&matcher.statusbar)
	if matcher.menu, err = wad.patch("M_DOOM"); err != nil {
		return nil, err
	}
	if matcher.digits[0], err = wad.patch("STTNUM0"); err != nil {
		return nil, err
	}
	for digit := 1; digit < len(matcher.digits); digit++ {
		if matcher.digits[digit], err = wad.patch(fmt.Sprintf("STTNUM%d", digit)); err != nil {
			return nil, err
		}
	}
	for key := range matcher.keys {
		if matcher.keys[key], err = wad.patch(fmt.Sprintf("STKEYS%d", key)); err != nil {
			return nil, err
		}
	}
	return matcher, nil
}

// maskStatusbarOverlays excludes fields Chocolate Doom redraws over STBAR.
// Numbers, the animated face, arms, armor, keys, and ammo table vary during play.
func maskStatusbarOverlays(patch *Patch) {
	for _, rect := range []image.Rectangle{
		image.Rect(0, 0, 113, 18),   // ammo and health digits / percent
		image.Rect(107, 0, 144, 20), // arms panel
		image.Rect(143, 0, 178, 32), // animated face
		image.Rect(200, 0, 239, 19), // armor digits / percent
		image.Rect(238, 3, 256, 32), // three key slots
		image.Rect(285, 0, 320, 20), // ammo table
	} {
		for y := rect.Min.Y; y < rect.Max.Y && y < patch.pixels.Bounds().Dy(); y++ {
			for x := rect.Min.X; x < rect.Max.X && x < patch.pixels.Bounds().Dx(); x++ {
				patch.pixels.SetRGBA(x, y, color.RGBA{})
			}
		}
	}
}

func (matcher *Matcher) Recognize(frame *image.RGBA) Result {
	result := Result{Health: -1, Ammo: -1}
	if frame == nil || frame.Bounds().Dx() != frameWidth || frame.Bounds().Dy() != frameHeight {
		result.Reason = "frame is not 320x200"
		return result
	}
	if matcher.patchScore(frame, matcher.menu, 94, 2) >= menuThreshold {
		result.Reason = "menu overlay detected"
		return result
	}
	if matcher.patchScore(frame, matcher.statusbar, 0, barTop) < barThreshold {
		result.Reason = "no status bar"
		return result
	}
	result.HasStatusBar = true
	result.Health = matcher.readNumber(frame, 90, 171)
	result.Ammo = matcher.readNumber(frame, 44, 171)
	for slot := range result.Keys {
		for key := range matcher.keys {
			if matcher.patchScore(frame, matcher.keys[key], 239, 171+slot*10) >= patchThreshold {
				result.Keys[slot] = true
				break
			}
		}
	}
	return result
}

func (matcher *Matcher) readNumber(frame *image.RGBA, x, y int) int {
	value := 0
	seen := false
	for slot := 0; slot < 3; slot++ {
		bestScore := 0.0
		bestDigit := -1
		for digit, patch := range matcher.digits {
			score := matcher.patchScore(frame, patch, x-14*(3-slot), y)
			if score > bestScore {
				bestScore, bestDigit = score, digit
			}
		}
		if bestScore < patchThreshold {
			if seen {
				return -1
			}
			continue
		}
		seen = true
		value = value*10 + bestDigit
	}
	if !seen {
		return -1
	}
	return value
}

func patchScore(frame *image.RGBA, patch Patch, x, y int) float64 {
	return palettePatchScore(frame, patch, x, y, nil)
}

func (matcher *Matcher) patchScore(frame *image.RGBA, patch Patch, x, y int) float64 {
	return palettePatchScore(frame, patch, x, y, matcher.palettes)
}

func palettePatchScore(frame *image.RGBA, patch Patch, x, y int, palettes []color.Palette) float64 {
	if patch.pixels == nil {
		return 0
	}
	x -= patch.leftOffset
	y -= patch.topOffset
	total := 0
	matched := make([]int, len(palettes))
	plainMatched := 0
	bounds := patch.pixels.Bounds()
	for py := bounds.Min.Y; py < bounds.Max.Y; py++ {
		for px := bounds.Min.X; px < bounds.Max.X; px++ {
			template := patch.pixels.RGBAAt(px, py)
			if template.A == 0 {
				continue
			}
			total++
			fx, fy := x+px, y+py
			if !image.Pt(fx, fy).In(frame.Bounds()) {
				continue
			}
			pixel := frame.RGBAAt(fx, fy)
			if pixel == template {
				plainMatched++
			}
			if patch.indices == nil {
				continue
			}
			index := int(patch.indices.GrayAt(px, py).Y)
			for paletteIndex, palette := range palettes {
				if index < len(palette) && rgbWithinTolerance(pixel, palette[index].(color.RGBA), rgbTolerance) {
					matched[paletteIndex]++
				}
			}
		}
	}
	if total == 0 {
		return 0
	}
	best := plainMatched
	for _, count := range matched {
		if count > best {
			best = count
		}
	}
	return float64(best) / float64(total)
}

func rgbWithinTolerance(a, b color.RGBA, tolerance uint8) bool {
	return channelDistance(a.R, b.R) <= tolerance &&
		channelDistance(a.G, b.G) <= tolerance &&
		channelDistance(a.B, b.B) <= tolerance
}

func channelDistance(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}
