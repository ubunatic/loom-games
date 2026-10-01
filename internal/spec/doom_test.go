package spec

import "testing"

func TestDoomSchemaRejectsInvalidBackground(t *testing.T) {
	for _, tc := range []struct {
		name string
		yaml string
	}{
		{"dim below range", "hud:\n  background:\n    dim: -0.1\n    opacity: 0.5\n    panel: [18, 18, 24]\n"},
		{"dim above range", "hud:\n  background:\n    dim: 1.1\n    opacity: 0.5\n    panel: [18, 18, 24]\n"},
		{"opacity below range", "hud:\n  background:\n    dim: 0.5\n    opacity: -0.1\n    panel: [18, 18, 24]\n"},
		{"opacity above range", "hud:\n  background:\n    dim: 0.5\n    opacity: 1.1\n    panel: [18, 18, 24]\n"},
		{"panel channel above range", "hud:\n  background:\n    dim: 0.5\n    opacity: 0.5\n    panel: [18, 256, 24]\n"},
		{"panel channel is not integer", "hud:\n  background:\n    dim: 0.5\n    opacity: 0.5\n    panel: [18, blue, 24]\n"},
		{"panel has wrong length", "hud:\n  background:\n    dim: 0.5\n    opacity: 0.5\n    panel: [18, 24]\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateDoomYAML([]byte(tc.yaml)); err == nil {
				t.Fatal("invalid Doom spec passed schema validation")
			}
		})
	}
}
