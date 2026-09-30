package main

import (
	"fmt"
	"io"
	"os"

	"codeberg.org/ubunatic/loom"
	"github.com/spf13/cobra"

	"loom-games/internal/snake"
	"loom-games/internal/spec"
	"loom-games/internal/storage"
	"loom-games/internal/tui"
)

func main() {
	if err := execute(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func execute(args []string, out io.Writer) error {
	root := &cobra.Command{
		Use:           "snake",
		Short:         "Snake - Classic arcade terminal game powered by Loom TUI",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGame()
		},
	}
	root.Version = Version
	root.SetOut(out)
	root.SetArgs(args)
	return root.Execute()
}

func runGame() error {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		return fmt.Errorf("load snake spec: %w", err)
	}

	highScore := storage.LoadHighScore()
	engine := snake.NewEngine(s, highScore)
	selectedDifficulty := storage.LoadDifficulty(s.Difficulty.Default, s.DifficultyNames())
	if difficulty, ok := snake.ParseDifficulty(selectedDifficulty); ok {
		engine.SetDifficulty(difficulty)
	}
	widget := tui.NewGameWidget(s, engine)

	pane, err := loom.New(22)
	if err != nil {
		return fmt.Errorf("init loom pane: %w", err)
	}
	defer pane.Close()
	pane.Metrics = &loom.RenderMetrics{}
	widget.SetRenderMetrics(pane.Metrics)

	if err := pane.Run(widget); err != nil {
		return fmt.Errorf("game loop: %w", err)
	}

	return nil
}
