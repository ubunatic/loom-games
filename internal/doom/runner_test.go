package doom

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestRunnerHelper(t *testing.T) {
	path := os.Getenv("LOOM_DOOM_TEST_OUTPUT")
	if path == "" {
		return
	}
	if os.Getenv("LOOM_DOOM_TEST_ENV") == "1" {
		if err := os.WriteFile(path, []byte(os.Getenv("SDL_VIDEODRIVER")+"\n"+os.Getenv("SDL_RENDER_DRIVER")), 0600); err != nil {
			os.Exit(3)
		}
		os.Exit(0)
	}
	if os.Getenv("LOOM_DOOM_TEST_WAIT") == "1" {
		signal.Ignore(syscall.SIGTERM)
		if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
			os.Exit(3)
		}
		for {
			time.Sleep(time.Hour)
		}
	}
	data := os.Getenv("LD_PRELOAD") + "\n" + strings.Join(os.Args, "\n")
	for i, arg := range os.Args {
		if arg == "-extraconfig" && i+1 < len(os.Args) {
			config, err := os.ReadFile(os.Args[i+1])
			if err != nil || os.WriteFile(path+".cfg", config, 0600) != nil {
				os.Exit(3)
			}
			break
		}
	}
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		os.Exit(3)
	}
	os.Exit(0)
}

func TestRunnerModeEnvironment(t *testing.T) {
	for _, mode := range []string{"choco", "terminal", "hybrid", "capture"} {
		t.Run(mode, func(t *testing.T) {
			r, path := testRunner(t)
			r.Mode = mode
			r.Env = append(r.Env, "LOOM_DOOM_TEST_ENV=1", "SDL_VIDEODRIVER=x11", "SDL_RENDER_DRIVER=opengl")
			if err := r.Run(context.Background()); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			want := "x11\nopengl"
			if mode == "terminal" || mode == "capture" {
				want = "dummy\nsoftware"
			}
			if string(data) != want {
				t.Fatalf("mode %s environment %q, want %q", mode, data, want)
			}
		})
	}
}

func testRunner(t *testing.T) (Runner, string) {
	t.Helper()
	dir := t.TempDir()
	shim := filepath.Join(dir, "shim.so")
	if err := os.WriteFile(shim, nil, 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "output")
	return Runner{Binary: bin, Shim: shim, Args: []string{"-test.run=^TestRunnerHelper$", "--"}, Env: []string{"LOOM_DOOM_TEST_OUTPUT=" + out}}, out
}

func TestRunnerPreloadAndWAD(t *testing.T) {
	r, path := testRunner(t)
	// The Go test helper accepts unknown Doom flags after its -- delimiter.
	r.Args = append(r.Args, "-iwad", "test.wad")
	if err := r.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), r.Shim+"\n") || !strings.Contains(string(b), "-iwad\ntest.wad") {
		t.Fatalf("child environment/args: %q", b)
	}
}

func TestRunnerTerminalGeometry(t *testing.T) {
	for _, tc := range []struct {
		name      string
		inherited string
		env       []string
		args      []string
		preserved []string
		terminal  bool
	}{
		{name: "terminal mode", env: []string{"SDL_VIDEODRIVER=dummy", "SDL_RENDER_DRIVER=software"}, terminal: true},
		{name: "inherited dummy", inherited: "dummy", terminal: true},
		{name: "dummy overrides desktop", inherited: "x11", env: []string{"SDL_VIDEODRIVER=dummy"}, terminal: true},
		{name: "desktop overrides dummy", inherited: "dummy", env: []string{"SDL_VIDEODRIVER=x11"}},
		{name: "cleared dummy", inherited: "dummy", env: []string{"SDL_VIDEODRIVER="}},
		{name: "last override wins", env: []string{"SDL_VIDEODRIVER=dummy", "SDL_VIDEODRIVER=x11"}},
		{name: "default desktop"},
		{name: "desktop geometry preserved", env: []string{"SDL_VIDEODRIVER=x11"}, args: []string{"-geometry", "1600x1200", "-width", "640", "-height", "480"}},
		{name: "dummy geometry forced", inherited: "dummy", args: []string{"-geometry", "1600x1200", "-width", "640", "-height", "480", "-warp", "1"}, preserved: []string{"-warp", "1"}, terminal: true},
		{name: "duplicate geometry forced", inherited: "dummy", args: []string{"-geometry", "640x480", "-geometry", "1600x1200", "-nosound"}, preserved: []string{"-nosound"}, terminal: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SDL_VIDEODRIVER", tc.inherited)
			r, path := testRunner(t)
			r.Env = append(r.Env, tc.env...)
			r.Args = append(r.Args, tc.args...)
			original := slices.Clone(r.Args)
			if err := r.Run(context.Background()); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			// The helper reports the preload path, executable, then child args.
			got := strings.Split(string(data), "\n")[2:]
			want := slices.Clone(original)
			if tc.terminal {
				if len(got) < 2 || got[len(got)-2] != "-extraconfig" {
					t.Fatalf("missing terminal extra config: %q", got)
				}
				configPath := got[len(got)-1]
				if _, err := os.Stat(configPath); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("temporary config not removed: %v", err)
				}
				config, err := os.ReadFile(path + ".cfg")
				if err != nil || !strings.Contains(string(config), "aspect_ratio_correct 0\n") || !strings.Contains(string(config), "novert 0\n") {
					t.Fatalf("terminal config: %q, error: %v", config, err)
				}
				got = got[:len(got)-2]
				want = slices.Clone(original[:2]) // The helper's test flag and --.
				want = append(want, tc.preserved...)
				want = append(want, "-geometry", "320x200", "-nogui")
			}
			if !slices.Equal(got, want) {
				t.Fatalf("child args: %q, want %q", got, want)
			}
			if !slices.Equal(r.Args, original) {
				t.Fatalf("runner modified caller args: %q, want %q", r.Args, original)
			}
		})
	}
}

func TestRunnerTerminalExtraConfig(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		t.Run(strconv.FormatBool(explicit), func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "chocolate-doom", "chocolate-doom.cfg")
			if err := os.MkdirAll(filepath.Dir(source), 0700); err != nil {
				t.Fatal(err)
			}
			original := "aspect_ratio_correct 1\nnovert 1\nplayer_name \"Test Player\"\naspect_ratio_correct 1\nnovert 1\n"
			if err := os.WriteFile(source, []byte(original), 0600); err != nil {
				t.Fatal(err)
			}
			r, path := testRunner(t)
			r.Mode = "terminal"
			r.Env = append(r.Env, "XDG_DATA_HOME="+dir)
			if explicit {
				r.Args = append(r.Args, "-extraconfig", source, "-extraconfig", "ignored.cfg")
				r.Env = append(r.Env, "XDG_DATA_HOME="+t.TempDir())
			}
			if err := r.Run(context.Background()); err != nil {
				t.Fatal(err)
			}
			config, err := os.ReadFile(path + ".cfg")
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(config), "aspect_ratio_correct 1") ||
				strings.Count(string(config), "aspect_ratio_correct 0") != 1 ||
				strings.Contains(string(config), "novert 1") ||
				strings.Count(string(config), "novert 0") != 1 ||
				!strings.Contains(string(config), "player_name \"Test Player\"") {
				t.Fatalf("extra settings not preserved/overridden: %q", config)
			}
			unchanged, err := os.ReadFile(source)
			if err != nil || string(unchanged) != original {
				t.Fatalf("original config changed: %q, %v", unchanged, err)
			}
			data, err := os.ReadFile(path)
			if err != nil || strings.Count(string(data), "-extraconfig\n") != 1 {
				t.Fatalf("conflicting extra config args: %q, %v", data, err)
			}
		})
	}
}

func TestRunnerTerminalNovertConfig(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "chocolate-doom", "chocolate-doom.cfg")
	if err := os.MkdirAll(filepath.Dir(source), 0700); err != nil {
		t.Fatal(err)
	}
	original := "novert 1\nsound_volume 15\n"
	if err := os.WriteFile(source, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	cfgFile, err := extraConfig(nil, []string{"XDG_DATA_HOME=" + dir}, "aspect_ratio_correct 0", "novert 0")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(cfgFile)

	data, err := os.ReadFile(cfgFile)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	if strings.Contains(content, "novert 1") {
		t.Errorf("temporary config contains novert 1: %s", content)
	}
	if strings.Count(content, "novert 0\n") != 1 {
		t.Errorf("temporary config missing or duplicate novert 0: %s", content)
	}
	if !strings.Contains(content, "sound_volume 15\n") {
		t.Errorf("temporary config did not preserve other settings: %s", content)
	}
	origAfter, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if string(origAfter) != original {
		t.Fatalf("original config file mutated: %s", origAfter)
	}
}

func TestRunnerCancellationReapsStubbornChild(t *testing.T) {
	r, path := testRunner(t)
	r.Env = append(r.Env, "LOOM_DOOM_TEST_WAIT=1")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()
	deadline := time.Now().Add(5 * time.Second)
	var pid int
	for time.Now().Before(deadline) {
		b, err := os.ReadFile(path)
		if err == nil {
			pid, _ = strconv.Atoi(string(b))
			if pid != 0 {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		if pid != 0 {
			_ = syscall.Kill(-pid, syscall.SIGKILL)
		}
		<-done
		t.Fatal("runner did not reap child")
	}
	if pid == 0 {
		t.Fatal("helper never started")
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child still exists: %v", err)
	}
}

func TestRunnerErrors(t *testing.T) {
	r, _ := testRunner(t)
	r.WAD = filepath.Join(t.TempDir(), "missing.wad")
	if err := r.Run(context.Background()); err == nil {
		t.Fatal("accepted missing IWAD")
	}
	r.WAD = ""
	r.Binary = filepath.Join(t.TempDir(), "missing")
	if err := r.Run(context.Background()); err == nil {
		t.Fatal("accepted missing executable")
	}
	r.Shim = "missing-shim.so"
	if err := r.Run(context.Background()); err == nil {
		t.Fatal("accepted missing shim")
	}
}

func TestRunnerAlreadyCanceledIsCleanExit(t *testing.T) {
	r, path := testRunner(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := r.Run(ctx); err != nil {
		t.Fatalf("cancellation reported as failure: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("canceled runner started child: %v", err)
	}
}

func TestReplaceEnv(t *testing.T) {
	got := replaceEnv([]string{"A=1", "LD_PRELOAD=old", "LD_PRELOAD=duplicate", "B=2"}, "LD_PRELOAD", "new")
	if strings.Join(got, ",") != "A=1,LD_PRELOAD=new,B=2" {
		t.Fatalf("environment: %v", got)
	}
}

func TestRunnerOutOfTreeEmbeddedShim(t *testing.T) {
	workDir := t.TempDir()
	t.Chdir(workDir)
	if _, err := os.Stat("libloomdoom.so"); err == nil {
		t.Fatal("libloomdoom.so unexpectedly exists in clean temp dir")
	}

	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)
	t.Setenv("LOOM_DOOM_SHIM", "")

	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(workDir, "output")
	privateFrame := filepath.Join(workDir, "frame.shm")
	r := Runner{
		Binary: bin,
		Args:   []string{"-test.run=^TestRunnerHelper$", "--"},
		Env:    []string{"LOOM_DOOM_TEST_OUTPUT=" + out, FrameSHMEnv + "=" + privateFrame},
	}

	if err := r.Run(context.Background()); err != nil {
		t.Fatalf("out-of-tree run failed: %v", err)
	}
	info, err := os.Stat(privateFrame)
	if err != nil {
		t.Fatalf("shim did not write to private frame path %s: %v", privateFrame, err)
	}
	if info.Size() == 0 {
		t.Fatalf("private frame path %s is empty", privateFrame)
	}

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	preload := strings.Split(string(data), "\n")[0]
	expectedCacheShim := filepath.Join(cacheDir, "loom-doom", "libloomdoom.so")
	// The loaded shim scrubs itself from LD_PRELOAD during its constructor so
	// grandchildren (such as external MIDI players) do not inherit it.
	if preload != "" {
		t.Fatalf("LD_PRELOAD = %q, want empty after shim constructor scrubs self", preload)
	}

	extracted, err := os.ReadFile(expectedCacheShim)
	if err != nil {
		t.Fatalf("read extracted shim: %v", err)
	}
	if !bytes.Equal(extracted, embeddedShim) {
		t.Fatalf("extracted shim bytes do not match embedded shim")
	}

	// Verify second run succeeds with cached shim
	if err := r.Run(context.Background()); err != nil {
		t.Fatalf("second run with cached shim failed: %v", err)
	}

	// Verify cache update if file is corrupted/changed
	if err := os.WriteFile(expectedCacheShim, []byte("corrupted"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := r.Run(context.Background()); err != nil {
		t.Fatalf("run after corrupting cache failed: %v", err)
	}
	repaired, err := os.ReadFile(expectedCacheShim)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(repaired, embeddedShim) {
		t.Fatalf("repaired shim bytes do not match embedded shim")
	}
}

func TestEnsureShimPathOrder(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	explicitShim := filepath.Join(dir, "explicit.so")
	if err := os.WriteFile(explicitShim, []byte("explicit"), 0600); err != nil {
		t.Fatal(err)
	}
	envShim := filepath.Join(dir, "env.so")
	if err := os.WriteFile(envShim, []byte("env"), 0600); err != nil {
		t.Fatal(err)
	}
	localShim := filepath.Join(dir, "libloomdoom.so")
	if err := os.WriteFile(localShim, []byte("local"), 0600); err != nil {
		t.Fatal(err)
	}

	cacheDir := filepath.Join(dir, "cache")
	t.Setenv("XDG_CACHE_HOME", cacheDir)
	t.Setenv("LOOM_DOOM_SHIM", envShim)

	// 1. Explicit r.Shim takes highest precedence
	got, err := EnsureShimPath(Runner{Shim: explicitShim})
	if err != nil || got != explicitShim {
		t.Fatalf("r.Shim priority: got %q, %v, want %q", got, err, explicitShim)
	}

	// Explicit missing shim returns error
	if _, err := EnsureShimPath(Runner{Shim: "nonexistent.so"}); err == nil {
		t.Fatal("expected error for nonexistent r.Shim")
	}

	// 2. LOOM_DOOM_SHIM takes precedence over local file
	got, err = EnsureShimPath(Runner{})
	if err != nil || got != envShim {
		t.Fatalf("LOOM_DOOM_SHIM priority: got %q, %v, want %q", got, err, envShim)
	}

	// LOOM_DOOM_SHIM in r.Env takes precedence
	rEnvShim := filepath.Join(dir, "r_env.so")
	if err := os.WriteFile(rEnvShim, []byte("r_env"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err = EnsureShimPath(Runner{Env: []string{"LOOM_DOOM_SHIM=" + rEnvShim}})
	if err != nil || got != rEnvShim {
		t.Fatalf("r.Env LOOM_DOOM_SHIM priority: got %q, %v, want %q", got, err, rEnvShim)
	}

	// Missing LOOM_DOOM_SHIM returns error
	t.Setenv("LOOM_DOOM_SHIM", "nonexistent.so")
	if _, err := EnsureShimPath(Runner{}); err == nil {
		t.Fatal("expected error for nonexistent LOOM_DOOM_SHIM")
	}
	t.Setenv("LOOM_DOOM_SHIM", "")

	// 3. Local ./libloomdoom.so takes precedence over cache extraction
	got, err = EnsureShimPath(Runner{})
	if err != nil || got != localShim {
		t.Fatalf("local ./libloomdoom.so priority: got %q, %v, want %q", got, err, localShim)
	}

	// 4. Embedded extraction when no local file exists
	if err := os.Remove(localShim); err != nil {
		t.Fatal(err)
	}
	expectedExtracted := filepath.Join(cacheDir, "loom-doom", "libloomdoom.so")
	got, err = EnsureShimPath(Runner{})
	if err != nil || got != expectedExtracted {
		t.Fatalf("extracted shim: got %q, %v, want %q", got, err, expectedExtracted)
	}
	if _, err := os.Stat(expectedExtracted); err != nil {
		t.Fatalf("extracted shim file missing: %v", err)
	}
}

func TestEnsureShimPathFallbackTempDir(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("LOOM_DOOM_SHIM", "")

	// Point XDG_CACHE_HOME to an unwritable path
	unwritable := filepath.Join(dir, "unwritable")
	if err := os.WriteFile(unwritable, []byte("file-not-dir"), 0400); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CACHE_HOME", unwritable)

	got, err := EnsureShimPath(Runner{})
	if err != nil {
		t.Fatalf("expected fallback to temp dir, got error: %v", err)
	}
	if _, err := os.Stat(got); err != nil {
		t.Fatalf("shim returned by fallback does not exist: %v", err)
	}
	if !strings.HasPrefix(got, os.TempDir()) {
		t.Fatalf("got %q, want temp fallback under %q", got, os.TempDir())
	}
}

func TestRunnerGoomSkipsShimAndConfig(t *testing.T) {
	r, path := testRunner(t)
	r.Engine, r.Mode = EngineGoom, "capture"
	r.Env = append(r.Env, "LOOM_DOOM_INPUT_SHM=/nonexistent")
	t.Setenv("LD_PRELOAD", "")
	if err := r.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), "\n") || strings.Contains(string(b), "-extraconfig") || strings.Contains(string(b), "-geometry") {
		t.Fatalf("goom child environment/args: %q", b)
	}
}

func TestRunnerGoomNeedsNoWindowMode(t *testing.T) {
	err := Runner{Engine: EngineGoom, Mode: "choco"}.Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no window") {
		t.Fatalf("got %v", err)
	}
}
