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
	Menu             NativeMenuStyle       `yaml:"menu"`
	FontMenuBig      map[string][]string   `yaml:"font_menu_big"`
	FontMenuSmall    map[string][]string   `yaml:"font_menu_small"`
}

// NativeMenuStyle defines overlay geometry and menu-specific bevel styling.
type NativeMenuStyle struct {
	Pages               map[string]NativeMenuPage `yaml:"pages"`
	EdgeInset           int                       `yaml:"edge_inset"`
	CompactLogoMin      int                       `yaml:"compact_logo_min"`
	ToggleGap           int                       `yaml:"toggle_gap"`
	Slider              NativeMenuSlider          `yaml:"slider"`
	Main                NativeMainMenu            `yaml:"main"`
	Slots               NativeSlots               `yaml:"slots"`
	AutomapCanvasHeight int                       `yaml:"automap_canvas_height"`
	AutomapTitleY       int                       `yaml:"automap_title_y"`
	FinaleAt            [2]int                    `yaml:"finale_at"`
	MessageAt           [2]int                    `yaml:"message_at"`
	LegacyItemStep      int                       `yaml:"legacy_item_step"`
	STCFNLineStep       int                       `yaml:"stcfn_line_step"`
	STCFNOutlineMaxRed  int                       `yaml:"stcfn_outline_max_red"`
	BevelSeed           int64                     `yaml:"bevel_seed"`
	BevelNoise          int                       `yaml:"bevel_noise"`
	Selected            struct {
		Base  int `yaml:"base"`
		High  int `yaml:"high"`
		Green int `yaml:"green"`
		Blue  int `yaml:"blue"`
	} `yaml:"selected"`
}

type NativeSlots struct {
	Size         [2]int `yaml:"size"`
	TitleY       int    `yaml:"title_y"`
	BarsAt       [2]int `yaml:"bars_at"`
	BarWidth     int    `yaml:"bar_width"`
	RowStep      int    `yaml:"row_step"`
	PatchOffset  int    `yaml:"patch_offset"`
	TextInset    int    `yaml:"text_inset"`
	TextAt       int    `yaml:"text_at"`
	Trough       [2]int `yaml:"trough"`
	SkullYOffset int    `yaml:"skull_y_offset"`
	FocusLift    [3]int `yaml:"focus_lift"`
	CursorColor  string `yaml:"cursor_color"`
}

type NativeMenuPage struct {
	Size      [2]int `yaml:"size"`
	TitleY    int    `yaml:"title_y"`
	TitleStep int    `yaml:"title_step"`
	ItemsAt   [2]int `yaml:"items_at"`
	ItemStep  int    `yaml:"item_step"`
}

type NativeMenuSlider struct {
	Size       [2]int `yaml:"size"`
	Inset      int    `yaml:"inset"`
	KnobWidth  int    `yaml:"knob_width"`
	YOffset    int    `yaml:"y_offset"`
	Frame      string `yaml:"frame"`
	Interior   string `yaml:"interior"`
	Track      string `yaml:"track"`
	KnobTop    string `yaml:"knob_top"`
	KnobBottom string `yaml:"knob_bottom"`
}

// NativeMainMenu is the centered reference layout in sextant subpixels.
type NativeMainMenu struct {
	Size         [2]int `yaml:"size"`
	LogoY        int    `yaml:"logo_y"`
	ItemsAt      [2]int `yaml:"items_at"`
	ItemStep     int    `yaml:"item_step"`
	SkullGap     int    `yaml:"skull_gap"`
	SkullYOffset int    `yaml:"skull_y_offset"`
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
	m := s.Menu
	if m.Main.Size[0] <= 0 || m.Main.Size[1] <= 0 || m.Main.LogoY < 0 ||
		m.Main.ItemsAt[0] < 0 || m.Main.ItemsAt[0] >= m.Main.Size[0] ||
		m.Main.ItemsAt[1] <= m.Main.LogoY || m.Main.ItemsAt[1] >= m.Main.Size[1] ||
		m.Main.ItemStep <= 0 || m.Main.SkullGap < 0 || m.LegacyItemStep <= 0 ||
		m.MessageAt[0] < 0 || m.MessageAt[1] < 0 || m.STCFNLineStep <= 0 ||
		m.BevelNoise < 0 || m.BevelNoise > 255 || m.Selected.Base > m.Selected.High {
		return fmt.Errorf("spec: invalid native menu layout or bevel")
	}
	for _, c := range []int{m.STCFNOutlineMaxRed, m.Selected.Base, m.Selected.High, m.Selected.Green, m.Selected.Blue} {
		if c < 0 || c > 255 {
			return fmt.Errorf("spec: native menu color channel outside 0..255")
		}
	}
	for _, id := range []string{"episode", "skill", "options", "sound"} {
		p := m.Pages[id]
		if p.Size[0] <= 0 || p.Size[1] <= 0 || p.TitleY < 0 || p.TitleStep <= 0 || p.ItemStep <= 0 || p.ItemsAt[0] < 0 || p.ItemsAt[1] <= p.TitleY || p.ItemsAt[0] >= p.Size[0] || p.ItemsAt[1] >= p.Size[1] {
			return fmt.Errorf("spec: invalid native menu page %s", id)
		}
	}
	sl := m.Slider
	if m.CompactLogoMin < 1 || m.EdgeInset < 0 || m.ToggleGap < 0 || sl.Inset < 1 || sl.KnobWidth < 1 || sl.Size[0] <= 2*sl.Inset+sl.KnobWidth || sl.Size[1] <= 2*sl.Inset || sl.YOffset < 1 {
		return fmt.Errorf("spec: invalid native slider geometry")
	}
	for _, c := range []string{sl.Frame, sl.Interior, sl.Track, sl.KnobTop, sl.KnobBottom} {
		if _, err := parseHexRGB(c); err != nil {
			return err
		}
	}
	st := m.Slots
	if st.Size[0] <= 0 || st.Size[1] <= 0 || st.TitleY < 0 || st.BarsAt[0] < 0 || st.BarsAt[1] <= st.TitleY || st.BarsAt[1] >= st.Size[1] || st.BarWidth <= 2*st.TextInset || st.TextInset < 0 || st.BarsAt[0]+st.BarWidth > st.Size[0] || st.RowStep < st.Trough[1] || st.PatchOffset < 0 || st.TextAt < st.Trough[0] || st.TextAt >= st.Trough[1] || st.Trough[0] < 0 || st.Trough[1] <= st.Trough[0] {
		return fmt.Errorf("spec: invalid native save slot layout")
	}
	if _, err := parseHexRGB(st.CursorColor); err != nil {
		return err
	}
	for _, lift := range st.FocusLift {
		if lift < 0 || lift > 255 {
			return fmt.Errorf("spec: invalid save slot focus lift")
		}
	}
	if m.AutomapTitleY < 0 || m.AutomapCanvasHeight <= m.AutomapTitleY || m.FinaleAt[0] < 0 || m.FinaleAt[1] < 0 {
		return fmt.Errorf("spec: invalid text overlay position")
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
