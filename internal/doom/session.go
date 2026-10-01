package doom

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

// RunSession launches the capture producer, waits for SHM initialization, and
// renders until cancellation, a rendering error, or the child exits. Every path
// cancels and reaps the child before returning.
func RunSession(ctx context.Context, runner Runner, renderer Renderer, fps int) (result error) {
	if fps < 1 || fps > 240 {
		return fmt.Errorf("frame rate must be between 1 and 240")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	mode := runner.Mode
	if mode == "" {
		mode = "choco"
	}
	if mode != "choco" && mode != "terminal" && mode != "hybrid" && mode != "capture" {
		return fmt.Errorf("invalid Doom input mode %q", mode)
	}
	var translator *inputTranslator
	var captureDiagnostics *CaptureDiagnostics
	if mode != "choco" {
		// Each session owns a fresh object; never reset another game's queue.
		file, err := os.CreateTemp("/dev/shm", "loom_doom_input_*")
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
		runner.Env = append(runner.Env, "LOOM_DOOM_INPUT_SHM="+path, "LOOM_DOOM_INPUT_MODE="+mode)
		if mode == "capture" {
			captureRegrab := os.Getenv("LOOM_DOOM_CAPTURE_SDL3") == "1"
			for _, entry := range runner.Env {
				if key, value, ok := strings.Cut(entry, "="); ok && key == "LOOM_DOOM_CAPTURE_SDL3" {
					captureRegrab = value == "1"
				}
			}
			captureDiagnostics = &CaptureDiagnostics{queue: queue, regrab: captureRegrab}
			renderer.Capture = captureDiagnostics
			stopCapture, _, err := startGrabCaptureWithCmd(ctx, path, cancel, captureDiagnostics)
			if err != nil {
				captureDiagnostics.markRunning(false, err)
				if !renderer.Debug {
					return err
				}
			} else {
				defer func() { result = errors.Join(result, stopCapture()) }()
			}
		}
		cols, rows := 0, 0
		if renderer.Out != nil && term.IsTerminal(int(renderer.Out.Fd())) {
			if w, h, err := term.GetSize(int(renderer.Out.Fd())); err == nil {
				cols, rows = w, h
			}
		}
		translator = &inputTranslator{mode: mode, emit: queue.push, cols: cols, rows: rows,
			captureRegrab: captureDiagnostics != nil && captureDiagnostics.regrab}
	}
	keys, closeInput, err := openKeyboard(ctx, renderer.In, cancel, translator)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, closeInput()) }()
	renderer.keys = keys
	if mode == "terminal" && keys != nil {
		out := renderer.Out
		if out == nil {
			out = os.Stdout
		}
		// Request disambiguation and press/repeat/release reports. Terminals
		// without Kitty support ignore this and use bounded legacy presses.
		if _, err := out.WriteString("\x1b[>11u\x1b[?u"); err != nil {
			return err
		}
		defer func() { _, err := out.WriteString("\x1b[<u"); result = errors.Join(result, err) }()
	}
	// The terminal reader is the sole consumer of stdin. Doom receives native
	// window input through SDL, and must not steal our terminal hotkeys.
	runner.Stdin = nil
	done := make(chan error, 1)
	go func() {
		err := runner.Run(ctx)
		cancel()
		done <- err
	}()
	err = renderStream(ctx, renderer, fps)
	cancel()
	// Restore cooked input promptly, even if the child needs its kill grace.
	_ = closeInput()
	childErr := <-done
	return errors.Join(err, childErr)
}

func renderStream(ctx context.Context, renderer Renderer, fps int) error {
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
			reader, err := OpenSHM()
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				// The shim may have created the file but not yet sized it.
				info, statErr := os.Stat("/dev/shm/loom_doom_shm")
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
