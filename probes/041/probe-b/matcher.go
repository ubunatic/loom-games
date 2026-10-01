package probeb

import (
	"fmt"
	"image"
)

const (
	barThreshold   = 0.82
	patchThreshold = 0.92
	menuThreshold  = 0.97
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
}

func NewMatcher(wad *WAD) (*Matcher, error) {
	matcher := &Matcher{}
	var err error
	if matcher.statusbar, err = wad.patch("STBAR"); err != nil {
		return nil, err
	}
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

func (matcher *Matcher) Recognize(frame *image.RGBA) Result {
	result := Result{Health: -1, Ammo: -1}
	if frame == nil || frame.Bounds().Dx() != frameWidth || frame.Bounds().Dy() != frameHeight {
		result.Reason = "frame is not 320x200"
		return result
	}
	if patchScore(frame, matcher.menu, 94, 2) >= menuThreshold {
		result.Reason = "menu overlay detected"
		return result
	}
	if patchScore(frame, matcher.statusbar, 0, barTop) < barThreshold {
		result.Reason = "no status bar"
		return result
	}
	result.HasStatusBar = true
	result.Health = matcher.readNumber(frame, 90, 171)
	result.Ammo = matcher.readNumber(frame, 44, 171)
	for slot := range result.Keys {
		for key := range matcher.keys {
			if patchScore(frame, matcher.keys[key], 239, 171+slot*10) >= patchThreshold {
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
			score := patchScore(frame, patch, x-14*(3-slot), y)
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
	if patch.pixels == nil {
		return 0
	}
	x -= patch.leftOffset
	y -= patch.topOffset
	matched, total := 0, 0
	bounds := patch.pixels.Bounds()
	for py := bounds.Min.Y; py < bounds.Max.Y; py++ {
		for px := bounds.Min.X; px < bounds.Max.X; px++ {
			template := patch.pixels.RGBAAt(px, py)
			if template.A == 0 {
				continue
			}
			total++
			fx, fy := x+px, y+py
			if image.Pt(fx, fy).In(frame.Bounds()) && frame.RGBAAt(fx, fy) == template {
				matched++
			}
		}
	}
	if total == 0 {
		return 0
	}
	return float64(matched) / float64(total)
}
