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
	Grid              Dimension `yaml:"grid"`
	InitialBodyLength int       `yaml:"initial_body_length"`
	Difficulty        struct {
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
	Symbols SnakeSymbols `yaml:"symbols"`
	UI      struct {
		Title                       string               `yaml:"title"`
		Tagline                     string               `yaml:"tagline"`
		CLIShort                    string               `yaml:"cli_short"`
		KeysLegendTitle             string               `yaml:"keys_legend_title"`
		KeysLegendGameplay          string               `yaml:"keys_legend_gameplay"`
		KeysLegendGameOver          string               `yaml:"keys_legend_gameover"`
		DifficultyHint              string               `yaml:"difficulty_hint"`
		TitleStartPrompt            string               `yaml:"title_start_prompt"`
		HighScoreTitleLabel         string               `yaml:"high_score_title_label"`
		GameOverDialogTitle         string               `yaml:"game_over_dialog_title"`
		GameOverDialogFallbackTitle string               `yaml:"game_over_dialog_fallback_title"`
		GameOverBestLabel           string               `yaml:"game_over_best_label"`
		GameOverPlayAgain           string               `yaml:"game_over_play_again"`
		GameOverQuit                string               `yaml:"game_over_quit"`
		GameOverActionsCompact      string               `yaml:"game_over_actions_compact"`
		UnknownDifficultyError      string               `yaml:"unknown_difficulty_error"`
		SettingsTitle               string               `yaml:"settings_title"`
		SettingsDifficulty          string               `yaml:"settings_difficulty"`
		SettingsChooseHelp          string               `yaml:"settings_choose_help"`
		SettingsSaveHelp            string               `yaml:"settings_save_help"`
		SettingsCancelHelp          string               `yaml:"settings_cancel_help"`
		SettingsSaveError           string               `yaml:"settings_save_error"`
		FPSLabel                    string               `yaml:"fps_label"`
		FPSUnavailable              string               `yaml:"fps_unavailable"`
		ScoreLabel                  string               `yaml:"score_label"`
		HighScoreLabel              string               `yaml:"high_score_label"`
		SpeedLabel                  string               `yaml:"speed_label"`
		PausedLabel                 string               `yaml:"paused_label"`
		GameOverLabel               string               `yaml:"game_over_label"`
		ScoreLabelShort             string               `yaml:"score_label_short"`
		HighScoreLabelShort         string               `yaml:"high_score_label_short"`
		SpeedLabelShort             string               `yaml:"speed_label_short"`
		SettingsWidth               int                  `yaml:"settings_width"`
		SettingsHeight              int                  `yaml:"settings_height"`
		FPSDecimals                 int                  `yaml:"fps_decimals"`
		Layout                      SnakeUILayout        `yaml:"layout"`
		Theme                       map[string]StyleSpec `yaml:"theme"`
	} `yaml:"ui"`
	Controls struct {
		QuitGlobal          []string `yaml:"quit_global"`
		Quit                []string `yaml:"quit"`
		Start               []string `yaml:"start"`
		Pause               []string `yaml:"pause"`
		Restart             []string `yaml:"restart"`
		MoveUp              []string `yaml:"move_up"`
		MoveDown            []string `yaml:"move_down"`
		MoveLeft            []string `yaml:"move_left"`
		MoveRight           []string `yaml:"move_right"`
		ToggleRenderingMode []string `yaml:"toggle_rendering_mode"`
		OpenSettings        []string `yaml:"open_settings"`
		SettingsPrevious    []string `yaml:"settings_previous"`
		SettingsNext        []string `yaml:"settings_next"`
		SettingsConfirm     []string `yaml:"settings_confirm"`
		SettingsCancel      []string `yaml:"settings_cancel"`
	} `yaml:"controls"`
}

// SnakeSymbols contains glyphs emitted by the Snake game and its terminal UI.
type SnakeSymbols struct {
	SnakeHeadUp          string `yaml:"snake_head_up"`
	SnakeHeadDown        string `yaml:"snake_head_down"`
	SnakeHeadLeft        string `yaml:"snake_head_left"`
	SnakeHeadRight       string `yaml:"snake_head_right"`
	SnakeBodyFullCell    string `yaml:"snake_body_full_cell"`
	HalfBlockUpper       string `yaml:"half_block_upper"`
	HalfBlockLower       string `yaml:"half_block_lower"`
	BrailleBase          string `yaml:"braille_base"`
	MenuMarker           string `yaml:"menu_marker"`
	KeyUp                string `yaml:"key_up"`
	KeyDown              string `yaml:"key_down"`
	KeyLeft              string `yaml:"key_left"`
	KeyRight             string `yaml:"key_right"`
	SettingsPreviousMark string `yaml:"settings_previous_marker"`
	SettingsNextMark     string `yaml:"settings_next_marker"`
	Truncation           string `yaml:"truncation"`
}

// SnakeUILayout defines the spec-owned content placement and pane dimensions.
type SnakeUILayout struct {
	ContentWidth       int `yaml:"content_width"`
	ContentHeight      int `yaml:"content_height"`
	TitleX             int `yaml:"title_x"`
	TitleY             int `yaml:"title_y"`
	TaglineY           int `yaml:"tagline_y"`
	DifficultyLabelY   int `yaml:"difficulty_label_y"`
	DifficultyOptionsY int `yaml:"difficulty_options_y"`
	StartPromptY       int `yaml:"start_prompt_y"`
	DifficultyHintY    int `yaml:"difficulty_hint_y"`
	SettingsErrorY     int `yaml:"settings_error_y"`
	HighScoreY         int `yaml:"high_score_y"`
	GameOverWidth      int `yaml:"game_over_width"`
	GameOverHeight     int `yaml:"game_over_height"`
}

// StyleSpec defines a terminal palette entry without depending on Loom types.
type StyleSpec struct {
	FG   int  `yaml:"fg"`
	BG   *int `yaml:"bg"`
	Bold bool `yaml:"bold"`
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

// DifficultySpeeds maps spec-defined difficulty names to movement intervals in milliseconds.
type DifficultySpeeds map[string]int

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
		Rendering struct {
			Modes []RenderingMode `yaml:"modes"`
		} `yaml:"rendering"`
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
	for _, mode := range specShape.Rendering.Modes {
		for _, direction := range []struct {
			name   string
			speeds DifficultySpeeds
		}{
			{name: "horizontal", speeds: mode.SpeedsMS.Horizontal},
			{name: "vertical", speeds: mode.SpeedsMS.Vertical},
		} {
			for name := range names {
				if _, ok := direction.speeds[name]; !ok {
					return fmt.Errorf("rendering mode %q is missing %s speed for difficulty %q", mode.Name, direction.name, name)
				}
			}
			for name := range direction.speeds {
				if _, ok := names[name]; !ok {
					return fmt.Errorf("rendering mode %q has %s speed for unknown difficulty %q", mode.Name, direction.name, name)
				}
			}
		}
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

// DifficultyOption returns the spec-defined option named name.
func (s SnakeSpec) DifficultyOption(name string) (DifficultyOption, bool) {
	for _, option := range s.Difficulty.Options {
		if option.Name == name {
			return option, true
		}
	}
	return DifficultyOption{}, false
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
	return time.Duration(speeds[speed]) * time.Millisecond
}
