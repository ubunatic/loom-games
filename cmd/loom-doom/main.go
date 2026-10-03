package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"loom-games/internal/doom"
	"loom-games/internal/spec"
)

func main() {
	if err := execute(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func execute(args []string, out io.Writer) error {
	var mode, renderMode, colorMode, scaleMode, wad, shim string
	var fps int
	var debug bool
	root := &cobra.Command{Use: "loom-doom", Short: "Play Doom in Chocolate Doom or render its live framebuffer in the terminal", SilenceUsage: true, SilenceErrors: true, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if mode != "choco" && mode != "terminal" && mode != "hybrid" && mode != "capture" {
			return fmt.Errorf("invalid --mode %q: expected choco, terminal, hybrid, or capture", mode)
		}
		if renderMode != "half" && renderMode != "quad" && renderMode != "six" {
			return fmt.Errorf("invalid --render-mode %q: expected half, quad, or six", renderMode)
		}
		if scaleMode != "scaled" && scaleMode != "safe" && scaleMode != "fullwidth" {
			return fmt.Errorf("invalid --scale %q: expected scaled, safe, or fullwidth", scaleMode)
		}
		if fps < 1 || fps > 240 {
			return fmt.Errorf("--fps must be between 1 and 240")
		}
		switch doom.ColorMode(colorMode) {
		case doom.ColorTrueColor, doom.ColorGray256, doom.ColorGray16, doom.ColorMono:
		default:
			return fmt.Errorf("invalid --color/--palette %q: expected truecolor, gray256, gray16, or mono", colorMode)
		}
		loaded, err := spec.LoadDoomSpec()
		if err != nil {
			return err
		}
		if wad != "" {
			wad, err = doom.ResolveIWAD(wad, loaded.IWADs)
			if err != nil {
				return err
			}
		}
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		runner := doom.Runner{Mode: mode, WAD: wad, Shim: shim, Stdout: os.Stderr, Stderr: os.Stderr}
		if mode == "terminal" || mode == "capture" {
			runner.Env = []string{"SDL_VIDEODRIVER=dummy", "SDL_RENDER_DRIVER=software"}
		}
		return doom.RunSession(ctx, runner, doom.Renderer{Out: os.Stdout, Mode: doom.RenderMode(renderMode), Color: doom.ColorMode(colorMode), Scale: doom.ScaleMode(scaleMode), Debug: debug}, fps)
	}}
	root.SetOut(out)
	root.Long = root.Short + "\n\nTerminal hotkeys: F12 cycles no HUD -> simple -> full -> no HUD; Shift-F12 hides immediately; F11 cycles row rendering mode (full-incremental, full, incremental). Full HUD reports changed-row percentage and capture/read/render/write timing. r/R cycle half -> quad -> six; v/V cycle viewport (scaled -> fullwidth -> safe); c/C cycle truecolor -> gray256 -> gray16 -> mono; m/M toggle mouse capture (SDL3 capture: m grabs again); i/I toggle render info; F10, q/Q or Ctrl-C quit. Capture mode uses SDL3's transparent display-bounds surface when libSDL3.so.0 is available and otherwise falls back to SDL2. Ctrl+G releases the grab; focus loss also releases. Ctrl+Q/F10 in the grabber quit the app. --debug shows the info bar from startup, including the selected capture backend and live helper, grab, focus, relative mouse, event counters, and controls. In terminal mode WASD, arrows, Space, Enter, Esc, Tab, 1-7, Y/N and modifiers go to Doom; s/S is gameplay input. Hybrid mode injects terminal mouse input and uses native window keyboard input. Capture mode raises its surface and requests input focus for desktop cursor hiding and fine-grained mouse steering."
	root.SetArgs(args)
	root.Flags().StringVar(&mode, "mode", "hybrid", "native window (choco), headless capture (terminal), native window and terminal (hybrid), or OS input capture surface (capture)")
	root.Flags().IntVar(&fps, "fps", 35, "terminal frame rate")
	root.Flags().BoolVar(&debug, "debug", false, "show the info bar from startup, including capture backend and diagnostics")
	root.Flags().StringVar(&renderMode, "render-mode", "six", "terminal pixel grouping: half, quad, or six")
	root.Flags().StringVar(&scaleMode, "scale", string(doom.ScaleScaled), "viewport scaling: scaled, safe, or fullwidth")
	root.Flags().StringVar(&colorMode, "color", string(doom.ColorTrueColor), "terminal palette: truecolor, gray256, gray16, or mono")
	root.Flags().StringVar(&colorMode, "palette", string(doom.ColorTrueColor), "alias for --color")
	root.Flags().StringVar(&wad, "wad", "", "IWAD path or known name")
	root.Flags().StringVar(&shim, "shim", "", "path to libloomdoom.so capture shim")
	for _, completion := range []struct {
		flag    string
		choices []string
	}{
		{"mode", []string{"choco\tNative Chocolate Doom window", "terminal\tHeadless capture in the terminal", "hybrid\tNative window and terminal", "capture\tOS input capture surface with cursor hiding and fine mouse steering"}},
		{"render-mode", []string{"half\tHalf-block pixels", "quad\tQuadrant-block pixels", "six\tSextant-block pixels"}},
		{"scale", []string{"scaled\tProportionally scaled viewport", "safe\tFixed integer-scaled safe display", "fullwidth\tStretch horizontally to full terminal width"}},
		{"color", []string{"truecolor\tFull RGB", "gray256\t256 luminance levels", "gray16\t16 grayscale shades", "mono\tDithered black and white"}},
		{"palette", []string{"truecolor\tFull RGB", "gray256\t256 luminance levels", "gray16\t16 grayscale shades", "mono\tDithered black and white"}},
		{"wad", nil},
	} {
		choices := completion.choices
		if completion.flag == "wad" {
			loaded, err := spec.LoadDoomSpec()
			if err != nil {
				return err
			}
			for _, entry := range loaded.IWADs {
				choices = append(choices, entry.Name+"\tIWAD")
			}
		}
		if err := root.RegisterFlagCompletionFunc(completion.flag, func(_ *cobra.Command, _ []string, prefix string) ([]string, cobra.ShellCompDirective) {
			var matches []string
			for _, choice := range choices {
				if strings.HasPrefix(choice, prefix) {
					matches = append(matches, choice)
				}
			}
			if completion.flag == "wad" {
				return matches, cobra.ShellCompDirectiveDefault
			}
			return matches, cobra.ShellCompDirectiveNoFileComp
		}); err != nil {
			return err
		}
	}
	if err := root.MarkFlagFilename("shim", "so"); err != nil {
		return err
	}
	// Keep completion visible even though the game has no other subcommands.
	root.InitDefaultCompletionCmd("completion")
	completionCmd, _, err := root.Find([]string{"completion"})
	if err != nil {
		return err
	}
	completionCmd.ValidArgs = []string{"bash", "zsh", "fish", "powershell"}
	completionCmd.Args = cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs)
	completionCmd.RunE = func(_ *cobra.Command, args []string) error {
		return fmt.Errorf("unsupported completion shell %q: expected bash, zsh, fish, or powershell", args[0])
	}
	wadCmd := &cobra.Command{Use: "wad", Short: "Manage Doom IWAD files", Args: cobra.NoArgs}
	wadCmd.AddCommand(&cobra.Command{Use: "fetch <name>", Short: "Download and verify a known IWAD", Args: cobra.ExactArgs(1), RunE: func(_ *cobra.Command, args []string) error {
		loaded, err := spec.LoadDoomSpec()
		if err != nil {
			return err
		}
		for _, entry := range loaded.IWADs {
			if entry.Name == args[0] {
				dir := filepath.Join(os.Getenv("HOME"), ".local", "share", "games", "doom")
				path, err := doom.FetchIWAD(entry, http.DefaultClient, dir)
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(out, path)
				return err
			}
		}
		return fmt.Errorf("unknown IWAD %q", args[0])
	}}, &cobra.Command{Use: "list", Short: "List known IWADs and installed paths", Args: cobra.NoArgs, RunE: func(_ *cobra.Command, _ []string) error {
		loaded, err := spec.LoadDoomSpec()
		if err != nil {
			return err
		}
		locations := doom.IWADLocations(loaded.IWADs)
		for _, entry := range loaded.IWADs {
			path, ok := locations[entry.Name]
			if !ok {
				path = "not installed (loom-doom wad fetch " + entry.Name + ")"
			}
			if _, err := fmt.Fprintf(out, "%s\t%s\t%s\n", entry.Name, entry.File, path); err != nil {
				return err
			}
		}
		return nil
	}})
	root.AddCommand(wadCmd)
	return root.Execute()
}
