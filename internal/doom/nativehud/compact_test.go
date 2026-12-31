package nativehud

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// Match exact stroke coordinates and colors, not just extents or presence of red.
func containsTextMask(o, want *Overlay) bool {
	read := func(src *Overlay) map[image.Point]color.RGBA {
		m := map[image.Point]color.RGBA{}
		for p, c := range src.cells {
			for i, rgb := range c.pixels {
				bit := 1 << i
				if c.mask&bit != 0 && c.sprite&bit == 0 {
					m[image.Pt(p.X*src.cw+i%src.cw, p.Y*src.ch+i/src.cw)] = rgb
				}
			}
		}
		return m
	}
	points := read(want)
	var anchor image.Point
	for p := range points {
		anchor = p
		break
	}
	got := read(o)
	for p, c := range got {
		if c != points[anchor] {
			continue
		}
		delta := p.Sub(anchor)
		ok := true
		for q, v := range points {
			if got[q.Add(delta)] != v {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

func TestCompactPagesKeepGlyphsAtOneToOne(t *testing.T) {
	f := loadTestFontRenderer(t)
	cursor := menuFixturePatch(20, 19, 45)
	tiles := [3]*image.RGBA{menuFixturePatch(8, 14, 30), menuFixturePatch(8, 14, 42), menuFixturePatch(8, 14, 51)}
	for _, tc := range []struct {
		page, title, label, witness string
		items                       []string
		slider, raw                 bool
	}{
		{page: "main", label: "Quit Game", witness: "Quit Game", items: []string{"New Game", "Options", "Load Game", "Save Game", "Read This!"}},
		{page: "episode", title: "Which Episode", label: "The Shores of Hell", witness: "The Shores", items: []string{"Knee-Deep in the Dead"}},
		{page: "skill", title: "Choose Skill Level", label: "Nightmare!", witness: "Nightmare!", items: []string{"I'm Too Young To Die", "Hey, Not Too Rough", "Ultra-Violence"}},
		{page: "options", title: "OPTIONS", label: "Mouse Sensitivity", witness: "Mouse", items: []string{"End Game", "Messages:", "Fullscreen:"}, slider: true},
		{page: "sound", title: "Sound Volume", label: "Music Volume", witness: "Music Volume", items: []string{"Sfx Volume"}, slider: true},
		{page: "load", title: "Load game", label: "EMPTY SLOT", witness: "EMPTY SLOT", items: []string{"HANGAR START", "EMPTY SLOT", "TOXIC REFINERY", "EMPTY SLOT", "EMPTY SLOT"}, raw: true},
		{page: "save", title: "Save game", label: "LAST SLOT.", witness: "LAST SLOT.", items: []string{"HANGAR START", "EMPTY SLOT", "TOXIC REFINERY", "EMPTY SLOT", "EMPTY SLOT"}, raw: true},
		{page: "prompt", witness: "press y to quit.", raw: true},
	} {
		t.Run(tc.page, func(t *testing.T) {
			m := Menu{Page: tc.page, Cursor: cursor, SlotTiles: tiles, Logo: menuFixturePatch(123, 60, 40), Selected: len(tc.items)}
			if tc.title != "" {
				m.Titles = []string{tc.title}
			}
			for _, s := range append(tc.items, tc.label) {
				m.Items = append(m.Items, MenuItem{Label: s})
			}
			if tc.slider {
				m.Items[m.Selected].Value, m.Items[m.Selected].Max = 5, 9
			}
			if tc.page == "prompt" {
				m.Prompt = "Are you sure you want to\nquit this great game?\n\npress y to quit."
			}
			if tc.page == "save" {
				m.Items[m.Selected].Editing, m.Items[m.Selected].Cursor = true, true
			}
			// The always-visible status line leaves 23 (or 31) overlay rows.
			for _, rows := range []int{23, 31} {
				o := NewOverlay(image.Rect(0, 0, 160, rows*3), 2, 3)
				f.DrawPage(o, &m)
				want := NewOverlay(image.Rect(0, 0, 160, 30), 2, 3)
				if tc.raw {
					f.DrawSTCFN(want, 0, 0, tc.witness)
				} else {
					f.DrawMenu(want, 0, 0, tc.witness, MenuTextTitle, true)
				}
				if !containsTextMask(o, want) {
					t.Fatalf("selected text %q missing at 1:1 in %d overlay rows", tc.witness, rows)
				}
			}
		})
	}
}

func TestStoryScrollKeepsNewestLineAtOneToOne(t *testing.T) {
	f := loadTestFontRenderer(t)
	text := strings.Repeat("The guardians of the anomaly lie broken at your feet.\n\n", 12) + "You reload."
	for _, bounds := range []image.Rectangle{image.Rect(0, 0, 264, 150), image.Rect(0, 0, 160, 69)} {
		for _, finale := range []bool{false, true} {
			o := NewOverlay(bounds, 2, 3)
			if finale {
				f.DrawSceneText(o, &Menu{Finale: text, FinaleStory: text})
			} else {
				f.DrawMessage(o, text)
			}
			want := NewOverlay(image.Rect(0, 0, 120, 12), 2, 3)
			f.DrawSTCFN(want, 0, 0, "You reload.")
			if !containsTextMask(o, want) {
				t.Errorf("missing newest line in %s finale=%t", bounds, finale)
			}
		}
	}
}
