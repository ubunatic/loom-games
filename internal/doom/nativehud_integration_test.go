package doom

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestNativeHUDEligibilityAndFallbacks(t *testing.T) {
	nh, err := newNativeHUDRenderer()
	if err != nil {
		t.Fatal(err)
	}
	baseFrame := Frame{
		Width:  320,
		Height: 200,
		Pixels: make([]byte, 320*200*4),
		Stats: GameStats{
			Known:    true,
			Playing:  true,
			FullView: true,
			Health:   100,
			Weapon:   1,
			Ammo:     [4]int{50, 0, 0, 0},
			MaxAmmo:  [4]int{200, 50, 300, 50},
			Weapons:  2,
		},
	}
	v := viewport{width: 320, height: 150, cols: 160, rows: 50, left: 17, top: 0}
	baseState := renderState{mode: RenderSix, color: ColorTrueColor, nativeHUD: nh}

	if !baseState.nativeHUDEligible(baseFrame, v) {
		t.Fatalf("expected eligible for sextant truecolor full-view playing frame at 160x50")
	}

	cases := []struct {
		name  string
		state renderState
		frame Frame
		vp    viewport
	}{
		{"nil renderer", renderState{mode: RenderSix, color: ColorTrueColor}, baseFrame, v},
		{"half mode", renderState{mode: RenderHalf, color: ColorTrueColor, nativeHUD: nh}, baseFrame, v},
		{"quad mode", renderState{mode: RenderQuad, color: ColorTrueColor, nativeHUD: nh}, baseFrame, v},
		{"gray palette", renderState{mode: RenderSix, color: ColorGray16, nativeHUD: nh}, baseFrame, v},
		{"mono palette", renderState{mode: RenderSix, color: ColorMono, nativeHUD: nh}, baseFrame, v},
		{"too narrow", baseState, baseFrame, viewport{cols: 120, rows: 50}},
		{"too short", baseState, baseFrame, viewport{cols: 160, rows: 8}},
		{"unknown stats", baseState, func() Frame { f := baseFrame; f.Stats.Known = false; return f }(), v},
		{"not playing", baseState, func() Frame { f := baseFrame; f.Stats.Playing = false; return f }(), v},
		{"menu open", baseState, func() Frame { f := baseFrame; f.Stats.Menu = true; return f }(), v},
		{"automap open", baseState, func() Frame { f := baseFrame; f.Stats.Automap = true; return f }(), v},
		{"bar-bearing frame", baseState, func() Frame { f := baseFrame; f.Stats.FullView = false; return f }(), v},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.state.nativeHUDEligible(tc.frame, tc.vp) {
				t.Fatalf("expected fallback (not eligible) for %s", tc.name)
			}
		})
	}
}

func TestNativeHUDPreservesSidesAndConvertsFace(t *testing.T) {
	nh, err := newNativeHUDRenderer()
	if err != nil {
		t.Fatal(err)
	}
	// Construct a solid cyan 320x200 frame and a red 32x32 face patch.
	pix := make([]byte, 320*200*4)
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+1], pix[i+2], pix[i+3] = 0, 180, 200, 255
	}
	face := make([]byte, FaceWidth*FaceHeight*4)
	for i := 0; i < len(face); i += 4 {
		face[i], face[i+1], face[i+2], face[i+3] = 220, 60, 40, 255
	}
	cells := facePixelsToCells(face, color.RGBA{R: 20, G: 20, B: 20, A: 255})
	if len(cells) != 5 || len(cells[0]) != 13 {
		t.Fatalf("face grid = %dx%d, want 5x13", len(cells), len(cells[0]))
	}

	frame := Frame{
		Width: 320, Height: 200, Pixels: pix, FacePixels: face,
		Stats: GameStats{
			Known: true, Playing: true, FullView: true, HasFace: true,
			Health: 100, Armor: 0, Weapon: 1,
			Ammo: [4]int{50, 0, 0, 0}, MaxAmmo: [4]int{200, 50, 300, 50},
			Weapons: 2,
		},
	}
	s := renderState{mode: RenderSix, color: ColorTrueColor, nativeHUD: nh, stats: frame.Stats}
	gameRows := 67
	height := gameRows + s.statusHeight(194, gameRows+2)
	v := s.viewport(320, 200, 194, height-s.statusHeight(194, height))
	if v.cols < 140 || v.rows < 9 {
		t.Fatalf("expected viewport >= 140x9, got %dx%d", v.cols, v.rows)
	}
	rows := s.frameRows(frame, 194, height, 35, time.Now())
	if len(rows) < v.rows {
		t.Fatalf("expected >= %d rows, got %d", v.rows, len(rows))
	}
	// Bottom game row should contain the cyan scenery outside the HUD AND HUD styling inside.
	bottom := rows[v.top+v.rows-1]
	if !strings.Contains(bottom, "0;180;200") {
		t.Fatalf("live cyan scenery missing beside native HUD on bottom row (v=%+v, len=%d, bottom=%q)", v, len(rows), bottom)
	}
	if !strings.Contains(bottom, "\x1b[") || strings.Count(bottom, "0;180;200") < 2 {
		t.Fatalf("expected native HUD spliced between left and right cyan scenery on bottom row")
	}
	// Face interior sits inside HUD rows 2..6 (within the bottom 9 game rows).
	foundFace := false
	for hr := 0; hr < 9; hr++ {
		if strings.Contains(rows[v.top+v.rows-9+hr], "220;60;40") {
			foundFace = true
			break
		}
	}
	if !foundFace {
		t.Fatalf("live face color missing inside native HUD face panel (rows=%d, v=%dx%d)", len(rows), v.cols, v.rows)
	}
}

func TestParseOverlayAndApplyNativeFonts(t *testing.T) {
	nf, err := newNativeFontRenderer()
	if err != nil {
		t.Fatalf("newNativeFontRenderer: %v", err)
	}
	raw := make([]byte, shmOverlaySize)
	msg := "Picked up a medikit."
	raw[0] = byte(len(msg))
	copy(raw[8:8+len(msg)], msg)
	raw[1] = 1
	raw[2] = 2
	raw[3] = 1
	raw[4], raw[5] = 97, 0
	raw[6], raw[7] = 64, 0
	copy(raw[88:], "New Game\nOptions")

	ov := parseOverlay(raw)
	if ov.Message != msg || ov.MenuItem != 1 || ov.MenuSkull != 1 || ov.MenuX != 97 || ov.MenuY != 64 || len(ov.MenuLabels) != 2 {
		t.Fatalf("unexpected parseOverlay: %+v", ov)
	}

	pix := make([]byte, 320*200*4)
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+1], pix[i+2], pix[i+3] = 30, 30, 30, 255
	}
	frame := Frame{
		Width: 320, Height: 200, Pixels: pix,
		Stats:   GameStats{Known: true, FullView: true, HasOverlay: true},
		Overlay: ov,
	}
	s := renderState{nativeFonts: nf, mode: RenderSix}
	v := fitViewport(320, 200, 160, 67, RenderSix)
	var scene *image.RGBA
	orig := renderRowsWithScene(frame, 160, 67, s.mode, v, s.color, &scene)
	canvas := s.applyNativeOverlays(slices.Clone(orig), scene, frame, v)
	if slices.Equal(orig[v.top:v.top+4], canvas[v.top:v.top+4]) {
		t.Fatal("HUD message missing from the centered viewport")
	}
	menuRow := v.top + ov.MenuY*v.height/frame.Height/3
	if slices.Equal(orig[menuRow:menuRow+8], canvas[menuRow:menuRow+8]) {
		t.Fatal("legacy labels missing from the centered viewport")
	}
	if canvas[v.top+5] != orig[v.top+5] {
		t.Fatal("untouched row changed")
	}
	for i := 0; i < len(pix); i += 4 {
		if pix[i] != 30 || pix[i+1] != 30 || pix[i+2] != 30 || pix[i+3] != 255 {
			t.Fatal("overlay mutated frame pixels")
		}
	}
}
