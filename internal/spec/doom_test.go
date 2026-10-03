package spec

import (
	"strings"
	"testing"
)

func TestDoomSchemaRejectsInvalidBackground(t *testing.T) {
	base := string(doomYAML)
	for _, tc := range []struct {
		name string
		from string
		to   string
	}{
		{"dim below range", "    dim: 0.8", "    dim: -0.1"},
		{"dim above range", "    dim: 0.8", "    dim: 1.1"},
		{"opacity below range", "    opacity: 0.2", "    opacity: -0.1"},
		{"opacity above range", "    opacity: 0.2", "    opacity: 1.1"},
		{"panel channel above range", "panel: [18, 18, 24]", "panel: [18, 256, 24]"},
		{"panel channel is not integer", "panel: [18, 18, 24]", "panel: [18, blue, 24]"},
		{"panel has wrong length", "panel: [18, 18, 24]", "panel: [18, 24]"},
		{"bad IWAD checksum", "sha1: 5b2e249b9c5133ec987b3ea77596381dc0d6bc1d", "sha1: nope"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Replace(base, tc.from, tc.to, 1)
			if input == base {
				t.Fatalf("fixture does not contain %q", tc.from)
			}
			if err := validateDoomYAML([]byte(input)); err == nil {
				t.Fatal("invalid Doom spec passed schema validation")
			}
		})
	}
}

func TestDoomEmbeddedRuntimeSpec(t *testing.T) {
	s, err := LoadDoomSpec()
	if err != nil {
		t.Fatal(err)
	}
	if s.Runtime.Mode.Default != "hybrid" || s.Runtime.Mode.SessionDefault != "choco" || s.Runtime.FPS.Default != 35 || s.Runtime.FPS.Minimum != 1 || s.Runtime.FPS.Maximum != 240 {
		t.Fatalf("runtime defaults/range = %+v", s.Runtime)
	}
	if got, want := strings.Join(s.Runtime.Mode.ChoiceNames(), ","), "choco,terminal,hybrid,capture"; got != want {
		t.Fatalf("mode choices = %q, want %q", got, want)
	}
	if got, want := strings.Join(s.Runtime.RenderMode.ChoiceNames(), ","), "half,quad,six"; got != want {
		t.Fatalf("render choices = %q, want %q", got, want)
	}
	if got, want := strings.Join(s.Runtime.Scale.ChoiceNames(), ","), "scaled,safe,fullwidth"; got != want {
		t.Fatalf("scale choices = %q, want %q", got, want)
	}
	if got := s.Runtime.Scale.NextChoiceName("scaled"); got != "fullwidth" {
		t.Fatalf("next scale choice = %q, want fullwidth", got)
	}
	if got, want := strings.Join(s.Runtime.Palette.ChoiceNames(), ","), "truecolor,gray256,gray16,mono"; got != want {
		t.Fatalf("palette choices = %q, want %q", got, want)
	}
	for action, binding := range map[string]string{"render_mode_cycle": "r", "scale_cycle": "v", "palette_cycle": "c", "mouse_toggle": "m", "info_toggle": "i", "hud_cycle": "F12"} {
		if !s.HasBinding(action, binding) {
			t.Errorf("missing %s binding %q", action, binding)
		}
	}
	if s.HUD.Help.Simple == "" || len(s.HUD.Colors.Grab) != 3 || len(s.HUD.InfoBar.Foreground) != 3 {
		t.Fatalf("HUD presentation is incomplete: %+v", s.HUD)
	}
}

func TestDoomSpecRejectsInvalidRuntimeValues(t *testing.T) {
	base := string(doomYAML)
	for _, tc := range []struct {
		name string
		from string
		to   string
	}{
		{"mode default outside choices", "default: hybrid", "default: invalid"},
		{"fps default outside range", "default: 35\n    minimum: 1", "default: 241\n    minimum: 1"},
		{"fps minimum exceeds maximum", "minimum: 1\n    maximum: 240", "minimum: 241\n    maximum: 240"},
		{"scale cycle has unknown option", "cycle: [scaled, fullwidth, safe]", "cycle: [scaled, wide, safe]"},
		{"invalid HUD color channel", "grab: [120, 200, 255]", "grab: [256, 200, 255]"},
		{"duplicate action binding", `render_mode_cycle: ["r", "R"]`, `render_mode_cycle: ["r", "R", "r"]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(base, tc.from) {
				t.Fatalf("fixture does not contain %q", tc.from)
			}
			input := strings.Replace(base, tc.from, tc.to, 1)
			if _, err := parseDoomSpec([]byte(input)); err == nil {
				t.Fatal("invalid Doom spec passed validation")
			}
		})
	}
}
