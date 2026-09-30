package doom

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"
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
	keys, closeInput, err := openKeyboard(ctx, renderer.In, cancel)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, closeInput()) }()
	renderer.keys = keys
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
