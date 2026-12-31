package doom

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"ubunatic.com/loom"
	"ubunatic.com/loom-games/internal/doom/nativehud"
)

func testMenuMapping(tag byte, tail []byte) []byte {
	b := make([]byte, shmFullSize+len(tail))
	le := binary.LittleEndian
	le.PutUint64(b, 2)
	for i, v := range []uint32{320, 200, 320 * 4, 2} {
		le.PutUint32(b[8+i*4:], v)
	}
	le.PutUint32(b[shmStatsOffset:], statsKnown|statsMenu|statsFullView|statsOverlay)
	ov := b[shmFaceOffset+shmFaceSize : shmFullSize]
	ov[2] = 1
	copy(ov[88:], "New Game")
	ov[shmMenuOverlayTag] = tag
	le.PutUint16(ov[shmMenuOverlayTag+2:], uint16(len(tail)))
	copy(b[shmFullSize:], tail)
	return b
}

func TestMainMenuOverlayWireFallbacks(t *testing.T) {
	patch := []byte{1, 0, 1, 0, 81, 31, 12, 255}
	meta := []byte(`{"page":"main","items":[{"label":"New Game"}],"selected":0}`)
	tail := binary.LittleEndian.AppendUint16(nil, uint16(len(meta)))
	tail = append(tail, meta...)
	start := len(tail)
	tail = append(tail, patch...)
	tail = append(tail, patch...)
	for _, tc := range []struct {
		name    string
		tag     byte
		payload []byte
		trim    int
		want    bool
	}{
		{"old writer", 0, nil, 0, false},
		{"new writer", 1, tail, 0, true},
		{"unknown version", 2, tail, 0, false},
		{"truncated mapping", 1, tail, 1, false},
		{"truncated patch", 1, tail[:len(tail)-1], 0, false},
		{"extra bytes", 1, append(slices.Clone(tail), 0), 0, false},
		{"oversized dimensions", 1, append(append(slices.Clone(tail[:start]), 255, 255), tail[start+2:]...), 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := testMenuMapping(tc.tag, tc.payload)
			r := SHMReader{mapped: m[:len(m)-tc.trim]}
			f, err := r.ReadFrame()
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(f.Overlay.MenuLabels, []string{"New Game"}) {
				t.Fatalf("legacy fields lost: %+v", f.Overlay)
			}
			if (f.Overlay.Native != nil) != tc.want {
				t.Fatalf("unexpected payload: %+v", f.Overlay)
			}
			if tc.want {
				m[shmFullSize+start+4]++
				if !slices.Equal(f.Overlay.Native.Logo.Pix, patch[4:]) {
					t.Fatal("sprite should be copied within seqlock")
				}
			}
		})
	}
}

// TestDumpNativeMenuANSI runs the actual loom renderer on frames captured by
// goom's TestNativeMenuFrames, with no terminal or /dev/shm dependency.
func TestDumpNativeMenuANSI(t *testing.T) {
	dir := os.Getenv("LOOM_DOOM_MENU_CAPTURE_DIR")
	if dir == "" {
		t.Skip("set LOOM_DOOM_MENU_CAPTURE_DIR to goom's capture directory")
	}
	font, err := newNativeFontRenderer()
	if err != nil {
		t.Fatal(err)
	}
	s := renderState{mode: RenderSix, color: ColorTrueColor, nativeFonts: font}
	names := []string{"main", "episode", "skill", "options", "sound", "prompt", "episode-narrow", "load", "save", "save-edit", "load-narrow", "save-narrow", "hud-message", "automap", "finale", "save-edit-80x24", "finale-80x24"}
	for _, page := range []string{"main", "episode", "skill", "options", "sound", "prompt", "load", "save"} {
		for _, rows := range []int{24, 32} {
			names = append(names, page+"-80x"+strconv.Itoa(rows))
		}
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			r, err := OpenSHMPath(filepath.Join(dir, name+".frame"))
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			f, err := r.ReadFrame()
			if err != nil {
				t.Fatal(err)
			}
			base, _, short := strings.Cut(name, "-80x")
			page := strings.TrimSuffix(strings.TrimSuffix(base, "-narrow"), "-edit")
			if name == "hud-message" || name == "automap" || base == "finale" {
				page = ""
			}
			if name == "hud-message" {
				if f.Overlay.Native != nil || f.Overlay.Message == "" {
					t.Fatal("normal play must export only the HUD message")
				}
			} else if f.Overlay.Native == nil || f.Overlay.Native.Page != page {
				t.Fatal("bad decoded page")
			}
			cols, rows := f.Width/2, (f.Height+2)/3
			out := s.frameRows(f, cols, rows+1, 35, time.Time{})
			if short {
				if len(out) != rows+1 {
					t.Fatalf("got %d terminal rows, want %d", len(out), rows+1)
				}
			} else {
				out = out[:rows]
			}
			v := s.viewport(f.Width, f.Height, cols, rows)
			plain := renderRows(f, cols, rows, s.mode, v, s.color)
			if slices.Equal(out[:rows], plain) {
				t.Fatal("missing native overlay")
			}
			if f.Overlay.Native != nil && page != "load" && page != "save" {
				mode := nativehud.MenuTextTitle
				if page == "options" {
					mode = nativehud.MenuTextBig
				}
				for _, label := range f.Overlay.Native.Titles {
					checkMenuGlyphs(t, font, label, mode)
				}
				for _, item := range f.Overlay.Native.Items {
					checkMenuGlyphs(t, font, item.Label, nativehud.MenuTextTitle)
					checkMenuGlyphs(t, font, item.Toggle, nativehud.MenuTextTitle)
				}
			} else if f.Overlay.Native != nil {
				for _, label := range f.Overlay.Native.Titles {
					checkMenuGlyphs(t, font, label, nativehud.MenuTextTitle)
				}
			}
			for _, row := range out {
				if loom.StringWidth(row) != cols {
					t.Fatalf("ANSI width=%d want %d", loom.StringWidth(row), cols)
				}
			}
			if name == "main" {
				// The WAD's unusually bright blue rim occupies one subpixel row in the
				// real logo. Count cells where a bright blue color is confined to that row.
				rim := f.Overlay.Native.Logo
				y := 8
				x := (f.Width - rim.Rect.Dx()) / 2
				var count int
				row := out[y/3]
				encoded := row[ansiColumnOffset(row, (x+1)/2):ansiColumnOffset(row, (x+rim.Rect.Dx())/2)]
				// EncodeHUDRow can share one color command across many cells.
				tokens := regexp.MustCompile(`\x1b\[[0-9;]*m|.`)
				blueBG := false
				for _, token := range tokens.FindAllString(encoded, -1) {
					switch {
					case token == "\x1b[0m":
						blueBG = false
					case strings.Contains(token, "48;2;"):
						blueBG = strings.Contains(token, "48;2;0;0;255m")
					case token == "🬎" && blueBG:
						count++ // only the two bottom subpixels use BG
					}
				}
				// Require a broad run of single-subpixel blue, not isolated blue flecks.
				if count < rim.Rect.Dx()/4 {
					t.Fatalf("only %d logo cells kept the thin bright blue rim", count)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, name+".ansi"), []byte(strings.Join(out, "\n")+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			t.Log(strconv.Itoa(cols) + "x" + strconv.Itoa(rows))
		})
	}
}

func checkMenuGlyphs(t *testing.T, font *nativehud.FontRenderer, label string, mode nativehud.MenuTextMode) {
	t.Helper()
	for _, r := range label {
		if !font.HasMenuGlyph(r, mode) {
			t.Errorf("missing glyph %q in %q", r, label)
		}
	}
}
