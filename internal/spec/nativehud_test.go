package spec

import (
	"strings"
	"testing"
)

func TestDoomNativeHUDEmbeddedSpec(t *testing.T) {
	s, err := LoadDoomNativeHUDSpec()
	if err != nil {
		t.Fatal(err)
	}
	if s.Size != [2]int{140, 9} {
		t.Fatalf("size = %v, want [140 9]", s.Size)
	}
	if len(s.Keys) != 3 || len(s.Table.Rows) != 4 || len(s.Arms.Slots) != 6 {
		t.Fatalf("unexpected counts: keys=%d rows=%d arms=%d", len(s.Keys), len(s.Table.Rows), len(s.Arms.Slots))
	}
}

func TestDoomNativeHUDSpecRejectsInvalidValues(t *testing.T) {
	base := string(doomNativeHUDYAML)
	for _, tc := range []struct {
		name string
		from string
		to   string
	}{
		{"wrong total width", "table: 56", "table: 54"},
		{"odd panel width", "ammo: 42", "ammo: 41"},
		{"bad hex color", "owned: '#ffe046'", "owned: 'yellow'"},
		{"misaligned big y", "  y: 3\n", "  y: 4\n"},
		{"missing label glyph", "text: AMMO", "text: ZZZZ"},
		{"duplicate table ammo", "ammo: 3", "ammo: 2"},
		{"out of bounds corner", "at: [139, 0]", "at: [140, 0]"},
		{"invalid face interior", "interior: [1, 2, 14, 7]", "interior: [1, 2, 17, 7]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(base, tc.from) {
				t.Fatalf("fixture does not contain %q", tc.from)
			}
			input := strings.Replace(base, tc.from, tc.to, 1)
			if _, err := parseDoomNativeHUDSpec([]byte(input)); err == nil {
				t.Fatal("expected validation error, got nil")
			}
		})
	}
}
