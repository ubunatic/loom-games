package spec

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed doom-native-fonts.yaml
var doomNativeFontsYAML []byte

// STCFNGlyph is one raw indexed-color glyph from Doom's STCFN* font patches.
type STCFNGlyph struct {
	W    int      `yaml:"w"`
	H    int      `yaml:"h"`
	Top  int      `yaml:"top"`
	Rows []string `yaml:"rows"`
}

// DoomNativeFontsSpec holds the validated native text and menu fonts from
// spec/doom-native-fonts.yaml.
type DoomNativeFontsSpec struct {
	STCFNPalette     []string              `yaml:"stcfn_palette"`
	STCFNSpaceWidth  int                   `yaml:"stcfn_space_width"`
	FontSTCFN        map[string]STCFNGlyph `yaml:"font_stcfn"`
	MenuGap          int                   `yaml:"menu_gap"`
	MenuSmallYOffset int                   `yaml:"menu_small_y_offset"`
	MenuShadowDrop   int                   `yaml:"menu_shadow_drop"`
	FontMenuBig      map[string][]string   `yaml:"font_menu_big"`
	FontMenuSmall    map[string][]string   `yaml:"font_menu_small"`
}

// LoadDoomNativeFontsSpec parses and validates the embedded native fonts spec.
func LoadDoomNativeFontsSpec() (DoomNativeFontsSpec, error) {
	return parseDoomNativeFontsSpec(doomNativeFontsYAML)
}

func parseDoomNativeFontsSpec(data []byte) (DoomNativeFontsSpec, error) {
	var s DoomNativeFontsSpec
	if err := yaml.Unmarshal(data, &s); err != nil {
		return DoomNativeFontsSpec{}, fmt.Errorf("spec: decode doom native fonts YAML: %w", err)
	}
	if err := s.Validate(); err != nil {
		return DoomNativeFontsSpec{}, err
	}
	return s, nil
}

// Validate checks palette hex colors, glyph row dimensions, and color indices.
func (s DoomNativeFontsSpec) Validate() error {
	if len(s.STCFNPalette) == 0 || len(s.STCFNPalette) > 16 {
		return fmt.Errorf("spec: stcfn_palette must have 1..16 entries, got %d", len(s.STCFNPalette))
	}
	for i, c := range s.STCFNPalette {
		if _, err := parseHexRGB(c); err != nil {
			return fmt.Errorf("spec: stcfn_palette[%d]: %w", i, err)
		}
	}
	if s.STCFNSpaceWidth <= 0 {
		return fmt.Errorf("spec: stcfn_space_width must be > 0, got %d", s.STCFNSpaceWidth)
	}
	if len(s.FontSTCFN) == 0 {
		return fmt.Errorf("spec: font_stcfn must not be empty")
	}
	for k, g := range s.FontSTCFN {
		if g.W <= 0 || g.H <= 0 || len(g.Rows) != g.H {
			return fmt.Errorf("spec: font_stcfn[%q] invalid dimensions %dx%d (rows=%d)", k, g.W, g.H, len(g.Rows))
		}
		for y, row := range g.Rows {
			if len(row) != g.W {
				return fmt.Errorf("spec: font_stcfn[%q] row %d len %d != %d", k, y, len(row), g.W)
			}
			for x := 0; x < len(row); x++ {
				ch := row[x]
				if ch == '.' {
					continue
				}
				idx, err := strconv.ParseUint(string(ch), 16, 8)
				if err != nil || int(idx) >= len(s.STCFNPalette) {
					return fmt.Errorf("spec: font_stcfn[%q] invalid palette index %q at (%d,%d)", k, ch, x, y)
				}
			}
		}
	}
	if s.MenuGap < 0 {
		return fmt.Errorf("spec: menu_gap must be >= 0, got %d", s.MenuGap)
	}
	if s.MenuSmallYOffset < 0 {
		return fmt.Errorf("spec: menu_small_y_offset must be >= 0, got %d", s.MenuSmallYOffset)
	}
	if err := validateMonoFont("font_menu_big", s.FontMenuBig, 10); err != nil {
		return err
	}
	if err := validateMonoFont("font_menu_small", s.FontMenuSmall, 8); err != nil {
		return err
	}
	return nil
}

func validateMonoFont(name string, font map[string][]string, wantH int) error {
	if len(font) == 0 {
		return fmt.Errorf("spec: %s must not be empty", name)
	}
	for k, rows := range font {
		if len(rows) != wantH {
			return fmt.Errorf("spec: %s[%q] height %d != %d", name, k, len(rows), wantH)
		}
		w := len(rows[0])
		if w == 0 {
			return fmt.Errorf("spec: %s[%q] empty width", name, k)
		}
		for y, row := range rows {
			if len(row) != w {
				return fmt.Errorf("spec: %s[%q] row %d len %d != %d", name, k, y, len(row), w)
			}
			if strings.Trim(row, ".#") != "" {
				return fmt.Errorf("spec: %s[%q] row %d contains invalid char", name, k, y)
			}
		}
	}
	return nil
}

func parseHexRGB(s string) ([3]uint8, error) {
	if len(s) != 7 || s[0] != '#' {
		return [3]uint8{}, fmt.Errorf("invalid hex color %q", s)
	}
	var out [3]uint8
	for i := 0; i < 3; i++ {
		v, err := strconv.ParseUint(s[1+i*2:3+i*2], 16, 8)
		if err != nil {
			return [3]uint8{}, fmt.Errorf("invalid hex color %q", s)
		}
		out[i] = uint8(v)
	}
	return out, nil
}
