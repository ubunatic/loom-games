package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"loom-games/internal/doom"
)

func main() {
	if err := execute(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func execute(args []string, out io.Writer) error {
	var mode, renderMode, wad string
	var fps int
	root := &cobra.Command{Use: "loom-doom", Short: "Play Doom in Chocolate Doom or render its live framebuffer in the terminal", SilenceUsage: true, SilenceErrors: true, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if mode != "choco" && mode != "terminal" && mode != "hybrid" {
			return fmt.Errorf("invalid --mode %q: expected choco, terminal, or hybrid", mode)
		}
		if renderMode != "half" && renderMode != "quad" && renderMode != "six" {
			return fmt.Errorf("invalid --render-mode %q: expected half, quad, or six", renderMode)
		}
		if fps < 1 || fps > 240 {
			return fmt.Errorf("--fps must be between 1 and 240")
		}
		if mode == "choco" {
			return (doom.Runner{WAD: wad, Stdout: os.Stdout, Stderr: os.Stderr}).Run(context.Background())
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		reader, err := doom.OpenSHM()
		if err != nil {
			return fmt.Errorf("open capture stream: %w (build and run with libloomdoom.so)", err)
		}
		defer reader.Close()
		if mode == "terminal" {
			return (doom.Renderer{Out: os.Stdout, Mode: doom.RenderMode(renderMode)}).Run(ctx.Done(), reader, fps)
		}
		runnerCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		runErr := make(chan error, 1)
		go func() { runErr <- (doom.Runner{WAD: wad, Stdout: os.Stdout, Stderr: os.Stderr}).Run(runnerCtx) }()
		renderErr := (doom.Renderer{Out: os.Stdout, Mode: doom.RenderMode(renderMode)}).Run(ctx.Done(), reader, fps)
		cancel()
		childErr := <-runErr
		if renderErr != nil {
			return renderErr
		}
		return childErr
	}}
	root.SetOut(out)
	root.SetArgs(args)
	root.Flags().StringVar(&mode, "mode", "hybrid", "run chocolate doom (choco), render existing SHM (terminal), or both (hybrid)")
	root.Flags().IntVar(&fps, "fps", 35, "terminal frame rate")
	root.Flags().StringVar(&renderMode, "render-mode", "half", "terminal pixel grouping: half, quad, or six")
	root.Flags().StringVar(&wad, "wad", "", "IWAD file to load")
	return root.Execute()
}
