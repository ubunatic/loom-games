package main

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"ubunatic.com/loom"

	"ubunatic.com/loom-games/internal/snake"
	"ubunatic.com/loom-games/internal/spec"
	"ubunatic.com/loom-games/internal/storage"
	"ubunatic.com/loom-games/internal/tui"
)

func main() {
	if err := execute(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func execute(args []string, out io.Writer) error {
	s, err := spec.LoadSnakeSpec()
	if err != nil {
		return fmt.Errorf("load snake spec: %w", err)
	}
	root := &cobra.Command{
		Use:           "snake",
		Short:         s.UI.CLIShort,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGame(s)
		},
	}
	root.Version = Version
	root.SetOut(out)
	root.SetArgs(args)
	return root.Execute()
}

func runGame(s spec.SnakeSpec) error {
	highScore := storage.LoadHighScore()
	engine := snake.NewEngine(s, highScore)
	selectedDifficulty := storage.LoadDifficulty(s.Difficulty.Default, s.DifficultyNames())
	if _, ok := s.DifficultyOption(selectedDifficulty); ok {
		engine.SetDifficulty(snake.Difficulty(selectedDifficulty))
	}
	widget := tui.NewGameWidget(s, engine)

	pane, err := loom.New(s.UI.Layout.ContentHeight)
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
