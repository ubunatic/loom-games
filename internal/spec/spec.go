package spec

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"gopkg.in/yaml.v3"
)

//go:embed snake.yaml
var snakeYAML []byte

//go:embed snake.schema.json
var snakeSchemaJSON []byte

//go:embed doom.yaml
var doomYAML []byte

//go:embed doom.schema.json
var doomSchemaJSON []byte

// DoomSpec holds the parsed configuration from spec/doom.yaml.
type DoomSpec struct {
	HUD struct {
		Background HUDBackgroundSpec `yaml:"background"`
	} `yaml:"hud"`
	IWADs []IWADSpec `yaml:"iwads"`
}

// IWADSpec describes an installable or system-provided Doom IWAD.
type IWADSpec struct {
	Name string `yaml:"name"`
	File string `yaml:"file"`
	SHA1 string `yaml:"sha1"`
	Size int64  `yaml:"size"`
	URL  string `yaml:"url"`
	Gzip bool   `yaml:"gzip"`
}

// HUDBackgroundSpec controls frame dimming and panel blending behind HUD text.
type HUDBackgroundSpec struct {
	Dim     float64 `yaml:"dim"`
	Opacity float64 `yaml:"opacity"`
	Panel   []int   `yaml:"panel"`
}

// LoadDoomSpec loads and validates the embedded Doom specification.
func LoadDoomSpec() (DoomSpec, error) {
	var s DoomSpec
	if err := validateDoomYAML(doomYAML); err != nil {
		return s, fmt.Errorf("spec: validate doom.yaml: %w", err)
	}
	if err := yaml.Unmarshal(doomYAML, &s); err != nil {
		return s, fmt.Errorf("spec: unmarshal doom.yaml: %w", err)
	}
	seen := map[string]bool{}
	for _, entry := range s.IWADs {
		if entry.Name == "" || entry.File == "" || seen[entry.Name] {
			return s, fmt.Errorf("spec: invalid or duplicate IWAD name %q", entry.Name)
		}
		seen[entry.Name] = true
	}
	return s, nil
}

func validateDoomYAML(data []byte) error {
	var instance any
	if err := yaml.Unmarshal(data, &instance); err != nil {
		return fmt.Errorf("unmarshal YAML: %w", err)
	}
	instanceJSON, err := json.Marshal(instance)
	if err != nil {
		return fmt.Errorf("convert YAML to JSON: %w", err)
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(doomSchemaJSON, &schema); err != nil {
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

// SnakeSpec holds the parsed configuration from spec/snake.yaml.
type SnakeSpec struct {
	Grid       Dimension `yaml:"grid"`
	Difficulty struct {
		Default string             `yaml:"default"`
		Options []DifficultyOption `yaml:"options"`
	} `yaml:"difficulty"`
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
		Title               string `yaml:"title"`
		Tagline             string `yaml:"tagline"`
		KeysLegendTitle     string `yaml:"keys_legend_title"`
		KeysLegendGameplay  string `yaml:"keys_legend_gameplay"`
		KeysLegendGameOver  string `yaml:"keys_legend_gameover"`
		DifficultyHint      string `yaml:"difficulty_hint"`
		TitleStartPrompt    string `yaml:"title_start_prompt"`
		HighScoreTitleLabel string `yaml:"high_score_title_label"`
		SettingsTitle       string `yaml:"settings_title"`
		SettingsDifficulty  string `yaml:"settings_difficulty"`
		SettingsChooseHelp  string `yaml:"settings_choose_help"`
		SettingsSaveHelp    string `yaml:"settings_save_help"`
		SettingsCancelHelp  string `yaml:"settings_cancel_help"`
		SettingsSaveError   string `yaml:"settings_save_error"`
		FPSLabel            string `yaml:"fps_label"`
		FPSUnavailable      string `yaml:"fps_unavailable"`
		ScoreLabel          string `yaml:"score_label"`
		HighScoreLabel      string `yaml:"high_score_label"`
		SpeedLabel          string `yaml:"speed_label"`
		PausedLabel         string `yaml:"paused_label"`
		GameOverLabel       string `yaml:"game_over_label"`
		ScoreLabelShort     string `yaml:"score_label_short"`
		HighScoreLabelShort string `yaml:"high_score_label_short"`
		SpeedLabelShort     string `yaml:"speed_label_short"`
		SettingsWidth       int    `yaml:"settings_width"`
		SettingsHeight      int    `yaml:"settings_height"`
		FPSDecimals         int    `yaml:"fps_decimals"`
	} `yaml:"ui"`
	Controls struct {
		ToggleRenderingMode []string `yaml:"toggle_rendering_mode"`
		OpenSettings        []string `yaml:"open_settings"`
		SettingsPrevious    []string `yaml:"settings_previous"`
		SettingsNext        []string `yaml:"settings_next"`
		SettingsConfirm     []string `yaml:"settings_confirm"`
		SettingsCancel      []string `yaml:"settings_cancel"`
	} `yaml:"controls"`
}

// DifficultyOption defines a spec-provided difficulty choice and its title shortcut.
type DifficultyOption struct {
	Name  string `yaml:"name"`
	Label string `yaml:"label"`
	Key   string `yaml:"key"`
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
	if err := validateSnakeYAML(snakeYAML); err != nil {
		return s, fmt.Errorf("spec: validate snake.yaml: %w", err)
	}
	if err := yaml.Unmarshal(snakeYAML, &s); err != nil {
		return s, fmt.Errorf("spec: unmarshal snake.yaml: %w", err)
	}
	return s, nil
}

func validateSnakeYAML(data []byte) error {
	var instance any
	if err := yaml.Unmarshal(data, &instance); err != nil {
		return fmt.Errorf("unmarshal YAML: %w", err)
	}
	instanceJSON, err := json.Marshal(instance)
	if err != nil {
		return fmt.Errorf("convert YAML to JSON: %w", err)
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(snakeSchemaJSON, &schema); err != nil {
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
	if err := resolved.Validate(value); err != nil {
		return err
	}
	var specShape struct {
		Difficulty struct {
			Default string             `yaml:"default"`
			Options []DifficultyOption `yaml:"options"`
		} `yaml:"difficulty"`
	}
	if err := yaml.Unmarshal(data, &specShape); err != nil {
		return fmt.Errorf("decode difficulty settings: %w", err)
	}
	defaultFound := false
	names := make(map[string]struct{}, len(specShape.Difficulty.Options))
	keys := make(map[string]struct{}, len(specShape.Difficulty.Options))
	for _, option := range specShape.Difficulty.Options {
		if _, exists := names[option.Name]; exists {
			return fmt.Errorf("duplicate difficulty option %q", option.Name)
		}
		if _, exists := keys[option.Key]; exists {
			return fmt.Errorf("duplicate difficulty key %q", option.Key)
		}
		names[option.Name] = struct{}{}
		keys[option.Key] = struct{}{}
		if option.Name == specShape.Difficulty.Default {
			defaultFound = true
		}
	}
	if !defaultFound {
		return fmt.Errorf("difficulty default %q is not in options", specShape.Difficulty.Default)
	}
	return nil
}

// DifficultyNames returns the spec-defined values accepted by user config.
func (s SnakeSpec) DifficultyNames() []string {
	names := make([]string, 0, len(s.Difficulty.Options))
	for _, option := range s.Difficulty.Options {
		names = append(names, option.Name)
	}
	return names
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
