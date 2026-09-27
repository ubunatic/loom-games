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
	Grid struct {
		Width  int `yaml:"width"`
		Height int `yaml:"height"`
	} `yaml:"grid"`
	Rendering struct {
		Mode string `yaml:"mode"`
	} `yaml:"rendering"`
	SpeedsMS struct {
		Easy   int `yaml:"easy"`
		Normal int `yaml:"normal"`
		Hard   int `yaml:"hard"`
	} `yaml:"speeds_ms"`
	Scores struct {
		PointsPerFood int `yaml:"points_per_food"`
	} `yaml:"scores"`
	Symbols struct {
		SnakeHeadUp    string `yaml:"snake_head_up"`
		SnakeHeadDown  string `yaml:"snake_head_down"`
		SnakeHeadLeft  string `yaml:"snake_head_left"`
		SnakeHeadRight string `yaml:"snake_head_right"`
		SnakeBody      string `yaml:"snake_body"`
		Food           string `yaml:"food"`
	} `yaml:"symbols"`
	UI struct {
		Title              string `yaml:"title"`
		Tagline            string `yaml:"tagline"`
		KeysLegendTitle    string `yaml:"keys_legend_title"`
		KeysLegendGameplay string `yaml:"keys_legend_gameplay"`
		KeysLegendGameOver string `yaml:"keys_legend_gameover"`
	} `yaml:"ui"`
}

// LoadSnakeSpec loads and parses the embedded snake specification.
func LoadSnakeSpec() (SnakeSpec, error) {
	var s SnakeSpec
	if err := yaml.Unmarshal(snakeYAML, &s); err != nil {
		return s, fmt.Errorf("spec: unmarshal snake.yaml: %w", err)
	}
	return s, nil
}

// SpeedDuration returns the duration for the given difficulty speed name.
func (s SnakeSpec) SpeedDuration(speed string) time.Duration {
	switch speed {
	case "Easy":
		return time.Duration(s.SpeedsMS.Easy) * time.Millisecond
	case "Hard":
		return time.Duration(s.SpeedsMS.Hard) * time.Millisecond
	default:
		return time.Duration(s.SpeedsMS.Normal) * time.Millisecond
	}
}
