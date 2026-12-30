package nativehud

import (
	"image/color"
	"testing"

	"ubunatic.com/loom-games/internal/spec"
)

func loadTestRenderer(t *testing.T) *Renderer {
	t.Helper()
	s, err := spec.LoadDoomNativeHUDSpec()
	if err != nil {
		t.Fatal(err)
	}
	rnd, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	return rnd
}

func makeScene(cols, rows int, fill Cell) [][]Cell {
	out := make([][]Cell, rows)
	for r := 0; r < rows; r++ {
		row := make([]Cell, cols)
		for c := 0; c < cols; c++ {
			row[c] = fill
		}
		out[r] = row
	}
	return out
}

func makeFace(h, w int, fill Cell) [][]Cell {
	out := make([][]Cell, h)
	for r := 0; r < h; r++ {
		row := make([]Cell, w)
		for c := 0; c < w; c++ {
			row[c] = fill
		}
		out[r] = row
	}
	return out
}

func TestCachedRendererMatchesStatelessAcrossStates(t *testing.T) {
	rnd := loadTestRenderer(t)
	cached := NewCached(rnd, 16)

	states := []State{
		{Health: 100, Armor: 0, Weapon: 1, Ammo: [4]int{50, 0, 0, 0}, MaxAmmo: [4]int{200, 50, 300, 50}, Weapons: 2, Keys: 0},
		{Health: 200, Armor: 200, Weapon: 5, Ammo: [4]int{400, 100, 600, 100}, MaxAmmo: [4]int{400, 100, 600, 100}, Weapons: 2 | 260 | 8 | 16 | 32 | 64, Keys: 7},
		{Health: 1, Armor: 0, Weapon: 1, Ammo: [4]int{0, 0, 0, 0}, MaxAmmo: [4]int{200, 50, 300, 50}, Weapons: 2 | 260, Keys: 0},
		{Health: 83, Armor: 12, Weapon: 0, Ammo: [4]int{16, 8, 0, 0}, MaxAmmo: [4]int{200, 50, 300, 50}, Weapons: 2 | 260, Keys: 4},
		{Health: 64, Armor: 35, Weapon: 2, Ammo: [4]int{108, 7, 0, 3}, MaxAmmo: [4]int{200, 50, 300, 50}, Weapons: 2 | 260 | 16, Keys: 1, Face: makeFace(5, 13, Cell{Glyph: 'F', FG: color.RGBA{200, 180, 160, 255}, BG: color.RGBA{20, 20, 20, 255}})},
	}

	for i, st := range states {
		want, err := rnd.Render(st)
		if err != nil {
			t.Fatal(err)
		}
		got, _, err := cached.Update(st)
		if err != nil {
			t.Fatal(err)
		}
		for r := 0; r < 9; r++ {
			for c := 0; c < 140; c++ {
				if got.Cells[r][c] != want.Cells[r][c] {
					t.Fatalf("state %d (%d,%d): got=%+v want=%+v", i, r, c, got.Cells[r][c], want.Cells[r][c])
				}
			}
		}
	}
}

func TestCachedRendererGranularRebuildsAndBoundedCache(t *testing.T) {
	rnd := loadTestRenderer(t)
	cached := NewCached(rnd, 2)

	base := State{
		Health: 100, Armor: 50, Weapon: 1,
		Ammo: [4]int{50, 10, 0, 0}, MaxAmmo: [4]int{200, 50, 300, 50},
		Weapons: 2 | 260, Keys: 1,
		Face: makeFace(5, 13, Cell{Glyph: 'A', FG: color.RGBA{255, 200, 150, 255}, BG: color.RGBA{20, 20, 20, 255}}),
	}
	if _, stats, err := cached.Update(base); err != nil {
		t.Fatal(err)
	} else if !stats.AnyHUDChanged() || !stats.FaceChanged {
		t.Fatalf("initial update should rebuild all: %+v", stats)
	}

	// Identical state -> zero rebuilds.
	if _, stats, err := cached.Update(base); err != nil {
		t.Fatal(err)
	} else if stats.AnyHUDChanged() || stats.FaceChanged {
		t.Fatalf("identical update rebuilt something: %+v", stats)
	}

	// Health-only change.
	sHP := base
	sHP.Health = 90
	if _, stats, err := cached.Update(sHP); err != nil {
		t.Fatal(err)
	} else if !stats.BigRebuilt[1] || stats.BigRebuilt[0] || stats.BigRebuilt[2] || stats.ArmsRebuilt || stats.TableRebuilt || stats.KeysRebuilt || stats.FaceChanged {
		t.Fatalf("health-only rebuild wrong: %+v", stats)
	}

	// Armor-only change.
	sArm := sHP
	sArm.Armor = 40
	if _, stats, err := cached.Update(sArm); err != nil {
		t.Fatal(err)
	} else if !stats.BigRebuilt[2] || stats.BigRebuilt[0] || stats.BigRebuilt[1] || stats.ArmsRebuilt || stats.TableRebuilt || stats.KeysRebuilt || stats.FaceChanged {
		t.Fatalf("armor-only rebuild wrong: %+v", stats)
	}

	// Weapon switch to fist blanks ready ammo only.
	sFist := sArm
	sFist.Weapon = 0
	if _, stats, err := cached.Update(sFist); err != nil {
		t.Fatal(err)
	} else if !stats.BigRebuilt[0] || stats.BigRebuilt[1] || stats.BigRebuilt[2] || stats.ArmsRebuilt || stats.TableRebuilt || stats.KeysRebuilt || stats.FaceChanged {
		t.Fatalf("weapon-only rebuild wrong: %+v", stats)
	}

	// Weapons ownership mask -> arms only.
	sWep := sFist
	sWep.Weapons |= 8
	if _, stats, err := cached.Update(sWep); err != nil {
		t.Fatal(err)
	} else if !stats.ArmsRebuilt || stats.BigRebuilt[0] || stats.BigRebuilt[1] || stats.BigRebuilt[2] || stats.TableRebuilt || stats.KeysRebuilt || stats.FaceChanged {
		t.Fatalf("arms-only rebuild wrong: %+v", stats)
	}

	// Keys mask -> keys only.
	sKey := sWep
	sKey.Keys |= 4
	if _, stats, err := cached.Update(sKey); err != nil {
		t.Fatal(err)
	} else if !stats.KeysRebuilt || stats.BigRebuilt[0] || stats.BigRebuilt[1] || stats.BigRebuilt[2] || stats.ArmsRebuilt || stats.TableRebuilt || stats.FaceChanged {
		t.Fatalf("keys-only rebuild wrong: %+v", stats)
	}

	// Non-selected ammo change -> table only.
	sAmmo := sKey
	sAmmo.Ammo[2] = 40
	if _, stats, err := cached.Update(sAmmo); err != nil {
		t.Fatal(err)
	} else if !stats.TableRebuilt || stats.BigRebuilt[0] || stats.BigRebuilt[1] || stats.BigRebuilt[2] || stats.ArmsRebuilt || stats.KeysRebuilt || stats.FaceChanged {
		t.Fatalf("table-only rebuild wrong: %+v", stats)
	}

	// Face-only change.
	sFace := sAmmo
	sFace.Face = makeFace(5, 13, Cell{Glyph: 'B', FG: color.RGBA{255, 100, 100, 255}, BG: color.RGBA{20, 20, 20, 255}})
	if _, stats, err := cached.Update(sFace); err != nil {
		t.Fatal(err)
	} else if !stats.FaceChanged || stats.AnyHUDChanged() {
		t.Fatalf("face-only rebuild wrong: %+v", stats)
	}

	// Bounded cache capacity = 2: verify eviction keeps len <= 2.
	if len(cached.digitCache) > 2 {
		t.Fatalf("digit cache exceeded cap: got %d, want <= 2", len(cached.digitCache))
	}
	// Cache hit test with larger cap.
	c2 := NewCached(rnd, 8)
	_, _, _ = c2.Update(base)
	s90 := base
	s90.Health = 90
	_, _, _ = c2.Update(s90)
	_, statsHit, _ := c2.Update(base)
	if !statsHit.BigCacheHit[1] || statsHit.BigRebuilt[1] {
		t.Fatalf("expected health cache hit on return to 100: %+v", statsHit)
	}
}

func TestCompositorSpansAndFallback(t *testing.T) {
	rnd := loadTestRenderer(t)
	cached := NewCached(rnd, 16)
	const cols, rows = 194, 50

	cp := NewCompositor(cols, rows)
	if !cp.Place(rnd, true) {
		t.Fatalf("expected 140x9 HUD to fit inside %dx%d", cols, rows)
	}

	st := State{
		Health: 100, Armor: 0, Weapon: 1,
		Ammo: [4]int{50, 0, 0, 0}, MaxAmmo: [4]int{200, 50, 300, 50},
		Weapons: 2, Keys: 0,
		Face: makeFace(5, 13, Cell{Glyph: 'O', FG: color.RGBA{220, 190, 160, 255}, BG: color.RGBA{20, 20, 20, 255}}),
	}
	hud, _, err := cached.Update(st)
	if err != nil {
		t.Fatal(err)
	}
	scene := makeScene(cols, rows, Cell{Glyph: '.', FG: color.RGBA{90, 90, 90, 255}, BG: color.RGBA{10, 10, 10, 255}})

	// Frame 1: full redraw.
	spans1, fs1 := cp.Compose(scene, &hud)
	if !fs1.FullRedraw || fs1.Spans == 0 {
		t.Fatalf("expected full redraw on first frame: %+v", fs1)
	}
	if len(EncodeSpans(spans1)) == 0 {
		t.Fatalf("expected encoded bytes for full redraw")
	}

	// Frame 2: identical -> zero spans, zero bytes.
	spans2, fs2 := cp.Compose(scene, &hud)
	if fs2.Spans != 0 || len(EncodeSpans(spans2)) != 0 {
		t.Fatalf("expected 0 spans for identical frame: %+v", fs2)
	}

	// Frame 3: scenery-only move on BOTH left and right strips of HUD rows.
	hudY := rows - 9
	for r := hudY; r < rows; r++ {
		scene[r][2] = Cell{Glyph: '*', FG: color.RGBA{200, 200, 200, 255}, BG: color.RGBA{30, 30, 30, 255}}
		scene[r][cols-3] = Cell{Glyph: '*', FG: color.RGBA{200, 200, 200, 255}, BG: color.RGBA{30, 30, 30, 255}}
	}
	spans3, fs3 := cp.Compose(scene, &hud)
	if fs3.HUDCells != 0 || fs3.FaceCells != 0 || fs3.SceneCells != 18 {
		t.Fatalf("scenery-only frame touched HUD/face: %+v", fs3)
	}
	sceneBytes := len(EncodeSpans(spans3))
	t.Logf("moving both side strips at %dx%d: %d spans, %d scene cells, %d bytes", cols, rows, fs3.Spans, fs3.SceneCells, sceneBytes)

	// Frame 4: face-only change -> zero scene cells, zero HUD cells.
	st.Face = makeFace(5, 13, Cell{Glyph: '!', FG: color.RGBA{255, 0, 0, 255}, BG: color.RGBA{20, 20, 20, 255}})
	hud, rs4, err := cached.Update(st)
	if err != nil {
		t.Fatal(err)
	}
	if !rs4.FaceChanged || rs4.AnyHUDChanged() {
		t.Fatalf("expected face-only rebuild: %+v", rs4)
	}
	spans4, fs4 := cp.Compose(scene, &hud)
	if fs4.SceneCells != 0 || fs4.HUDCells != 0 || fs4.FaceCells != 65 {
		t.Fatalf("face-only frame touched scene/HUD: %+v", fs4)
	}
	t.Logf("face-only update: %d spans, %d face cells, %d bytes", fs4.Spans, fs4.FaceCells, len(EncodeSpans(spans4)))

	// Frame 5: disable HUD (fallback) -> full redraw restores underlying scene.
	cp.Place(rnd, false)
	_, fs5 := cp.Compose(scene, nil)
	if !fs5.FullRedraw || fs5.HUDCells != 0 || fs5.FaceCells != 0 {
		t.Fatalf("fallback transition should restore scene: %+v", fs5)
	}

	// Frame 6: too-small viewport -> Place returns false.
	cp.Resize(120, 30)
	if cp.Place(rnd, true) {
		t.Fatalf("expected 140x9 HUD not to fit in 120x30")
	}
}
