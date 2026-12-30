package nativehud

import (
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"ubunatic.com/loom-games/internal/spec"
)

var sgrRe = regexp.MustCompile(`\x1b\[([0-9;]*)m|([^\x1b])`)

func parseANSIStates(t *testing.T, path string) map[string][][]Cell {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines)%10 != 0 {
		t.Fatalf("expected multiple of 10 lines in %s, got %d", path, len(lines))
	}
	out := make(map[string][][]Cell, len(lines)/10)
	for i := 0; i < len(lines); i += 10 {
		name := lines[i]
		grid := make([][]Cell, 9)
		for r := 0; r < 9; r++ {
			var fg, bg color.RGBA
			bold := false
			var row []Cell
			for _, m := range sgrRe.FindAllStringSubmatch(lines[i+1+r], -1) {
				if m[2] != "" {
					runes := []rune(m[2])
					row = append(row, Cell{Glyph: runes[0], FG: fg, BG: bg, Bold: bold})
					continue
				}
				parts := strings.Split(m[1], ";")
				nums := make([]int, len(parts))
				for k, p := range parts {
					if p != "" {
						nums[k], _ = strconv.Atoi(p)
					}
				}
				for k := 0; k < len(nums); k++ {
					switch nums[k] {
					case 0:
						fg, bg, bold = color.RGBA{}, color.RGBA{}, false
					case 1:
						bold = true
					case 22:
						bold = false
					case 38:
						if k+4 < len(nums) && nums[k+1] == 2 {
							fg = color.RGBA{R: uint8(nums[k+2]), G: uint8(nums[k+3]), B: uint8(nums[k+4]), A: 255}
							k += 4
						}
					case 48:
						if k+4 < len(nums) && nums[k+1] == 2 {
							bg = color.RGBA{R: uint8(nums[k+2]), G: uint8(nums[k+3]), B: uint8(nums[k+4]), A: 255}
							k += 4
						}
					}
				}
			}
			if len(row) != 140 {
				t.Fatalf("state %q row %d: got %d cols, want 140", name, r, len(row))
			}
			grid[r] = row
		}
		out[name] = grid
	}
	return out
}

func TestFiveStatesMatchApprovedSheet(t *testing.T) {
	s, err := spec.LoadDoomNativeHUDSpec()
	if err != nil {
		t.Fatal(err)
	}
	rnd, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	goldens := parseANSIStates(t, filepath.Join("..", "..", "..", "docs", "design", "loom-doom-native-hud-v21-states.ansi"))

	// Face panel x starts at 128px (col 64). The placeholder silhouette in
	// v21-states.ansi occupies cols 65..78, rows 1..8. Compare row 0 and the
	// outer border columns 64 and 79 exactly.
	faceX0 := 64
	inFace := func(r, c int) bool {
		return c >= faceX0+1 && c < faceX0+15 && r >= 1 && r <= 8
	}

	cases := []struct {
		name  string
		state State
	}{
		{
			name: "Fresh game",
			state: State{
				Health: 100, Armor: 0, Weapon: 1,
				Ammo: [4]int{50, 0, 0, 0}, MaxAmmo: [4]int{200, 50, 300, 50},
				Weapons: 2, Keys: 0,
			},
		},
		{
			name: "Full backpack",
			state: State{
				Health: 200, Armor: 200, Weapon: 5,
				Ammo: [4]int{400, 100, 600, 100}, MaxAmmo: [4]int{400, 100, 600, 100},
				Weapons: 2 | 260 | 8 | 16 | 32 | 64, Keys: 1 | 2 | 4,
			},
		},
		{
			name: "Near death",
			state: State{
				Health: 1, Armor: 0, Weapon: 1,
				Ammo: [4]int{0, 0, 0, 0}, MaxAmmo: [4]int{200, 50, 300, 50},
				Weapons: 2 | 260, Keys: 0,
			},
		},
		{
			name: "Fists",
			state: State{
				Health: 83, Armor: 12, Weapon: 0,
				Ammo: [4]int{16, 8, 0, 0}, MaxAmmo: [4]int{200, 50, 300, 50},
				Weapons: 2 | 260, Keys: 4,
			},
		},
		{
			name: "Partial inventory",
			state: State{
				Health: 64, Armor: 35, Weapon: 2,
				Ammo: [4]int{108, 7, 0, 3}, MaxAmmo: [4]int{200, 50, 300, 50},
				Weapons: 2 | 260 | 16, Keys: 1,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want, ok := goldens[tc.name]
			if !ok {
				t.Fatalf("missing golden state %q", tc.name)
			}
			got, err := rnd.Render(tc.state)
			if err != nil {
				t.Fatal(err)
			}
			if got.Width != 140 || got.Height != 9 {
				t.Fatalf("grid size = %dx%d, want 140x9", got.Width, got.Height)
			}
			pix := rnd.renderPixels(tc.state)
			mismatches := 0
			ties := 0
			for r := 0; r < 9; r++ {
				for c := 0; c < 140; c++ {
					if inFace(r, c) {
						continue
					}
					if got.Cells[r][c] != want[r][c] {
						if isExactSextantTie(got.Cells[r][c], want[r][c], cellPixels(pix, rnd.w, r, c)) {
							ties++
							continue
						}
						if mismatches < 12 {
							t.Errorf("(%d,%d) got=%+v want=%+v", r, c, got.Cells[r][c], want[r][c])
						}
						mismatches++
					}
				}
			}
			if ties > 0 {
				t.Logf("%d exact Cati squared-error tie-break cell(s) accepted", ties)
			}
			if mismatches > 0 {
				t.Fatalf("%d mismatched cells outside face interior", mismatches)
			}
		})
	}
}

func TestFaceInteriorAndChainsawBlanking(t *testing.T) {
	s, err := spec.LoadDoomNativeHUDSpec()
	if err != nil {
		t.Fatal(err)
	}
	rnd, err := New(s)
	if err != nil {
		t.Fatal(err)
	}

	marker := Cell{Glyph: 'X', FG: color.RGBA{R: 12, G: 34, B: 56, A: 255}, BG: color.RGBA{R: 78, G: 90, B: 12, A: 255}}
	face := make([][]Cell, 5)
	for r := range face {
		face[r] = make([]Cell, 13)
		for c := range face[r] {
			face[r][c] = marker
		}
	}

	fist, err := rnd.Render(State{Health: 100, Armor: 0, Weapon: 0, Face: face})
	if err != nil {
		t.Fatal(err)
	}
	saw, err := rnd.Render(State{Health: 100, Armor: 0, Weapon: 7, Face: face})
	if err != nil {
		t.Fatal(err)
	}
	for r := 0; r < 9; r++ {
		for c := 0; c < 140; c++ {
			if fist.Cells[r][c] != saw.Cells[r][c] {
				t.Fatalf("chainsaw vs fist differed at (%d,%d)", r, c)
			}
		}
	}
	if fist.Cells[2][65] != marker || fist.Cells[6][77] != marker {
		t.Fatalf("face interior markers missing")
	}
	if fist.Cells[1][65] == marker || fist.Cells[7][77] == marker {
		t.Fatalf("face interior leaked outside bounds")
	}
}

func cellPixels(pix []color.RGBA, w, r, c int) [6]color.RGBA {
	var out [6]color.RGBA
	i := 0
	for dy := 0; dy < 3; dy++ {
		for dx := 0; dx < 2; dx++ {
			out[i] = pix[(r*3+dy)*w+(c*2+dx)]
			i++
		}
	}
	return out
}

func evalSextantMask(pix [6]color.RGBA, mask int) (fg, bg color.RGBA, err int, ok bool) {
	var fgR, fgG, fgB, fgN int
	var bgR, bgG, bgB, bgN int
	for i, p := range pix {
		if (mask>>i)&1 != 0 {
			fgR += int(p.R)
			fgG += int(p.G)
			fgB += int(p.B)
			fgN++
		} else {
			bgR += int(p.R)
			bgG += int(p.G)
			bgB += int(p.B)
			bgN++
		}
	}
	if fgN == 0 || bgN == 0 {
		return color.RGBA{}, color.RGBA{}, 0, false
	}
	fg = color.RGBA{R: uint8(fgR / fgN), G: uint8(fgG / fgN), B: uint8(fgB / fgN), A: 255}
	bg = color.RGBA{R: uint8(bgR / bgN), G: uint8(bgG / bgN), B: uint8(bgB / bgN), A: 255}
	for i, p := range pix {
		t := bg
		if (mask>>i)&1 != 0 {
			t = fg
		}
		dr := int(p.R) - int(t.R)
		dg := int(p.G) - int(t.G)
		db := int(p.B) - int(t.B)
		err += dr*dr + dg*dg + db*db
	}
	return fg, bg, err, true
}

// isExactSextantTie reports whether got and want are two distinct valid
// sextant partitions of pix with identical RGB means and identical total
// squared RGB error (tie-break difference between Cati versions).
func isExactSextantTie(got, want Cell, pix [6]color.RGBA) bool {
	if got.Bold != want.Bold {
		return false
	}
	mg, okG := sextantMask(got.Glyph)
	mw, okW := sextantMask(want.Glyph)
	if !okG || !okW {
		return false
	}
	fgG, bgG, errG, ok1 := evalSextantMask(pix, mg)
	fgW, bgW, errW, ok2 := evalSextantMask(pix, mw)
	if !ok1 || !ok2 {
		return false
	}
	return fgG == got.FG && bgG == got.BG && fgW == want.FG && bgW == want.BG && errG == errW
}
