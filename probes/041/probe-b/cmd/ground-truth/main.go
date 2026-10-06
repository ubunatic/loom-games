package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"ubunatic.com/loom-games/internal/doom"
	probea "ubunatic.com/loom-games/probes/041/probe-a"
	probeb "ubunatic.com/loom-games/probes/041/probe-b"
)

const statePath = "/dev/shm/loom_doom_state_041"
const framePath = "/dev/shm/loom_doom_shm"

type sample struct {
	Index  int           `json:"index"`
	Before probea.State  `json:"before"`
	After  probea.State  `json:"after"`
	Result probeb.Result `json:"recognized"`
	Wipe   bool          `json:"wipe"`
}

type score struct{ total, correct int }

func main() {
	defer func() {
		if recovered := recover(); recovered != nil {
			fmt.Fprintln(os.Stderr, recovered)
			os.Exit(1)
		}
	}()
	run()
}

func run() {
	home, _ := os.UserHomeDir()
	defaultWAD := filepath.Join(home, ".local/share/games/doom/doom1.wad")
	binary := flag.String("binary", "probes/041/probe-a/build/chocolate-doom-hooked", "hooked Chocolate Doom executable")
	shim := flag.String("shim", "libloomdoom.so", "loom-doom SDL capture shim")
	wadPath := flag.String("wad", defaultWAD, "shareware Doom IWAD")
	outDir := flag.String("out", "probes/041/results/ground-truth", "ignored output directory")
	samples := flag.Int("samples", 120, "number of frame/state samples (120 at 2s is about four minutes)")
	interval := flag.Duration("interval", 2*time.Second, "delay between frame/state samples")
	flag.Parse()
	if *samples < 1 {
		fatalf("samples must be positive")
	}
	if *interval < 0 {
		fatalf("interval cannot be negative")
	}
	if err := os.MkdirAll(*outDir, 0755); err != nil {
		fatalf("create output directory: %v", err)
	}
	wad, err := probeb.OpenWAD(*wadPath)
	if err != nil {
		fatalf("open IWAD: %v", err)
	}
	matcher, err := probeb.NewMatcher(wad)
	if err != nil {
		fatalf("create matcher: %v", err)
	}
	logFile, err := os.Create(filepath.Join(*outDir, "game.log"))
	if err != nil {
		fatalf("create game log: %v", err)
	}
	defer logFile.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	done := make(chan error, 1)
	runner := doom.Runner{Mode: "terminal", Binary: *binary, WAD: *wadPath, Shim: *shim,
		Args: []string{"-nosound", "-nomusic"}, Env: []string{"SDL_AUDIODRIVER=dummy"}, Stdout: logFile, Stderr: logFile}
	go func() { done <- runner.Run(ctx) }()
	defer func() { cancel(); <-done }()
	if err := waitForSHM(15 * time.Second); err != nil {
		fatalf("wait for game shared memory: %v (see %s)", err, filepath.Join(*outDir, "game.log"))
	}
	pairs, err := os.Create(filepath.Join(*outDir, "pairs.jsonl"))
	if err != nil {
		fatalf("create samples: %v", err)
	}
	defer pairs.Close()
	var syncStatus, asyncStatus score
	var syncHealth, asyncHealth score
	var syncAmmo, asyncAmmo score
	wipeCount := 0
	var previous *sample
	for i := 0; i < *samples; i++ {
		before, err := readState()
		if err != nil {
			fatalf("read state before sample %d: %v", i, err)
		}
		pngPath := filepath.Join(*outDir, fmt.Sprintf("frame-%03d.png", i))
		if err := probeb.CopyCurrentFrame(framePath, pngPath); err != nil {
			fatalf("copy frame %d: %v", i, err)
		}
		after, err := readState()
		if err != nil {
			fatalf("read state after sample %d: %v", i, err)
		}
		frameFile, err := os.Open(pngPath)
		if err != nil {
			fatalf("open frame %d: %v", i, err)
		}
		frame, _, decodeErr := image.Decode(frameFile)
		closeErr := frameFile.Close()
		if decodeErr != nil {
			fatalf("decode frame %d: %v", i, decodeErr)
		}
		if closeErr != nil {
			fatalf("close frame %d: %v", i, closeErr)
		}
		rgba, ok := frame.(*image.RGBA)
		if !ok {
			rgba = toRGBA(frame)
		}
		result := matcher.Recognize(rgba)
		pair := sample{Index: i, Before: before, After: after, Result: result}
		pair.Wipe = before.Tic == after.Tic && previous != nil &&
			previous.After.Tic == before.Tic && previous.After.GameState != before.GameState
		if err := json.NewEncoder(pairs).Encode(pair); err != nil {
			fatalf("write sample %d: %v", i, err)
		}
		if pair.Wipe {
			wipeCount++
		} else if before.Tic == after.Tic {
			scoreField(&syncStatus, result.HasStatusBar, before.GameState == 0 && !before.MenuActive)
			if before.GameState == 0 && !before.MenuActive {
				scoreField(&syncHealth, result.Health == int(before.Health), true)
				scoreField(&syncAmmo, result.Ammo == int(before.Ammo), true)
			}
		} else if distance(before.Tic, after.Tic) <= 1 {
			matchesBefore := result.HasStatusBar == (before.GameState == 0 && !before.MenuActive)
			matchesAfter := result.HasStatusBar == (after.GameState == 0 && !after.MenuActive)
			if matchesBefore || matchesAfter {
				asyncStatus.correct++
			}
			asyncStatus.total++
			if before.GameState == 0 && !before.MenuActive || after.GameState == 0 && !after.MenuActive {
				asyncHealth.total++
				asyncAmmo.total++
				if before.GameState == 0 && !before.MenuActive && result.HasStatusBar && result.Health == int(before.Health) || after.GameState == 0 && !after.MenuActive && result.HasStatusBar && result.Health == int(after.Health) {
					asyncHealth.correct++
				}
				if before.GameState == 0 && !before.MenuActive && result.HasStatusBar && result.Ammo == int(before.Ammo) || after.GameState == 0 && !after.MenuActive && result.HasStatusBar && result.Ammo == int(after.Ammo) {
					asyncAmmo.correct++
				}
			}
		} else {
			fmt.Printf("sample %d skipped: state advanced %d tics during capture\n", i, distance(before.Tic, after.Tic))
		}
		previous = &pair
		time.Sleep(*interval)
	}
	fmt.Printf("wipe_frames=%d (flagged separately; excluded from accuracy)\n", wipeCount)
	fmt.Printf("per_field status_bar_same_tic=%s status_bar_one_tic_async=%s health_same_tic=%s health_one_tic_async=%s ammo_same_tic=%s ammo_one_tic_async=%s\n",
		syncStatus.format(), asyncStatus.format(), syncHealth.format(), asyncHealth.format(), syncAmmo.format(), asyncAmmo.format())
}

func readState() (probea.State, error) {
	f, err := os.Open(statePath)
	if err != nil {
		return probea.State{}, err
	}
	defer f.Close()
	return probea.ReadState(f)
}

func waitForSHM(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := readState(); err == nil {
			if f, err := os.Open(framePath); err == nil {
				f.Close()
				return nil
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("timed out after %s", timeout)
}

func scoreField(s *score, got, want bool) {
	s.total++
	if got == want {
		s.correct++
	}
}
func (s score) format() string {
	if s.total == 0 {
		return "n/a (0 samples)"
	}
	return fmt.Sprintf("%d/%d correct (%.1f%%)", s.correct, s.total, 100*float64(s.correct)/float64(s.total))
}
func distance(a, b uint64) uint64 {
	if a > b {
		return a - b
	}
	return b - a
}
func fatalf(format string, args ...any) { panic(fmt.Sprintf(format, args...)) }
func toRGBA(source image.Image) *image.RGBA {
	b := source.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			out.Set(x, y, source.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return out
}
