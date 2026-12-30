package doom

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/term"
)

// RunSession launches the capture producer, waits for SHM initialization, and
// renders until cancellation, a rendering error, or the child exits. Every path
// cancels and reaps the child before returning.
func RunSession(ctx context.Context, runner Runner, renderer Renderer, fps int) (result error) {
	if !validFPS(fps) {
		return fmt.Errorf("frame rate must be between %d and %d", doomSpec.Runtime.FPS.Minimum, doomSpec.Runtime.FPS.Maximum)
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	mode := runner.Mode
	if mode == "" {
		mode = doomSpec.Runtime.Mode.SessionDefault
		if mode == "" {
			mode = doomSpec.Runtime.Mode.Default
		}
	}
	if !doomSpec.Runtime.Mode.HasChoice(mode) {
		return fmt.Errorf("invalid Doom input mode %q", mode)
	}
	renderer.InputMode = mode
	// Chocolate Doom's simulation clock normally advances at 35 tics per
	// second. The preload shim scales SDL_GetTicks so the engine and renderer
	// can run at the requested rate.
	runner.Env = append(runner.Env, fmt.Sprintf("LOOM_DOOM_FPS=%d", fps))
	var framePath string
	if runner.Engine == EngineGoom {
		// The external goom module hardcodes /dev/shm/loom_doom_shm. Hold an
		// exclusive flock on a separate lock file (never deleted) and pass it
		// to the engine subprocess so even an orphan blocks a second goom game.
		lockFile, err := acquireGoomLock(frameSHMDir, goomLockRetryTimeout)
		if err != nil {
			return err
		}
		defer func() { result = errors.Join(result, lockFile.Close()) }()
		runner.frameLockFile = lockFile
		framePath = filepath.Join(frameSHMDir, filepath.Base(defaultSHMPath))
		if err := invalidateSHMSequence(framePath); err != nil {
			return err
		}
	} else {
		// Each non-goom session gets its own mode-0600 framebuffer file, removed on every exit path.
		frameFile, err := createFrameBuffer(frameSHMDir)
		if err != nil {
			return err
		}
		framePath = frameFile.Name()
		defer func() { result = errors.Join(result, frameFile.Close(), os.Remove(framePath)) }()
		runner.Env = append(runner.Env, FrameSHMEnv+"="+framePath)
	}
	var translator *inputTranslator
	var captureDiagnostics *CaptureDiagnostics
	if mode != "choco" {
		// Each session owns a fresh object; never reset another game's queue.
		file, err := os.CreateTemp(frameSHMDir, "loom_doom_input_*")
		if err != nil {
			return err
		}
		path := file.Name()
		if err := file.Close(); err != nil {
			os.Remove(path)
			return err
		}
		if err := os.Remove(path); err != nil {
			return err
		}
		queue, err := createInputQueue(path)
		if err != nil {
			return err
		}
		defer func() { result = errors.Join(result, queue.close()) }()
		renderer.input = queue
		if mode == "capture" {
			captureDiagnostics = &CaptureDiagnostics{queue: queue}
			renderer.Capture = captureDiagnostics
			var stopCapture func() error
			mode, stopCapture, err = startCaptureInput(ctx, path, cancel, &renderer, captureDiagnostics)
			if err != nil {
				return err
			}
			if mode != "capture" {
				captureDiagnostics = nil
			}
			if stopCapture != nil {
				defer func() { result = errors.Join(result, stopCapture()) }()
			}
		}
		runner.Mode = mode
		runner.Env = append(runner.Env, "LOOM_DOOM_INPUT_SHM="+path, "LOOM_DOOM_INPUT_MODE="+mode)
		cols, rows := 0, 0
		if renderer.Out != nil && term.IsTerminal(int(renderer.Out.Fd())) {
			if w, h, err := term.GetSize(int(renderer.Out.Fd())); err == nil {
				cols, rows = w, h
			}
		}
		translator = &inputTranslator{mode: mode, emit: queue.push, free: queue.free, cols: cols, rows: rows, clickToGrab: mode == "terminal", spaceShoots: renderer.SpaceShoots}
		if mode == "terminal" {
			translator.pixel = newPixelMouse()
			renderer.pixel = translator.pixel
			translator.mouseGrab = newMouseGrabState()
			renderer.mouseGrab = translator.mouseGrab
			translator.edgeState = &edgeState{}
			renderer.edgeState = translator.edgeState
			if renderer.SSH {
				// Over SSH only Kitty keyboard protocol terminals are
				// supported. Set before the input reader starts.
				translator.keyboard = &keyboardCheck{}
			}
		}
		if captureDiagnostics != nil {
			translator.captureRegrab = captureDiagnostics.regrabEnabled
		}
	}
	if renderer.Out == nil {
		renderer.Out = os.Stdout
	}
	// All terminal writes go through one writer: none of them can block a
	// cancel, and exit writes stay behind a frame write still in progress.
	writer := &terminalWriter{out: renderer.Out}
	renderer.writer = writer
	keys, closeInput, err := openKeyboard(ctx, renderer.In, cancel, translator)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, closeInput()) }()
	renderer.keys = keys
	if mode == "terminal" && keys != nil {
		// Request disambiguation and press/repeat/release reports. Terminals
		// without Kitty support ignore this and use bounded legacy presses.
		// The 1016 query is answered through the input reader; nothing waits
		// for it, and without an answer the mouse stays on cell reports.
		if renderer.SSH {
			translator.keyboard.asked = time.Now()
			renderer.keyboard = translator.keyboard
		}
		if err := writer.write(ctx.Done(), "\x1b[>11u\x1b[?u\x1b[?1004h"+pixelQuery); err != nil && !errors.Is(err, errStopped) {
			return err
		}
		// Runs while stdin is still raw, so that releases of keys held at quit
		// are not echoed or typed into the shell.
		translator.beforeRestore = func(fd int) error {
			// The device attributes reply follows every report that the terminal
			// sent before it popped the keyboard protocol.
			err := writer.writeBounded("\x1b[?1004l\x1b[<u\x1b[c", terminalExitWriteTimeout)
			if err != nil {
				return err
			}
			drainUntilDeviceAttributes(fd, terminalExitDrainTimeout)
			return nil
		}
	}
	// The terminal reader is the sole consumer of stdin. Doom receives native
	// window input through SDL, and must not steal our terminal hotkeys.
	runner.Stdin = nil
	if renderer.ClearMode == "transparent" {
		if term.IsTerminal(int(renderer.Out.Fd())) {
			if err := writer.write(ctx.Done(), "\x1b[0m\x1b[2J\x1b[H"); err != nil && !errors.Is(err, errStopped) {
				return err
			}
		}
	}
	done := make(chan error, 1)
	go func() {
		err := runner.Run(ctx)
		cancel()
		done <- err
	}()
	err = renderStream(ctx, renderer, fps, framePath)
	cancel()
	// Restore cooked input promptly, even if the child needs its kill grace.
	_ = closeInput()
	childErr := <-done
	return errors.Join(err, childErr)
}

// terminalExitWriteTimeout bounds the wait for the terminal reset writes. It is
// long enough for a slow but live link to drain the frame queued before them,
// so mouse tracking does not stay on and the cursor hidden, and short enough
// that a canceled session on a dead link still exits within 2 seconds (all
// exit writes share this one wait).
const terminalExitWriteTimeout = 1500 * time.Millisecond

// terminalExitDrainTimeout bounds the wait for the device attributes reply.
const terminalExitDrainTimeout = 500 * time.Millisecond

// writeTerminalBounded writes terminal mode reset sequences with a timeout so
// a dead SSH connection or hung PTY cannot block session cleanup.
func writeTerminalBounded(out *os.File, s string, timeout time.Duration) error {
	if out == nil {
		return nil
	}
	return (&terminalWriter{out: out}).writeBounded(s, timeout)
}

// startCaptureInput starts the helper and returns the input mode to use: a
// renderer with a CaptureFallback gets terminal mode if the helper cannot start.
func startCaptureInput(ctx context.Context, path string, cancel context.CancelFunc, renderer *Renderer, diagnostics *CaptureDiagnostics) (string, func() error, error) {
	stop, _, err := startGrabCaptureWithCmd(ctx, path, cancel, diagnostics)
	if err != nil {
		diagnostics.markRunning(false, err)
		if renderer.CaptureFallback != "" && ctx.Err() == nil {
			renderer.InputMode, renderer.Capture = "terminal", nil
			renderer.Notice = renderer.CaptureFallback
			return "terminal", nil, nil
		}
		if !renderer.Debug {
			return "", nil, err
		}
		return "capture", nil, nil
	}
	return "capture", stop, nil
}

func renderStream(ctx context.Context, renderer Renderer, fps int, framePath string) error {
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	timeout := time.NewTimer(10 * time.Second)
	defer timeout.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-timeout.C:
			return fmt.Errorf("timed out waiting for Doom capture shared memory")
		case <-ticker.C:
			reader, err := OpenSHMPath(framePath)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				// The shim may have created the file but not yet sized it.
				info, statErr := os.Stat(framePath)
				if statErr == nil && info.Size() < shmSize {
					continue
				}
				return err
			}
			defer reader.Close()
			return renderer.Run(ctx.Done(), reader, fps)
		}
	}
}
