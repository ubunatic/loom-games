package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	goomengine "github.com/ubunatic/goom/engine"
	"golang.org/x/term"
	"ubunatic.com/loom-games/internal/doom"
	"ubunatic.com/loom-games/internal/spec"
)

func main() {
	if err := execute(os.Args[1:], os.Stdout); err != nil {
		reportError(os.Stderr, err)
		os.Exit(1)
	}
}

// reportError prints err, unless the terminal stopped taking output: stderr is
// that same terminal, and printing could keep the process from exiting.
func reportError(stderr io.Writer, err error) {
	if !errors.Is(err, doom.ErrTerminalStalled) {
		fmt.Fprintln(stderr, err)
	}
}

func sessionSignalContext(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
}

// runGoomEngine invokes the built-in goom engine; tests override it so they
// never touch the hardcoded /dev/shm/loom_doom_shm framebuffer.
var runGoomEngine = goomengine.Run

func execute(args []string, out io.Writer) error {
	loaded, err := spec.LoadDoomSpec()
	if err != nil {
		return err
	}
	var mode, engine, renderMode, colorMode, scaleMode, clearMode, wad, shim string
	var fps int
	var debug bool
	var nativeHUD bool
	var spaceShoots bool
	root := &cobra.Command{Use: "loom-doom", Short: "Play Doom in the terminal (goom) or in Chocolate Doom", SilenceUsage: true, SilenceErrors: true, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		ssh, forwarded, modeSet := sshSession(), forwardedDisplay(), cmd.Flags().Changed("mode")
		engine, mode := resolveEngine(engine, mode, loaded.Runtime.Mode.Default, modeSet, ssh, forwarded)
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
		} else if _, found, ok := doom.FindDefaultIWAD(loaded.IWADs); ok {
			wad = found
		}
		ctx, stop := sessionSignalContext(cmd.Context())
		defer stop()
		// Doom writes startup diagnostics to both streams. Leave Runner's output
		// writers unset so os/exec discards them instead of corrupting the game view.
		if engine != "chocolate" && engine != doom.EngineGoom {
			return fmt.Errorf("invalid --engine %q: expected chocolate or goom", engine)
		}
		runner := doom.Runner{Mode: mode, WAD: wad, Shim: shim}
		var nativeResize bool
		if engine == doom.EngineGoom {
			if mode != "terminal" && mode != "capture" {
				return fmt.Errorf("--engine goom has no window: use --mode terminal or capture")
			}
			runner.Engine = engine
			runner.FullView = nativeHUD
			nativeResize = true
			if cols, rows, err := term.GetSize(int(os.Stdout.Fd())); err == nil && cols > 0 && rows > 0 {
				sx, sy := doom.CellSubpixels(doom.RenderMode(renderMode))
				runner.Width = min(max(cols*sx, 64), 2048)
				runner.Height = min(max(rows*sy, 48), 2048)
			}
		}
		if mode == "terminal" || mode == "capture" {
			runner.Env = []string{"SDL_VIDEODRIVER=dummy", "SDL_RENDER_DRIVER=software"}
		}
		renderer := doom.Renderer{Out: os.Stdout, Mode: doom.RenderMode(renderMode), Color: doom.ColorMode(colorMode), Scale: doom.ScaleMode(scaleMode), ClearMode: clearMode, Debug: debug, NativeHUD: nativeHUD, NativeResize: nativeResize, SpaceShoots: spaceShoots}
		applySSH(&renderer, loaded.HUD.InfoBar, mode, modeSet, ssh, forwarded)
		err = doom.RunSession(ctx, runner, renderer, fps)
		if err != nil && renderer.Notice != "" && !errors.Is(err, doom.ErrTerminalStalled) {
			// The game may have ended before it drew the notice row.
			fmt.Fprintln(cmd.ErrOrStderr(), renderer.Notice)
		}
		return err
	}}
	root.SetOut(out)
	root.Long = root.Short + "\n\n" + doomHelp(loaded)
	root.SetArgs(args)
	root.Flags().StringVar(&mode, "mode", "", choiceFlagUsage(loaded.Runtime.Mode)+" (default: capture with goom, terminal with goom over SSH without waypipe, "+loaded.Runtime.Mode.Default+" with chocolate)")
	root.Flags().StringVar(&engine, "engine", "", "game engine: goom (built in; terminal and capture mode) or chocolate (default: goom, chocolate for window modes)")
	root.Flags().IntVar(&fps, "fps", loaded.Runtime.FPS.Default, fmt.Sprintf("engine and terminal frame rate (%d..%d)", loaded.Runtime.FPS.Minimum, loaded.Runtime.FPS.Maximum))
	root.Flags().BoolVar(&spaceShoots, "space-shoots", loaded.Controls.TerminalPlay.SpaceShoots, "terminal mode: Space fires during play instead of using")
	root.Flags().BoolVar(&debug, "debug", false, "show the info bar from startup, including capture backend and diagnostics")
	root.Flags().BoolVar(&nativeHUD, "native-hud", false, "render the native sextant status bar (also enabled via LOOM_DOOM_NATIVE_HUD=1)")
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
				path = "not installed (" + doom.IWADInstallHint(entry) + ")"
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
		if fdStr := os.Getenv(doom.ParentFDEnv); fdStr != "" {
			_ = os.Unsetenv(doom.ParentFDEnv)
			if fd, err := strconv.Atoi(fdStr); err == nil && fd >= 3 {
				doom.StartParentWatcher(fd)
			}
		}
		if lockStr := os.Getenv(doom.FrameLockFDEnv); lockStr != "" {
			_ = os.Unsetenv(doom.FrameLockFDEnv)
			if fd, err := strconv.Atoi(lockStr); err == nil && fd >= 3 {
				// Keep the inherited lock fd open for this engine's lifetime
				// so an orphan blocks new goom sessions, but don't leak it to
				// grandchildren.
				syscall.CloseOnExec(fd)
			}
		}
		if !hasFlag(args, "iwad") {
			if _, path, ok := doom.FindDefaultIWAD(loaded.IWADs); ok {
				args = append([]string{"-iwad", path}, args...)
			}
		}
		err := runGoomEngine(args)
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		if err != nil && strings.Contains(err.Error(), "no IWAD found") {
			return fmt.Errorf("%w; run loom-doom setup", err)
		}
		return err
	}})
	return root.Execute()
}

func hasFlag(args []string, name string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if arg == "-"+name || arg == "--"+name ||
			strings.HasPrefix(arg, "-"+name+"=") || strings.HasPrefix(arg, "--"+name+"=") {
			return true
		}
	}
	return false
}

// sshSession reports whether this process was started from an SSH login.
func sshSession() bool {
	return os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != ""
}

// resolveEngine fills the unset engine and mode. goom is the default engine,
// but has no window, so a window mode picks Chocolate Doom. Over SSH goom
// defaults to terminal mode unless a display is forwarded: the capture window
// would open on this machine, not on the player's.
// waypipeDisplay is the socket name waypipe gives the display it forwards,
// unless --display is set: "wayland-" and ten random letters or digits
// (waypipe src/main.rs, get_rand_tag). A compositor's own name is "wayland-"
// and a small number, so one exported by a shell profile does not match. Any
// other name may be this machine's, and is not counted as forwarded.
var waypipeDisplay = regexp.MustCompile(`^wayland-[A-Za-z0-9]{10}$`)

// forwardedDisplay reports whether windows opened here appear on the player's
// computer. It only means something in an SSH session.
func forwardedDisplay() bool { return waypipeDisplay.MatchString(os.Getenv("WAYLAND_DISPLAY")) }

// applySSH tells the renderer what an SSH session changes.
func applySSH(renderer *doom.Renderer, info spec.HUDInfoBarSpec, mode string, modeSet, ssh, forwarded bool) {
	renderer.SSH = ssh
	if ssh && !forwarded && mode == "terminal" {
		renderer.Hint = info.SSHWaypipeHint
	}
	if !ssh || mode != "capture" {
		return
	}
	switch {
	case !modeSet:
		renderer.CaptureFallback = info.SSHCaptureFallbackNotice
	case !forwarded:
		renderer.Notice = info.SSHCaptureNotice
	}
}

func resolveEngine(engine, mode, defaultMode string, modeSet, ssh, forwarded bool) (string, string) {
	if engine == "" {
		engine = doom.EngineGoom
		if modeSet && mode != "terminal" && mode != "capture" {
			engine = "chocolate"
		}
	}
	if !modeSet {
		mode = "capture"
		if ssh && !forwarded {
			mode = "terminal"
		}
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
	return fmt.Sprintf(`First run: loom-doom setup

Game keys:  WASD/arrows move, Space use, Ctrl fire, 1-7 weapons, Esc menu
            In terminal mode during play: %s fire, %s use
            --space-shoots makes Space fire instead of use
Mouse:      %s releases it, %s grabs or releases it
View:       %s render mode, %s scaling, %s colors, %s HUD, %s info bar
Quit:       %s (in terminal mode during play: %s, or Esc for the menu first)
View keys and %s work in capture mode once the mouse is released.

All keys and modes: https://codeberg.org/ubunatic/loom-games/src/branch/main/docs/LoomDoom.md`,
		strings.Join(config.Controls.TerminalPlay.Fire, "/"), strings.Join(config.Controls.TerminalPlay.Use, "/"),
		action("grab_release"), action("mouse_toggle"),
		action("render_mode_cycle"), action("scale_cycle"), action("palette_cycle"), action("hud_cycle"), action("info_toggle"),
		action("quit"), action("quit_in_game"), config.PrimaryBindingLabel("mouse_toggle"))
}
