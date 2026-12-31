package spec

import "testing"

func TestDoomNativeFontsEmbeddedSpec(t *testing.T) {
	s, err := LoadDoomNativeFontsSpec()
	if err != nil {
		t.Fatalf("LoadDoomNativeFontsSpec: %v", err)
	}
	if len(s.STCFNPalette) != 16 {
		t.Fatalf("expected 16 STCFN palette colors, got %d", len(s.STCFNPalette))
	}
	if len(s.FontSTCFN) != 63 {
		t.Fatalf("expected 63 STCFN glyphs, got %d", len(s.FontSTCFN))
	}
	if _, ok := s.FontSTCFN["A"]; !ok {
		t.Fatalf("missing STCFN glyph A")
	}
	for ch := 'A'; ch <= 'Z'; ch++ {
		k := string(ch)
		if _, ok := s.FontMenuBig[k]; !ok {
			t.Fatalf("missing font_menu_big glyph %q", k)
		}
		if _, ok := s.FontMenuSmall[k]; !ok {
			t.Fatalf("missing font_menu_small glyph %q", k)
		}
	}
}

func TestDoomNativeFontsRejectsInvalid(t *testing.T) {
	bad := []string{
		"stcfn_palette: []\n",
		"stcfn_palette: ['#zzzzzz']\n",
		"stcfn_palette: ['#ffffff']\nstcfn_space_width: 0\nfont_stcfn: {}\n",
		"stcfn_palette: ['#ffffff']\nstcfn_space_width: 4\nfont_stcfn:\n  A: {w: 1, h: 1, top: 0, rows: ['1']}\n",
	}
	for i, src := range bad {
		if _, err := parseDoomNativeFontsSpec([]byte(src)); err == nil {
			t.Errorf("case %d: expected error, got nil", i)
		}
	}
}
