package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"ubunatic.com/loom-games/internal/doom"
	"ubunatic.com/loom-games/internal/spec"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == doom.EngineCommand {
		os.Exit(2)
	}
	dir, err := os.MkdirTemp("", "loom-doom-cmd-test-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "create test frame dir: %v\n", err)
		os.Exit(1)
	}
	// Do not overwrite an explicit LOOM_DOOM_FRAME_SHM passed to a test helper subprocess.
	if os.Getenv(doom.FrameSHMEnv) == "" {
		if err := os.Setenv(doom.FrameSHMEnv, filepath.Join(dir, "default_frame.shm")); err != nil {
			_ = os.RemoveAll(dir)
			fmt.Fprintf(os.Stderr, "set %s: %v\n", doom.FrameSHMEnv, err)
			os.Exit(1)
		}
	}
	// Never let a test invoke the real goom engine, which hardcodes /dev/shm/loom_doom_shm.
	runGoomEngine = func(args []string) error {
		return fmt.Errorf("test guard: real goomengine.Run blocked (args=%v)", args)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestHelpAndFlagValidation(t *testing.T) {
	var out bytes.Buffer
	if err := execute([]string{"--help"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"--mode", "--fps", "--debug", "--render-mode", "--scale", "--color", "--palette", "--wad", "--shim", "35", "completion", "m/M", "F12", "Ctrl+Q", "F10", "c/C", "i/I", "q/Q", "Ctrl-C"} {
		if !strings.Contains(out.String(), flag) {
			t.Errorf("missing %s in help", flag)
		}
	}
	if !strings.Contains(out.String(), `(default "six")`) {
		t.Errorf("expected render-mode default six in help: %s", out.String())
	}
	if !strings.Contains(out.String(), `(default "scaled")`) {
		t.Errorf("expected scale default scaled in help: %s", out.String())
	}
	for _, args := range [][]string{{"--mode=bad"}, {"--render-mode=bad"}, {"--scale=bad"}, {"--scale="}, {"--color=bad"}, {"--palette=bad"}, {"--color="}, {"--fps=0"}, {"--fps=241"}, {"unexpected"}} {
		if err := execute(args, &out); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestChoiceCompletionsComeFromEmbeddedSpec(t *testing.T) {
	loaded, err := spec.LoadDoomSpec()
	if err != nil {
		t.Fatal(err)
	}
	var help bytes.Buffer
	if err := execute([]string{"--help"}, &help); err != nil {
		t.Fatal(err)
	}
	for _, defaultValue := range []string{
		loaded.Runtime.Mode.Default,
		loaded.Runtime.RenderMode.Default,
		loaded.Runtime.Scale.Default,
		loaded.Runtime.Palette.Default,
		fmt.Sprint(loaded.Runtime.FPS.Default),
	} {
		if !strings.Contains(help.String(), defaultValue) {
			t.Errorf("CLI help omits embedded default %q", defaultValue)
		}
	}
	for _, tc := range []struct {
		flag   string
		choice spec.DoomChoiceSpec
	}{
		{"mode", loaded.Runtime.Mode},
		{"render-mode", loaded.Runtime.RenderMode},
		{"scale", loaded.Runtime.Scale},
		{"color", loaded.Runtime.Palette},
		{"palette", loaded.Runtime.Palette},
	} {
		t.Run(tc.flag, func(t *testing.T) {
			var out bytes.Buffer
			if err := execute([]string{"__complete", "--" + tc.flag, ""}, &out); err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
			if got, want := lines[len(lines)-1], fmt.Sprintf(":%d", cobra.ShellCompDirectiveNoFileComp); got != want {
				t.Fatalf("directive = %q, want %q", got, want)
			}
			if len(lines)-1 != len(tc.choice.Options) {
				t.Fatalf("completion output = %q, want %d options", out.String(), len(tc.choice.Options))
			}
			for i, option := range tc.choice.Options {
				value, description, ok := strings.Cut(lines[i], "\t")
				if !ok || value != option.Name || description != option.Description {
					t.Errorf("completion[%d] = %q, want %q with description %q", i, lines[i], option.Name, option.Description)
				}
			}
		})
	}
}

func TestCompletionScripts(t *testing.T) {
	for _, tc := range []struct {
		shell, marker string
	}{
		{"bash", "__start_loom-doom"},
		{"zsh", "#compdef loom-doom"},
		{"fish", "complete -c loom-doom"},
		{"powershell", "Register-ArgumentCompleter -CommandName 'loom-doom'"},
	} {
		t.Run(tc.shell, func(t *testing.T) {
			var out bytes.Buffer
			if err := execute([]string{"completion", tc.shell}, &out); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.String(), tc.marker) {
				t.Errorf("missing shell registration %q in completion script", tc.marker)
			}
		})
	}
}

func TestInvalidCompletionShell(t *testing.T) {
	for _, args := range [][]string{{"completion", "invalid"}, {"completion", "bash", "extra"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var out bytes.Buffer
			if err := execute(args, &out); err == nil {
				t.Fatalf("accepted %v", args)
			}
		})
	}
}

func TestCommandAndFlagCompletion(t *testing.T) {
	for _, tc := range []struct {
		prefix, want string
	}{
		{"comp", "completion"},
		{"--mo", "--mode"},
		{"--render", "--render-mode"},
		{"--sc", "--scale"},
		{"--wa", "--wad"},
		{"--shi", "--shim"},
		{"--col", "--color"},
		{"--pal", "--palette"},
	} {
		t.Run(tc.prefix, func(t *testing.T) {
			var out bytes.Buffer
			if err := execute([]string{"__complete", tc.prefix}, &out); err != nil {
				t.Fatal(err)
			}
			for _, line := range strings.Split(out.String(), "\n") {
				value, _, _ := strings.Cut(line, "\t")
				if value == tc.want {
					return
				}
			}
			t.Fatalf("missing %q in completions: %q", tc.want, out.String())
		})
	}
}

func TestFlagValueCompletion(t *testing.T) {
	for _, tc := range []struct {
		name      string
		args      []string
		want      []string
		directive cobra.ShellCompDirective
		described bool
	}{
		{"mode", []string{"--mode", ""}, []string{"choco", "terminal", "hybrid", "capture"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"mode prefix", []string{"--mode", "te"}, []string{"terminal"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"mode capture prefix", []string{"--mode", "ca"}, []string{"capture"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"mode equals", []string{"--mode=hy"}, []string{"hybrid"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"mode unknown", []string{"--mode", "bad"}, nil, cobra.ShellCompDirectiveNoFileComp, true},
		{"render mode", []string{"--render-mode", ""}, []string{"half", "quad", "six"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"render prefix", []string{"--render-mode", "q"}, []string{"quad"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"render equals", []string{"--render-mode=si"}, []string{"six"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"render unknown", []string{"--render-mode", "bad"}, nil, cobra.ShellCompDirectiveNoFileComp, true},
		{"scale", []string{"--scale", ""}, []string{"scaled", "safe", "fullwidth"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"scale prefix", []string{"--scale", "sa"}, []string{"safe"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"scale equals", []string{"--scale=fu"}, []string{"fullwidth"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"scale unknown", []string{"--scale", "bad"}, nil, cobra.ShellCompDirectiveNoFileComp, true},
		{"color", []string{"--color", ""}, []string{"truecolor", "gray256", "gray16", "mono"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"palette", []string{"--palette", ""}, []string{"truecolor", "gray256", "gray16", "mono"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"color prefix", []string{"--color", "gray"}, []string{"gray256", "gray16"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"palette equals", []string{"--palette=mo"}, []string{"mono"}, cobra.ShellCompDirectiveNoFileComp, true},
		{"color unknown", []string{"--color", "bad"}, nil, cobra.ShellCompDirectiveNoFileComp, true},
		{"wad", []string{"--wad", ""}, []string{"doom1", "freedoom1", "freedoom2"}, cobra.ShellCompDirectiveDefault, true},
		{"wad name prefix", []string{"--wad", "doom"}, []string{"doom1"}, cobra.ShellCompDirectiveDefault, true},
		{"shim", []string{"--shim", ""}, []string{"so"}, cobra.ShellCompDirectiveFilterFileExt, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := execute(append([]string{"__complete"}, tc.args...), &out); err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
			if got, want := lines[len(lines)-1], fmt.Sprintf(":%d", tc.directive); got != want {
				t.Fatalf("directive = %q, want %q; output: %q", got, want, out.String())
			}
			var values []string
			for _, line := range lines[:len(lines)-1] {
				value, description, ok := strings.Cut(line, "\t")
				if tc.described && (!ok || description == "") {
					t.Errorf("missing description for %q", value)
				}
				values = append(values, value)
			}
			if !slices.Equal(values, tc.want) {
				t.Errorf("values = %v, want %v", values, tc.want)
			}
		})
	}
}

func TestRootStillRunsGame(t *testing.T) {
	// A missing shim proves dispatch reaches the game without launching Doom.
	t.Chdir(t.TempDir())
	t.Setenv("DOOMWADDIR", testIWADDir(t, "doom1.wad"))
	t.Setenv("LOOM_DOOM_SHIM", filepath.Join(t.TempDir(), "missing.so"))
	for _, args := range [][]string{{"--engine=chocolate"}, {"--engine=chocolate", "--mode=terminal", "--render-mode=six", "--fps=60"}, {"--engine=chocolate", "--mode=capture", "--debug"}} {
		var out bytes.Buffer
		err := execute(args, &out)
		if err == nil || !strings.Contains(err.Error(), "capture shim") {
			t.Errorf("execute(%v) = %v, want game startup error", args, err)
		}
	}
}

func TestExplicitShimFlag(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DOOMWADDIR", testIWADDir(t, "doom1.wad"))
	var out bytes.Buffer
	err := execute([]string{"--engine=chocolate", "--shim=" + filepath.Join(t.TempDir(), "missing.so")}, &out)
	if err == nil || !strings.Contains(err.Error(), "capture shim") {
		t.Fatalf("execute(--shim=missing.so) = %v, want capture shim error", err)
	}
}

func TestColorFlagAliases(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DOOMWADDIR", testIWADDir(t, "doom1.wad"))
	t.Setenv("LOOM_DOOM_SHIM", filepath.Join(t.TempDir(), "missing.so"))
	for _, flag := range []string{"--color", "--palette"} {
		for _, mode := range []string{"truecolor", "gray256", "gray16", "mono"} {
			var out bytes.Buffer
			err := execute([]string{"--engine=chocolate", flag + "=" + mode}, &out)
			if err == nil || !strings.Contains(err.Error(), "capture shim") {
				t.Errorf("%s=%s: %v, want game startup error", flag, mode, err)
			}
		}
	}
	// Both flag names address the same value; the last occurrence wins.
	for _, args := range [][]string{{"--color=bad", "--palette=mono"}, {"--palette=bad", "--color=gray16"}} {
		var out bytes.Buffer
		if err := execute(append([]string{"--engine=chocolate"}, args...), &out); err == nil || !strings.Contains(err.Error(), "capture shim") {
			t.Errorf("alias order %v: %v", args, err)
		}
	}
}

func TestScaleFlags(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DOOMWADDIR", testIWADDir(t, "doom1.wad"))
	t.Setenv("LOOM_DOOM_SHIM", filepath.Join(t.TempDir(), "missing.so"))
	for _, scale := range []string{"scaled", "safe", "fullwidth"} {
		var out bytes.Buffer
		err := execute([]string{"--engine=chocolate", "--scale=" + scale}, &out)
		if err == nil || !strings.Contains(err.Error(), "capture shim") {
			t.Errorf("--scale=%s: %v, want game startup error", scale, err)
		}
	}
}

func TestResolveEngine(t *testing.T) {
	for _, tc := range []struct {
		engine, mode         string
		modeSet, ssh         bool
		wantEngine, wantMode string
		forwarded            bool
	}{
		{"", "", false, false, "goom", "capture", false},
		{"", "terminal", true, false, "goom", "terminal", false},
		{"", "hybrid", true, false, "chocolate", "hybrid", false},
		{"", "", true, false, "chocolate", "", false},
		{"chocolate", "", false, false, "chocolate", "default", false},
		{"goom", "choco", true, false, "goom", "choco", false},
		// Over SSH the capture window would open on the wrong machine.
		{"", "", false, true, "goom", "terminal", false},
		{"goom", "", false, true, "goom", "terminal", false},
		{"chocolate", "", false, true, "chocolate", "default", false},
		{"", "capture", true, true, "goom", "capture", false},
		{"", "hybrid", true, true, "chocolate", "hybrid", false},
		// A forwarded display puts the capture window on the player's computer.
		{"", "", false, true, "goom", "capture", true},
		{"", "terminal", true, true, "goom", "terminal", true},
		{"chocolate", "", false, true, "chocolate", "default", true},
	} {
		engine, mode := resolveEngine(tc.engine, tc.mode, "default", tc.modeSet, tc.ssh, tc.forwarded)
		if engine != tc.wantEngine || mode != tc.wantMode {
			t.Errorf("resolveEngine(%q, %q, %v, ssh=%v, forwarded=%v) = %q, %q", tc.engine, tc.mode, tc.modeSet, tc.ssh, tc.forwarded, engine, mode)
		}
	}
}

func TestForwardedDisplay(t *testing.T) {
	for display, want := range map[string]bool{
		"":                         false,
		"wayland-0":                false,
		"wayland-1":                false,
		"wayland-custom":           false,
		"/run/user/1000/wayland-0": false,
		"wayland-Ab3dEf9hIj":       true,
		"wayland-Ab3dEf9hIj0":      false,
	} {
		t.Setenv("WAYLAND_DISPLAY", display)
		if got := forwardedDisplay(); got != want {
			t.Errorf("forwardedDisplay(%q) = %v", display, got)
		}
	}
}

func TestApplySSH(t *testing.T) {
	loaded, err := spec.LoadDoomSpec()
	if err != nil {
		t.Fatal(err)
	}
	info := loaded.HUD.InfoBar
	for _, tc := range []struct {
		mode                    string
		modeSet, ssh, forwarded bool
		notice, fallback, hint  string
	}{
		{"capture", false, false, false, "", "", ""},
		{"capture", true, false, true, "", "", ""},
		{"capture", true, true, false, info.SSHCaptureNotice, "", ""},
		{"capture", true, true, true, "", "", ""},
		{"capture", false, true, true, "", info.SSHCaptureFallbackNotice, ""},
		{"terminal", false, true, false, "", "", info.SSHWaypipeHint},
		{"terminal", true, true, true, "", "", ""},
		{"terminal", true, false, false, "", "", ""},
	} {
		var r doom.Renderer
		applySSH(&r, info, tc.mode, tc.modeSet, tc.ssh, tc.forwarded)
		if r.SSH != tc.ssh || r.Notice != tc.notice || r.CaptureFallback != tc.fallback || r.Hint != tc.hint {
			t.Errorf("applySSH(%+v) = notice %q, fallback %q, hint %q", tc, r.Notice, r.CaptureFallback, r.Hint)
		}
	}
}

func TestSSHSession(t *testing.T) {
	for _, tc := range []struct {
		connection, tty string
		want            bool
	}{{"", "", false}, {"198.51.100.1 1 198.51.100.2 22", "", true}, {"", "/dev/pts/1", true}} {
		t.Setenv("SSH_CONNECTION", tc.connection)
		t.Setenv("SSH_TTY", tc.tty)
		if got := sshSession(); got != tc.want {
			t.Errorf("sshSession(%q, %q) = %v", tc.connection, tc.tty, got)
		}
	}
}

func testIWADDir(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("not-a-wad"), 0600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestEngineAndRootIWADResolution(t *testing.T) {
	origSystem := doom.SystemIWADDirs
	doom.SystemIWADDirs = nil
	t.Cleanup(func() { doom.SystemIWADDirs = origSystem })
	origRunGoom := runGoomEngine
	runGoomEngine = func(args []string) error {
		if hasFlag(args, "h") {
			return nil
		}
		for i := 0; i < len(args)-1; i++ {
			if args[i] == "-iwad" {
				return errors.New("fake goom iwad: " + args[i+1])
			}
		}
		if _, err := os.Stat("doom1.wad"); err == nil {
			return errors.New("fake goom cwd iwad: doom1.wad")
		}
		return errors.New("no IWAD found")
	}
	t.Cleanup(func() { runGoomEngine = origRunGoom })
	t.Run("missing IWAD names setup", func(t *testing.T) {
		t.Chdir(t.TempDir())
		t.Setenv("HOME", t.TempDir())
		t.Setenv("DOOMWADDIR", "")
		var out bytes.Buffer
		err := execute([]string{"engine", "-nosound"}, &out)
		if err == nil || !strings.Contains(err.Error(), "loom-doom setup") {
			t.Errorf("execute(engine -nosound) = %v, want loom-doom setup error", err)
		}
	})
	t.Run("engine -h works without IWAD", func(t *testing.T) {
		t.Chdir(t.TempDir())
		t.Setenv("HOME", t.TempDir())
		t.Setenv("DOOMWADDIR", "")
		var out bytes.Buffer
		if err := execute([]string{"engine", "-h"}, &out); err != nil {
			t.Fatalf("execute(engine -h) = %v, want nil", err)
		}
	})
	t.Run("doom2 beats doom1 and setup keeps it", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		dir := testIWADDir(t, "doom1.wad")
		want := filepath.Join(dir, "doom2.wad")
		if err := os.WriteFile(want, []byte("not-a-wad"), 0600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("DOOMWADDIR", dir)
		var setupOut bytes.Buffer
		if err := execute([]string{"setup", "--dry-run", "--no-packages", "--no-shell"}, &setupOut); err != nil {
			t.Fatalf("setup --dry-run: %v", err)
		}
		if !strings.Contains(setupOut.String(), "wad: found doom2 at "+want) || strings.Contains(setupOut.String(), "downloading") {
			t.Fatalf("setup output = %q, want doom2 found without download", setupOut.String())
		}
		var out bytes.Buffer
		err := execute([]string{"engine", "-nosound"}, &out)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("execute(engine -nosound) = %v, want doom2.wad", err)
		}
	})
	t.Run("uppercase DOOM.WAD found", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		dir := testIWADDir(t, "DOOM.WAD")
		want := filepath.Join(dir, "DOOM.WAD")
		t.Setenv("DOOMWADDIR", dir)
		var out bytes.Buffer
		err := execute([]string{"engine", "-nosound"}, &out)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("execute(engine -nosound) = %v, want DOOM.WAD", err)
		}
	})
	t.Run("cwd WAD still found by goom", func(t *testing.T) {
		cwd := t.TempDir()
		t.Chdir(cwd)
		t.Setenv("HOME", t.TempDir())
		t.Setenv("DOOMWADDIR", "")
		if err := os.WriteFile(filepath.Join(cwd, "doom1.wad"), []byte("not-a-wad"), 0600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		err := execute([]string{"engine", "-nosound"}, &out)
		if err == nil || strings.Contains(err.Error(), "no IWAD found") || strings.Contains(err.Error(), "loom-doom setup") {
			t.Fatalf("execute(engine -nosound) = %v, want goom to pick up cwd doom1.wad", err)
		}
		if !strings.Contains(err.Error(), "doom1.wad") {
			t.Fatalf("execute(engine -nosound) = %v, want error referencing doom1.wad", err)
		}
	})
	t.Run("DOOMWADDIR doom1 reaches engine", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		dir := testIWADDir(t, "doom1.wad")
		t.Setenv("DOOMWADDIR", dir)
		var out bytes.Buffer
		err := execute([]string{"engine", "-nosound"}, &out)
		if err == nil || strings.Contains(err.Error(), "no IWAD found") {
			t.Fatalf("execute(engine -nosound) = %v, expected goom to receive resolved -iwad", err)
		}
		if !strings.Contains(err.Error(), filepath.Join(dir, "doom1.wad")) {
			t.Fatalf("execute(engine -nosound) = %v, want error referencing resolved doom1.wad", err)
		}
	})
	t.Run("HOME freedoom1 reaches engine and setup", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("DOOMWADDIR", "")
		dir := filepath.Join(home, ".local", "share", "games", "doom")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(dir, "freedoom1.wad")
		if err := os.WriteFile(want, []byte("not-a-wad"), 0600); err != nil {
			t.Fatal(err)
		}
		var setupOut bytes.Buffer
		if err := execute([]string{"setup", "--dry-run", "--no-packages", "--no-shell"}, &setupOut); err != nil {
			t.Fatalf("setup --dry-run: %v", err)
		}
		if !strings.Contains(setupOut.String(), "wad: found freedoom1 at "+want) {
			t.Fatalf("setup output = %q, want freedoom1 at %s", setupOut.String(), want)
		}
		var out bytes.Buffer
		err := execute([]string{"engine", "-nosound"}, &out)
		if err == nil || strings.Contains(err.Error(), "no IWAD found") {
			t.Fatalf("execute(engine -nosound) = %v, expected goom to receive resolved freedoom1.wad", err)
		}
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("execute(engine -nosound) = %v, want error referencing %s", err, want)
		}
	})
	t.Run("explicit -iwad respected", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		t.Setenv("DOOMWADDIR", "")
		explicit := filepath.Join(t.TempDir(), "custom.wad")
		var out bytes.Buffer
		err := execute([]string{"engine", "-iwad", explicit, "-nosound"}, &out)
		if err == nil || strings.Contains(err.Error(), "loom-doom setup") || !strings.Contains(err.Error(), explicit) {
			t.Fatalf("execute(engine -iwad custom) = %v, want explicit path used", err)
		}
	})
	t.Run("hasFlag", func(t *testing.T) {
		for _, tc := range []struct {
			args []string
			want bool
		}{
			{[]string{"-nosound"}, false},
			{[]string{"-iwad", "a.wad"}, true},
			{[]string{"--iwad=a.wad"}, true},
			{[]string{"-iwad=a.wad"}, true},
			{[]string{"--", "-iwad", "a.wad"}, false},
		} {
			if got := hasFlag(tc.args, "iwad"); got != tc.want {
				t.Errorf("hasFlag(%v, iwad) = %v, want %v", tc.args, got, tc.want)
			}
		}
	})
}

func TestWadListInstallHints(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("DOOMWADDIR", "")
	var out bytes.Buffer
	if err := execute([]string{"wad", "list"}, &out); err != nil {
		t.Fatalf("wad list: %v", err)
	}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		switch {
		case strings.HasPrefix(line, "doom1\t"):
			if !strings.Contains(line, "loom-doom wad fetch doom1") {
				t.Errorf("doom1 line = %q, want wad fetch hint", line)
			}
		case strings.HasPrefix(line, "freedoom1\t"), strings.HasPrefix(line, "freedoom2\t"):
			if !strings.Contains(line, "Freedoom package") || strings.Contains(line, "wad fetch") {
				t.Errorf("freedoom line = %q, want Freedoom package hint without wad fetch", line)
			}
		}
	}
}

func TestReportErrorSkipsStalledTerminal(t *testing.T) {
	var out strings.Builder
	reportError(&out, errors.Join(doom.ErrTerminalStalled, errors.New("other")))
	if out.Len() != 0 {
		t.Fatalf("printed to a stalled terminal: %q", out.String())
	}
	reportError(&out, errors.New("boom"))
	if out.String() != "boom\n" {
		t.Fatalf("reportError = %q", out.String())
	}
}
