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
	goomengine "github.com/ubunatic/goom/engine"
	"ubunatic.com/loom-games/internal/doom"
	"ubunatic.com/loom-games/internal/spec"
)

func main() {
	if err := execute(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func execute(args []string, out io.Writer) error {
	loaded, err := spec.LoadDoomSpec()
	if err != nil {
		return err
	}
	var mode, engine, renderMode, colorMode, scaleMode, clearMode, wad, shim string
	var fps int
	var debug bool
	root := &cobra.Command{Use: "loom-doom", Short: "Play Doom in the terminal (goom) or in Chocolate Doom", SilenceUsage: true, SilenceErrors: true, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		engine, mode := resolveEngine(engine, mode, loaded.Runtime.Mode.Default, cmd.Flags().Changed("mode"))
		if !contains(loaded.Runtime.Mode.ChoiceNames(), mode) {
			return fmt.Errorf("invalid --mode %q: expected %s", mode, strings.Join(loaded.Runtime.Mode.ChoiceNames(), ", "))
		}
		if !contains(loaded.Runtime.RenderMode.ChoiceNames(), renderMode) {
			return fmt.Errorf("invalid --render-mode %q: expected %s", renderMode, strings.Join(loaded.Runtime.RenderMode.ChoiceNames(), ", "))
		}
		if !contains(loaded.Runtime.ClearMode.ChoiceNames(), clearMode) {
			return fmt.Errorf("invalid --clear-mode %q: expected %s", clearMode, strings.Join(loaded.Runtime.ClearMode.ChoiceNames(), ", "))
		}
		if !contains(loaded.Runtime.Scale.ChoiceNames(), scaleMode) {
			return fmt.Errorf("invalid --scale %q: expected %s", scaleMode, strings.Join(loaded.Runtime.Scale.ChoiceNames(), ", "))
		}
		if fps < loaded.Runtime.FPS.Minimum || fps > loaded.Runtime.FPS.Maximum {
			return fmt.Errorf("--fps must be between %d and %d", loaded.Runtime.FPS.Minimum, loaded.Runtime.FPS.Maximum)
		}
		if !contains(loaded.Runtime.Palette.ChoiceNames(), colorMode) {
			return fmt.Errorf("invalid --color/--palette %q: expected %s", colorMode, strings.Join(loaded.Runtime.Palette.ChoiceNames(), ", "))
		}
		if wad != "" {
			wad, err = doom.ResolveIWAD(wad, loaded.IWADs)
			if err != nil {
				return err
			}
		}
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		// Doom writes startup diagnostics to both streams. Leave Runner's output
		// writers unset so os/exec discards them instead of corrupting the game view.
		if engine != "chocolate" && engine != doom.EngineGoom {
			return fmt.Errorf("invalid --engine %q: expected chocolate or goom", engine)
		}
		runner := doom.Runner{Mode: mode, WAD: wad, Shim: shim}
		if engine == doom.EngineGoom {
			if mode != "terminal" && mode != "capture" {
				return fmt.Errorf("--engine goom has no window: use --mode terminal or capture")
			}
			runner.Engine = engine
		}
		if mode == "terminal" || mode == "capture" {
			runner.Env = []string{"SDL_VIDEODRIVER=dummy", "SDL_RENDER_DRIVER=software"}
		}
		return doom.RunSession(ctx, runner, doom.Renderer{Out: os.Stdout, Mode: doom.RenderMode(renderMode), Color: doom.ColorMode(colorMode), Scale: doom.ScaleMode(scaleMode), ClearMode: clearMode, Debug: debug}, fps)
	}}
	root.SetOut(out)
	root.Long = root.Short + "\n\n" + doomHelp(loaded)
	root.SetArgs(args)
	root.Flags().StringVar(&mode, "mode", "", choiceFlagUsage(loaded.Runtime.Mode)+" (default: capture with goom, "+loaded.Runtime.Mode.Default+" with chocolate)")
	root.Flags().StringVar(&engine, "engine", "", "game engine: goom (built in; terminal and capture mode) or chocolate (default: goom, chocolate for window modes)")
	root.Flags().IntVar(&fps, "fps", loaded.Runtime.FPS.Default, fmt.Sprintf("engine and terminal frame rate (%d..%d)", loaded.Runtime.FPS.Minimum, loaded.Runtime.FPS.Maximum))
	root.Flags().BoolVar(&debug, "debug", false, "show the info bar from startup, including capture backend and diagnostics")
	root.Flags().StringVar(&renderMode, "render-mode", loaded.Runtime.RenderMode.Default, choiceFlagUsage(loaded.Runtime.RenderMode))
	root.Flags().StringVar(&clearMode, "clear-mode", loaded.Runtime.ClearMode.Default, choiceFlagUsage(loaded.Runtime.ClearMode))
	root.Flags().StringVar(&scaleMode, "scale", loaded.Runtime.Scale.Default, choiceFlagUsage(loaded.Runtime.Scale))
	root.Flags().StringVar(&colorMode, "color", loaded.Runtime.Palette.Default, choiceFlagUsage(loaded.Runtime.Palette))
	root.Flags().StringVar(&colorMode, "palette", loaded.Runtime.Palette.Default, "alias for --color")
	root.Flags().StringVar(&wad, "wad", "", "IWAD path or known name")
	root.Flags().StringVar(&shim, "shim", "", "path to libloomdoom.so capture shim")
	for _, completion := range []struct {
		flag    string
		choices []string
	}{
		{"mode", choiceCompletions(loaded.Runtime.Mode)},
		{"render-mode", choiceCompletions(loaded.Runtime.RenderMode)},
		{"clear-mode", choiceCompletions(loaded.Runtime.ClearMode)},
		{"scale", choiceCompletions(loaded.Runtime.Scale)},
		{"color", choiceCompletions(loaded.Runtime.Palette)},
		{"palette", choiceCompletions(loaded.Runtime.Palette)},
		{"wad", nil},
	} {
		choices := completion.choices
		if completion.flag == "wad" {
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
	// Keep completion visible next to the other subcommands.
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
	root.AddCommand(setupCommand(root, out))
	// The goom engine has its own flags and runs as our subprocess.
	root.AddCommand(&cobra.Command{Use: doom.EngineCommand, Short: "Run the built-in goom engine", Hidden: true, DisableFlagParsing: true, RunE: func(_ *cobra.Command, args []string) error {
		return goomengine.Run(args)
	}})
	return root.Execute()
}

// resolveEngine fills the unset engine and mode. goom is the default engine,
// but has no window, so a window mode picks Chocolate Doom.
func resolveEngine(engine, mode, defaultMode string, modeSet bool) (string, string) {
	if engine == "" {
		engine = doom.EngineGoom
		if modeSet && mode != "terminal" && mode != "capture" {
			engine = "chocolate"
		}
	}
	if !modeSet {
		mode = "capture"
		if engine != doom.EngineGoom {
			mode = defaultMode
		}
	}
	return engine, mode
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func choiceFlagUsage(choice spec.DoomChoiceSpec) string {
	options := make([]string, 0, len(choice.Options))
	for _, option := range choice.Options {
		options = append(options, option.Name+" ("+option.Description+")")
	}
	return strings.Join(options, "; ")
}

func choiceCompletions(choice spec.DoomChoiceSpec) []string {
	values := make([]string, 0, len(choice.Options))
	for _, option := range choice.Options {
		values = append(values, option.Name+"\t"+option.Description)
	}
	return values
}

func doomHelp(config spec.DoomSpec) string {
	action := func(name string) string { return config.BindingLabel(name) }
	return fmt.Sprintf("Terminal hotkeys: %s cycles no HUD -> simple -> full -> no HUD; %s hides immediately; %s cycles row update modes (full-incremental -> full -> incremental). Full HUD reports changed-row percentage and capture/read/render/write timing. %s cycles %s; %s cycles viewport (%s); %s cycles %s; %s toggles mouse capture (SDL3 capture: %s grabs again); %s toggles render info; %s quit. Capture mode uses SDL3's transparent display-bounds surface when libSDL3.so.0 is available and otherwise falls back to SDL2. %s releases the grab; focus loss also releases. Capture-helper quit keys are %s. --debug shows the info bar from startup, including the selected capture backend and live helper, grab, focus, relative mouse, event counters, and controls. In terminal mode WASD, arrows, Space, Enter, Esc, Tab, 1-7, Y/N and modifiers go to Doom; s/S is gameplay input. Hybrid mode injects terminal mouse input and uses native window keyboard input. Capture mode raises its surface and requests input focus for desktop cursor hiding and fine-grained mouse steering.",
		action("hud_cycle"), action("hud_hide"), action("render_toggle"),
		action("render_mode_cycle"), strings.Join(config.Runtime.RenderMode.ChoiceNames(), " -> "),
		action("scale_cycle"), strings.Join(config.Runtime.Scale.ChoiceNames(), " -> "),
		action("palette_cycle"), strings.Join(config.Runtime.Palette.ChoiceNames(), " -> "),
		action("mouse_toggle"), config.PrimaryBindingLabel("mouse_toggle"), action("info_toggle"),
		action("quit"), action("grab_release"), action("capture_quit"))
}
