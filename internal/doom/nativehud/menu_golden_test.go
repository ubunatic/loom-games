package nativehud

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Synthetic sprites and scene keep the golden test independent of any WAD or
// engine checkout. The cross-repo preview test separately checks real assets.
func menuFixturePatch(w, h int, seed byte) *image.RGBA {
	p := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p.SetRGBA(x, y, color.RGBA{R: seed + byte(x%16), G: byte(y % 7 * 9), B: byte((x + y) % 8 * 10), A: 255})
		}
	}
	return p
}

func TestNativeMenuGoldens(t *testing.T) {
	f := loadTestFontRenderer(t)
	cursor := menuFixturePatch(20, 19, 45)
	tiles := [3]*image.RGBA{menuFixturePatch(8, 14, 30), menuFixturePatch(8, 14, 42), menuFixturePatch(8, 14, 51)}
	items := func(names ...string) []MenuItem {
		var r []MenuItem
		for _, s := range names {
			r = append(r, MenuItem{Label: s})
		}
		return r
	}
	episode := Menu{Page: "episode", Titles: []string{"Which Episode"}, Selected: 0, Cursor: cursor, Items: items("Knee-Deep in the Dead", "The Shores of Hell", "Inferno", "Thy Flesh Consumed")}
	load := Menu{Page: "load", Titles: []string{"Load game"}, SlotTiles: tiles, Cursor: cursor, Selected: 1, Items: items("HANGAR START", "EMPTY SLOT", "TOXIC REFINERY", "EMPTY SLOT", "EMPTY SLOT", "EMPTY SLOT")}
	save := load
	save.Page = "save"
	save.Titles = []string{"Save game"}
	save.Items = items("HANGAR START", "TOXIC 2, A-B.", "EMPTY SLOT", "EMPTY SLOT", "EMPTY SLOT", "EMPTY SLOT")
	save.Items[1].Cursor = true
	save.Items[1].Editing = true
	idleSave := load
	idleSave.Page, idleSave.Titles = "save", []string{"Save game"}
	var hashes strings.Builder
	for _, tc := range []struct {
		name string
		w, h int
		m    Menu
		msg  string
	}{
		{"main", 240, 156, Menu{Page: "main", Logo: menuFixturePatch(123, 60, 40), Cursor: cursor, Items: items("New Game", "Options", "Load Game", "Save Game", "Read This!", "Quit Game")}, ""},
		{"episode", 264, 126, episode, ""},
		{"episode-narrow", 160, 144, episode, ""},
		{"skill", 264, 144, Menu{Page: "skill", Titles: []string{"New Game", "Choose Skill Level"}, Cursor: cursor, Selected: 2, Items: items("I'm Too Young To Die", "Hey, Not Too Rough", "Hurt Me Plenty", "Ultra-Violence", "Nightmare!")}, ""},
		{"options", 264, 132, Menu{Page: "options", Titles: []string{"OPTIONS"}, Cursor: cursor, Selected: 3, Items: []MenuItem{{Label: "End Game"}, {Label: "Messages:", Toggle: "ON"}, {Label: "Fullscreen:", Toggle: "OFF"}, {Label: "Mouse Sensitivity", Value: 5, Max: 9}, {Label: "Sound Volume"}}}, ""},
		{"sound", 264, 108, Menu{Page: "sound", Titles: []string{"Sound Volume"}, Cursor: cursor, Items: []MenuItem{{Label: "Sfx Volume", Value: 12, Max: 15}, {Label: "Music Volume", Value: 10, Max: 15}}}, ""},
		{"prompt", 264, 132, Menu{Page: "prompt", Prompt: "Are you sure you want to\nquit this great game?\n\npress y to quit."}, ""},
		{"load", 264, 150, load, ""},
		{"save", 264, 150, idleSave, ""},
		{"load-narrow", 160, 150, load, ""},
		{"save-edit", 264, 150, save, ""},
		{"save-narrow-short", 160, 96, save, ""},
		{"hud-message", 280, 150, Menu{}, "Picked up a medikit."},
		{"automap", 320, 198, Menu{AutomapTitle: "E1M1: Hangar"}, ""},
		{"finale", 264, 150, Menu{Finale: "The mission is over.\nThe air", FinaleStory: "The mission is over.\nThe air is quiet, for now."}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			titleMode := MenuTextTitle
			if tc.m.Page == "options" {
				titleMode = MenuTextBig
			}
			check := func(s string, mode MenuTextMode) {
				for _, r := range s {
					if !f.HasMenuGlyph(r, mode) {
						t.Errorf("missing glyph %q in %q", r, s)
					}
				}
			}
			for _, title := range tc.m.Titles {
				check(title, titleMode)
			}
			if tc.m.Page != "save" && tc.m.Page != "load" {
				for _, it := range tc.m.Items {
					check(it.Label, MenuTextTitle)
					check(it.Toggle, MenuTextTitle)
				}
			}
			scene := menuFixturePatch(tc.w, tc.h, 19)
			o := NewOverlay(scene.Bounds(), 2, 3)
			if tc.msg != "" {
				f.DrawMessage(o, tc.msg)
			}
			f.DrawSceneText(o, &tc.m)
			f.DrawPage(o, &tc.m)
			spans := o.Compose(scene)
			if len(spans) == 0 {
				t.Fatal("no overlay")
			}
			fmt.Fprintf(&hashes, "%x  %s\n", sha256.Sum256([]byte(EncodeSpans(spans))), tc.name)
		})
	}
	path := filepath.Join("testdata", "native-menu.sha256")
	if os.Getenv("LOOM_UPDATE_MENU_GOLDENS") == "1" {
		if err := os.WriteFile(path, []byte(hashes.String()), 0644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != hashes.String() {
		t.Fatalf("native overlay goldens changed:\nwant:\n%s\ngot:\n%s", want, hashes.String())
	}
}
