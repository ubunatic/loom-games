package doom

import (
	"encoding/binary"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"ubunatic.com/loom"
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
	ov[shmMainMenuTag] = tag
	le.PutUint16(ov[shmMainMenuTag+2:], uint16(len(tail)))
	copy(b[shmFullSize:], tail)
	return b
}

func TestMainMenuOverlayWireFallbacks(t *testing.T) {
	patch := []byte{1, 0, 1, 0, 81, 31, 12, 255}
	tail := append(slices.Clone(patch), patch...)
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
		{"oversized dimensions", 1, append([]byte{255, 255}, tail[2:]...), 0, false},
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
			if (f.Overlay.MenuLogo != nil) != tc.want || (f.Overlay.MenuCursor != nil) != tc.want {
				t.Fatalf("unexpected payload: %+v", f.Overlay)
			}
			if tc.want {
				m[shmFullSize+4]++
				if !slices.Equal(f.Overlay.MenuLogo.Pix, patch[4:]) {
					t.Fatal("sprite should be copied within seqlock")
				}
			}
		})
	}
}

// TestDumpNativeMainMenuANSI renders a real frame captured by goom's
// TestNativeMainMenuFrame. It is also an opt-in cross-repo integration check.
func TestDumpNativeMainMenuANSI(t *testing.T) {
	path := os.Getenv("LOOM_DOOM_MENU_FRAME_IN")
	if path == "" {
		t.Skip("set LOOM_DOOM_MENU_FRAME_IN to a goom main-menu capture")
	}
	r, err := OpenSHMPath(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	f, err := r.ReadFrame()
	if err != nil {
		t.Fatal(err)
	}
	if f.Overlay.MenuLogo == nil || f.Overlay.MenuCursor == nil {
		t.Fatal("missing main menu payload")
	}
	font, err := newNativeFontRenderer()
	if err != nil {
		t.Fatal(err)
	}
	s := renderState{mode: RenderSix, color: ColorTrueColor, nativeFonts: font}
	cols, rows := f.Width/2, f.Height/3
	// frameRows reserves one trailing status row for known game stats.
	out := s.frameRows(f, cols, rows+1, 35, time.Time{})[:rows]
	plain := renderRows(f, cols, rows, s.mode, s.viewport(f.Width, f.Height, cols, rows), s.color)
	if out[0] != plain[0] {
		t.Fatal("overlay disturbed untouched scene row")
	}
	for _, region := range []struct{ first, last int }{{3, 22}, {24, 50}} {
		if slices.Equal(out[region.first:region.last], plain[region.first:region.last]) {
			t.Fatalf("unchanged menu rows: %+v", region)
		}
	}
	// The skull has its own rendered cells, separate from the logo and labels.
	withoutSkull := f
	withoutSkull.Overlay.MenuItem = -1
	unselected := s.frameRows(withoutSkull, cols, rows+1, 35, time.Time{})[:rows]
	if slices.Equal(out[24:30], unselected[24:30]) {
		t.Fatal("rendered menu did not reflect the skull or current selection")
	}
	for _, row := range out {
		if loom.StringWidth(row) != cols {
			t.Fatalf("unexpected ANSI width: %d != %d", loom.StringWidth(row), cols)
		}
	}
	if dst := os.Getenv("LOOM_DOOM_MENU_ANSI_OUT"); dst != "" {
		if err := os.WriteFile(dst, []byte(strings.Join(out, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
