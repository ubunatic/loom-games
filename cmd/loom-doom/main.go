package main

import (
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
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		runner := doom.Runner{WAD: wad, Stdout: os.Stderr, Stderr: os.Stderr}
		if mode == "terminal" {
			runner.Env = []string{"SDL_VIDEODRIVER=dummy", "SDL_RENDER_DRIVER=software"}
		}
		return doom.RunSession(ctx, runner, doom.Renderer{Out: os.Stdout, Mode: doom.RenderMode(renderMode)}, fps)
	}}
	root.SetOut(out)
	root.SetArgs(args)
	root.Flags().StringVar(&mode, "mode", "hybrid", "native window (choco), headless capture (terminal), or native window and terminal (hybrid)")
	root.Flags().IntVar(&fps, "fps", 35, "terminal frame rate")
	root.Flags().StringVar(&renderMode, "render-mode", "half", "terminal pixel grouping: half, quad, or six")
	root.Flags().StringVar(&wad, "wad", "", "IWAD file to load")
	return root.Execute()
}
