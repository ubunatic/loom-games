package spec

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/jsonschema-go/jsonschema"
	"gopkg.in/yaml.v3"
)

//go:embed doom-native-hud.yaml
var doomNativeHUDYAML []byte

//go:embed doom-native-hud.schema.json
var doomNativeHUDSchemaJSON []byte

// DoomNativeHUDSpec holds the validated specification from spec/doom-native-hud.yaml.
type DoomNativeHUDSpec struct {
	Size        [2]int                    `yaml:"size"`
	Panels      NativeHUDPanels           `yaml:"panels"`
	Grain       NativeHUDGrain            `yaml:"grain"`
	Plate       NativeHUDPlate            `yaml:"plate"`
	Labels      map[string]NativeHUDLabel `yaml:"labels"`
	Big         NativeHUDBig              `yaml:"big"`
	FontBig     map[string]string         `yaml:"font_big"`
	FontLabels  map[string]string         `yaml:"font_labels"`
	FontSmall   map[string]string         `yaml:"font_small"`
	LabelTones  []int                     `yaml:"label_tones"`
	LabelShadow int                       `yaml:"label_shadow"`
	Arms        NativeHUDArms             `yaml:"arms"`
	Keys        []NativeHUDKey            `yaml:"keys"`
	Table       NativeHUDTable            `yaml:"table"`
	Face        NativeHUDFace             `yaml:"face"`
	Corners     []NativeHUDCorner         `yaml:"corners"`
}

// NativeHUDPanels gives panel widths in 2x3 subpixels from left to right.
type NativeHUDPanels struct {
	Ammo   int `yaml:"ammo"`
	Health int `yaml:"health"`
	Arms   int `yaml:"arms"`
	Face   int `yaml:"face"`
	Armor  int `yaml:"armor"`
	Keys   int `yaml:"keys"`
	Table  int `yaml:"table"`
}

// Order returns the panel names and widths from left to right.
func (p NativeHUDPanels) Order() []struct {
	Name  string
	Width int
} {
	return []struct {
		Name  string
		Width int
	}{
		{"ammo", p.Ammo},
		{"health", p.Health},
		{"arms", p.Arms},
		{"face", p.Face},
		{"armor", p.Armor},
		{"keys", p.Keys},
		{"table", p.Table},
	}
}

// NativeHUDGrain configures the fixed metal plate grain.
type NativeHUDGrain struct {
	Seed   int64 `yaml:"seed"`
	Base   int   `yaml:"base"`
	Coarse int   `yaml:"coarse"`
	Fine   int   `yaml:"fine"`
}

// NativeHUDPlate configures the plate bevel strength.
type NativeHUDPlate struct {
	Bevel int `yaml:"bevel"`
}

// NativeHUDLabel describes a panel text label and its subpixel Y coordinate.
type NativeHUDLabel struct {
	Text string `yaml:"text"`
	Y    int    `yaml:"y"`
}

// NativeHUDBig describes the big red numeric displays and bevel rules.
type NativeHUDBig struct {
	Box           [2]int                    `yaml:"box"`
	Y             int                       `yaml:"y"`
	RightInset    int                       `yaml:"right_inset"`
	Places        int                       `yaml:"places"`
	RoundShadow   string                    `yaml:"round_shadow"`
	Frame         string                    `yaml:"frame"`
	ShadowOffsets []int                     `yaml:"shadow_offsets"`
	ShadowCenter  int                       `yaml:"shadow_center"`
	ShadowLow     int                       `yaml:"shadow_low"`
	ShadowHigh    int                       `yaml:"shadow_high"`
	ShadowGrain   float64                   `yaml:"shadow_grain"`
	MetalFloor    int                       `yaml:"metal_floor"`
	RedBase       int                       `yaml:"red_base"`
	RedRow        int                       `yaml:"red_row"`
	RedTop        int                       `yaml:"red_top"`
	RedLeft       int                       `yaml:"red_left"`
	RedBottom     int                       `yaml:"red_bottom"`
	RedRight      int                       `yaml:"red_right"`
	RedNoise      int                       `yaml:"red_noise"`
	RedLow        int                       `yaml:"red_low"`
	RedHigh       int                       `yaml:"red_high"`
	Fields        map[string]NativeHUDField `yaml:"fields"`
}

// NativeHUDField binds a big number panel to a GameStats field.
type NativeHUDField struct {
	Value  string `yaml:"value"`
	Suffix string `yaml:"suffix"`
}

// NativeHUDArms configures the weapon ownership matrix.
type NativeHUDArms struct {
	Seed    int64              `yaml:"seed"`
	Base    int                `yaml:"base"`
	Noise   int                `yaml:"noise"`
	Bottom  int                `yaml:"bottom"`
	Owned   string             `yaml:"owned"`
	Unowned string             `yaml:"unowned"`
	Slots   []NativeHUDArmSlot `yaml:"slots"`
}

// NativeHUDArmSlot positions one weapon slot relative to the arms panel.
type NativeHUDArmSlot struct {
	Glyph string `yaml:"glyph"`
	Mask  uint32 `yaml:"mask"`
	At    [2]int `yaml:"at"`
}

// NativeHUDCell represents an explicit terminal cell [glyph, fg, bg, bold].
type NativeHUDCell struct {
	Glyph string
	FG    string
	BG    string
	Bold  bool
}

// UnmarshalYAML decodes a 4-element YAML sequence into a NativeHUDCell.
func (c *NativeHUDCell) UnmarshalYAML(value *yaml.Node) error {
	var raw []any
	if err := value.Decode(&raw); err != nil {
		return err
	}
	if len(raw) != 4 {
		return fmt.Errorf("cell must have 4 elements, got %d", len(raw))
	}
	g, ok1 := raw[0].(string)
	fg, ok2 := raw[1].(string)
	bg, ok3 := raw[2].(string)
	bold, ok4 := raw[3].(bool)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return fmt.Errorf("cell elements must be [string, string, string, bool]")
	}
	c.Glyph, c.FG, c.BG, c.Bold = g, fg, bg, bold
	return nil
}

// NativeHUDKey stores the empty and occupied 5x3 cells for one key card.
type NativeHUDKey struct {
	Mask     uint32               `yaml:"mask"`
	Empty    [3][5]NativeHUDCell  `yaml:"empty"`
	Occupied [3][5]NativeHUDCell  `yaml:"occupied"`
}

// NativeHUDTable describes the ammo summary table.
type NativeHUDTable struct {
	Places     int               `yaml:"places"`
	X          int               `yaml:"x"`
	Y          int               `yaml:"y"`
	RowStep    int               `yaml:"row_step"`
	CountEnd   int               `yaml:"count_end"`
	MaximumEnd int               `yaml:"maximum_end"`
	Shadow     int               `yaml:"shadow"`
	Label      string            `yaml:"label"`
	Bright     string            `yaml:"bright"`
	Dark       string            `yaml:"dark"`
	Rows       []NativeHUDAmmoRow `yaml:"rows"`
}

// NativeHUDAmmoRow maps a display label to a SHM ammo index.
type NativeHUDAmmoRow struct {
	Label string `yaml:"label"`
	Ammo  int    `yaml:"ammo"`
}

// NativeHUDFace defines the live face cutout bounds and fallback colors.
type NativeHUDFace struct {
	Interior   [4]int `yaml:"interior"` // [x0, y0, x1, y1] in face panel cells
	Ink        string `yaml:"ink"`
	Background string `yaml:"background"`
}

// NativeHUDCorner overrides a panel corner cell.
type NativeHUDCorner struct {
	At   [2]int        `yaml:"at"`
	Cell NativeHUDCell `yaml:"cell"`
}

// LoadDoomNativeHUDSpec parses and validates the embedded native HUD spec.
func LoadDoomNativeHUDSpec() (DoomNativeHUDSpec, error) {
	return parseDoomNativeHUDSpec(doomNativeHUDYAML)
}

func validateDoomNativeHUDYAML(data []byte) error {
	var instance any
	if err := yaml.Unmarshal(data, &instance); err != nil {
		return fmt.Errorf("unmarshal YAML: %w", err)
	}
	instanceJSON, err := json.Marshal(instance)
	if err != nil {
		return fmt.Errorf("convert YAML to JSON: %w", err)
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(doomNativeHUDSchemaJSON, &schema); err != nil {
		return fmt.Errorf("unmarshal schema: %w", err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		return fmt.Errorf("resolve schema: %w", err)
	}
	var value any
	if err := json.Unmarshal(instanceJSON, &value); err != nil {
		return fmt.Errorf("decode JSON instance: %w", err)
	}
	return resolved.Validate(value)
}

func parseDoomNativeHUDSpec(data []byte) (DoomNativeHUDSpec, error) {
	if err := validateDoomNativeHUDYAML(data); err != nil {
		return DoomNativeHUDSpec{}, fmt.Errorf("spec: invalid doom native HUD YAML: %w", err)
	}
	var s DoomNativeHUDSpec
	if err := yaml.Unmarshal(data, &s); err != nil {
		return DoomNativeHUDSpec{}, fmt.Errorf("spec: decode doom native HUD YAML: %w", err)
	}
	if err := s.Validate(); err != nil {
		return DoomNativeHUDSpec{}, err
	}
	return s, nil
}

// Validate checks geometry, alignment, glyph references, and color syntax.
func (s DoomNativeHUDSpec) Validate() error {
	totalW := 0
	for _, p := range s.Panels.Order() {
		if p.Width%2 != 0 {
			return fmt.Errorf("spec: panel %q width %d must be even", p.Name, p.Width)
		}
		totalW += p.Width
	}
	if totalW != s.Size[0]*2 {
		return fmt.Errorf("spec: panel widths sum to %d, want %d", totalW, s.Size[0]*2)
	}
	if s.Panels.Keys != 10 {
		return fmt.Errorf("spec: keys panel width %d must be 10 (5 cells)", s.Panels.Keys)
	}
	if s.Big.Box[0]%2 != 0 || s.Big.Box[1]%3 != 0 {
		return fmt.Errorf("spec: big box %v must align to 2x3 cells", s.Big.Box)
	}
	if s.Big.Y%3 != 0 {
		return fmt.Errorf("spec: big y %d must be a multiple of 3", s.Big.Y)
	}
	if s.Big.ShadowLow > s.Big.ShadowHigh || s.Big.RedLow > s.Big.RedHigh {
		return fmt.Errorf("spec: invalid big digit tone bounds")
	}
	for ch, rows := range s.FontBig {
		parts := strings.Fields(rows)
		if len(parts) != 10 {
			return fmt.Errorf("spec: font_big[%q] has %d rows, want 10", ch, len(parts))
		}
		for _, r := range parts {
			if len(r) != 10 {
				return fmt.Errorf("spec: font_big[%q] row %q has width %d, want 10", ch, r, len(r))
			}
		}
	}
	if len(s.LabelTones) < 5 || len(s.LabelTones) > 6 {
		return fmt.Errorf("spec: label_tones has %d entries, want 5 or 6", len(s.LabelTones))
	}
	for ch, rows := range s.FontLabels {
		parts := strings.Fields(rows)
		if len(parts) != len(s.LabelTones) {
			return fmt.Errorf("spec: font_labels[%q] has %d rows, want %d (matching label_tones)", ch, len(parts), len(s.LabelTones))
		}
		w := len(parts[0])
		if w == 0 {
			return fmt.Errorf("spec: font_labels[%q] has empty row", ch)
		}
		for _, r := range parts {
			if len(r) != w {
				return fmt.Errorf("spec: font_labels[%q] row %q has width %d, want %d", ch, r, len(r), w)
			}
		}
	}
	for ch, rows := range s.FontSmall {
		parts := strings.Fields(rows)
		if len(parts) != 5 {
			return fmt.Errorf("spec: font_small[%q] has %d rows, want 5", ch, len(parts))
		}
		for _, r := range parts {
			if len(r) != 3 {
				return fmt.Errorf("spec: font_small[%q] row %q has width %d, want 3", ch, r, len(r))
			}
		}
	}
	for name, lbl := range s.Labels {
		for _, r := range lbl.Text {
			if _, ok := s.FontLabels[string(r)]; !ok {
				return fmt.Errorf("spec: label %q references missing font_labels glyph %q", name, string(r))
			}
		}
	}
	for _, slot := range s.Arms.Slots {
		if _, ok := s.FontSmall[slot.Glyph]; !ok {
			return fmt.Errorf("spec: arms slot references missing font_small glyph %q", slot.Glyph)
		}
	}
	seenAmmo := make(map[int]bool)
	for _, row := range s.Table.Rows {
		if seenAmmo[row.Ammo] {
			return fmt.Errorf("spec: duplicate table ammo index %d", row.Ammo)
		}
		seenAmmo[row.Ammo] = true
		for _, r := range row.Label {
			if _, ok := s.FontSmall[string(r)]; !ok {
				return fmt.Errorf("spec: table row %q references missing font_small glyph %q", row.Label, string(r))
			}
		}
	}
	for _, k := range s.Keys {
		for r := range k.Empty {
			for c := range k.Empty[r] {
				if utf8.RuneCountInString(k.Empty[r][c].Glyph) != 1 || utf8.RuneCountInString(k.Occupied[r][c].Glyph) != 1 {
					return fmt.Errorf("spec: key glyph must be a single rune")
				}
			}
		}
	}
	faceW, faceH := s.Panels.Face/2, s.Size[1]
	in := s.Face.Interior
	if in[0] < 0 || in[1] < 0 || in[2] > faceW || in[3] > faceH || in[0] >= in[2] || in[1] >= in[3] {
		return fmt.Errorf("spec: face interior %v out of bounds for %dx%d panel", in, faceW, faceH)
	}
	for _, corner := range s.Corners {
		if corner.At[0] < 0 || corner.At[0] >= s.Size[0] || corner.At[1] < 0 || corner.At[1] >= s.Size[1] {
			return fmt.Errorf("spec: corner %v out of bounds for %v", corner.At, s.Size)
		}
		if utf8.RuneCountInString(corner.Cell.Glyph) != 1 {
			return fmt.Errorf("spec: corner glyph %q must be a single rune", corner.Cell.Glyph)
		}
	}
	return nil
}

// ParseHexRGB converts a #rrggbb color string to r, g, b bytes.
func ParseHexRGB(hex string) (uint8, uint8, uint8, error) {
	if len(hex) != 7 || hex[0] != '#' {
		return 0, 0, 0, fmt.Errorf("invalid hex color %q", hex)
	}
	v, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid hex color %q: %w", hex, err)
	}
	return uint8(v >> 16), uint8(v >> 8), uint8(v), nil
}
