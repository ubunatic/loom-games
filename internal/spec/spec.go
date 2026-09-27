package spec

import (
	_ "embed"
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

//go:embed snake.yaml
var snakeYAML []byte

// SnakeSpec holds the parsed configuration from spec/snake.yaml.
type SnakeSpec struct {
	Grid      Dimension `yaml:"grid"`
	Rendering struct {
		Mode  string          `yaml:"mode"`
		Modes []RenderingMode `yaml:"modes"`
	} `yaml:"rendering"`
	Scores struct {
		PointsPerFood int `yaml:"points_per_food"`
	} `yaml:"scores"`
	Symbols struct {
		SnakeHeadUp    string `yaml:"snake_head_up"`
		SnakeHeadDown  string `yaml:"snake_head_down"`
		SnakeHeadLeft  string `yaml:"snake_head_left"`
		SnakeHeadRight string `yaml:"snake_head_right"`
		SnakeBody      string `yaml:"snake_body"`
	} `yaml:"symbols"`
	UI struct {
		Title              string `yaml:"title"`
		Tagline            string `yaml:"tagline"`
		KeysLegendTitle    string `yaml:"keys_legend_title"`
		KeysLegendGameplay string `yaml:"keys_legend_gameplay"`
		KeysLegendGameOver string `yaml:"keys_legend_gameover"`
	} `yaml:"ui"`
	Controls struct {
		ToggleRenderingMode []string `yaml:"toggle_rendering_mode"`
	} `yaml:"controls"`
}

// RenderingMode defines all gameplay geometry and timing for one renderer.
type RenderingMode struct {
	Name               string            `yaml:"name"`
	TerminalCellPoints Dimension         `yaml:"terminal_cell_points"`
	LogicalCellPoints  Dimension         `yaml:"logical_cell_points"`
	SpeedsMS           DirectionalSpeeds `yaml:"speeds_ms"`
}

// Dimension describes a width and height used by a rendering mode.
type Dimension struct {
	Width  int `yaml:"width"`
	Height int `yaml:"height"`
}

// DifficultySpeeds defines the base interval in milliseconds for each level.
type DifficultySpeeds struct {
	Easy   int `yaml:"easy"`
	Normal int `yaml:"normal"`
	Hard   int `yaml:"hard"`
}

// DirectionalSpeeds defines renderer-specific intervals for each movement axis.
type DirectionalSpeeds struct {
	Horizontal DifficultySpeeds `yaml:"horizontal"`
	Vertical   DifficultySpeeds `yaml:"vertical"`
}

// LoadSnakeSpec loads and parses the embedded snake specification.
func LoadSnakeSpec() (SnakeSpec, error) {
	var s SnakeSpec
	if err := yaml.Unmarshal(snakeYAML, &s); err != nil {
		return s, fmt.Errorf("spec: unmarshal snake.yaml: %w", err)
	}
	return s, nil
}

// RenderingMode returns the named rendering mode from the specification.
func (s SnakeSpec) RenderingMode(name string) (RenderingMode, bool) {
	for _, mode := range s.Rendering.Modes {
		if mode.Name == name {
			return mode, true
		}
	}
	return RenderingMode{}, false
}

// NextRenderingMode returns the mode following name in the spec-defined order.
func (s SnakeSpec) NextRenderingMode(name string) (RenderingMode, bool) {
	for i, mode := range s.Rendering.Modes {
		if mode.Name == name {
			return s.Rendering.Modes[(i+1)%len(s.Rendering.Modes)], true
		}
	}
	return RenderingMode{}, false
}

// SpeedDuration returns the configured interval for a renderer, difficulty,
// and movement axis.
func (s SnakeSpec) SpeedDuration(mode, speed string, vertical bool) time.Duration {
	rendering, ok := s.RenderingMode(mode)
	if !ok {
		return 0
	}
	directions := rendering.SpeedsMS
	speeds := directions.Horizontal
	if vertical {
		speeds = directions.Vertical
	}
	switch speed {
	case "Easy":
		return time.Duration(speeds.Easy) * time.Millisecond
	case "Hard":
		return time.Duration(speeds.Hard) * time.Millisecond
	default:
		return time.Duration(speeds.Normal) * time.Millisecond
	}
}
