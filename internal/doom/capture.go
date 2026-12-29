package doom

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed doom-capture
var embeddedCapture []byte

// CaptureDiagnostics combines helper lifecycle state with the helper's live
// shared-ring status and event counters.
type CaptureDiagnostics struct {
	queue     *inputQueue
	mu        sync.RWMutex
	running   bool
	lastError string
}

func (d *CaptureDiagnostics) markRunning(running bool, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.running = running
	if err != nil {
		d.lastError = err.Error()
	}
}

func (d *CaptureDiagnostics) failed() bool {
	d.mu.RLock()
	failed := d.lastError != ""
	d.mu.RUnlock()
	if failed {
		return true
	}
	_, _, _, lastError := d.queue.captureStatus()
	return lastError != ""
}

func (d *CaptureDiagnostics) requestRegrab() {
	if d.regrabEnabled() {
		d.queue.requestCaptureRegrab()
	}
}

func (d *CaptureDiagnostics) regrabEnabled() bool {
	flags, _, _, _ := d.queue.captureStatus()
	return flags&inputStatusBackendSDL3 != 0
}

func (d *CaptureDiagnostics) hudGrabLine() string {
	flags, _, _, _ := d.queue.captureStatus()
	backend := "starting"
	switch flags & inputStatusBackendMask {
	case inputStatusBackendSDL3:
		backend = "SDL3"
	case inputStatusBackendSDL2:
		backend = "SDL2"
	}
	state, focus := "off", "no focus"
	if flags&2 != 0 {
		state = "on"
	}
	if flags&4 != 0 {
		focus = "focus"
	}
	return fmt.Sprintf("● %s  %s  %s", state, backend, focus)
}

func (d *CaptureDiagnostics) line() string {
	d.mu.RLock()
	running, lastError := d.running, d.lastError
	d.mu.RUnlock()
	flags, keys, mouse, helperError := d.queue.captureStatus()
	backend := "starting"
	switch flags & inputStatusBackendMask {
	case inputStatusBackendSDL3:
		backend = "SDL3"
	case inputStatusBackendSDL2:
		backend = "SDL2"
	}
	if helperError != "" {
		lastError = helperError
	}
	helper := "stopped"
	if running {
		helper = "running"
	}
	grab, focus, relative := "off", "no", "no"
	if flags&2 != 0 {
		grab = "on"
	}
	if flags&4 != 0 {
		focus = "yes"
	}
	if flags&8 != 0 {
		relative = "yes"
	}
	line := fmt.Sprintf("capture: backend %s | helper %s | grab %s | focus %s | rel %s | keys %d | mouse %d", backend, helper, grab, focus, relative, keys, mouse)
	if lastError != "" {
		lastError = strings.ReplaceAll(strings.ReplaceAll(lastError, "\n", " "), "\r", " ")
		line = fmt.Sprintf("capture: backend %s | error: %s | helper %s | keys %d | mouse %d", backend, lastError, helper, keys, mouse)
	}
	if backend == "SDL3" {
		line += fmt.Sprintf(" | %s grab | %s HUD | %s hide | %s render | %s mode | %s release | %s quit",
			doomSpec.BindingLabel("capture_mouse_regrab"), doomSpec.PrimaryBindingLabel("hud_cycle"),
			doomSpec.PrimaryBindingLabel("hud_hide"), doomSpec.PrimaryBindingLabel("render_toggle"),
			doomSpec.PrimaryBindingLabel("capture_render_mode_cycle"), doomSpec.BindingLabel("grab_release"), doomSpec.BindingLabel("capture_quit"))
	} else if backend == "SDL2" {
		line += fmt.Sprintf(" | %s toggle | %s HUD | %s hide | %s render | %s mode | %s release | %s quit",
			doomSpec.PrimaryBindingLabel("mouse_toggle"), doomSpec.PrimaryBindingLabel("hud_cycle"),
			doomSpec.PrimaryBindingLabel("hud_hide"), doomSpec.PrimaryBindingLabel("render_toggle"),
			doomSpec.PrimaryBindingLabel("capture_render_mode_cycle"), doomSpec.BindingLabel("grab_release"), doomSpec.BindingLabel("capture_quit"))
	}
	return line
}

// EnsureCapturePath resolves the path to the doom-capture binary:
//  1. Explicit runner override if configured
//  2. LOOM_DOOM_CAPTURE environment variable
//  3. Local ./doom-capture binary
//  4. Extracted embedded doom-capture binary in cache or temp directory
func EnsureCapturePath() (string, error) {
	if envCapture := os.Getenv("LOOM_DOOM_CAPTURE"); envCapture != "" {
		abs, err := filepath.Abs(envCapture)
		if err != nil {
			return "", fmt.Errorf("resolve capture helper: %w", err)
		}
		if _, err := os.Stat(abs); err != nil {
			return "", fmt.Errorf("capture helper (run make doom-shim): %w", err)
		}
		return abs, nil
	}

	if info, err := os.Stat("doom-capture"); err == nil && !info.IsDir() {
		abs, err := filepath.Abs("doom-capture")
		if err == nil {
			return abs, nil
		}
	}

	return extractEmbeddedCapture()
}

func extractEmbeddedCapture() (string, error) {
	if len(embeddedCapture) == 0 {
		return "", fmt.Errorf("capture helper (run make doom-shim): no embedded binary available")
	}

	if cacheDir, err := os.UserCacheDir(); err == nil && cacheDir != "" {
		targetPath := filepath.Join(cacheDir, "loom-doom", "doom-capture")
		if err := writeEmbeddedCapture(targetPath); err == nil {
			return targetPath, nil
		}
	}

	for _, tempSubdir := range []string{"loom-doom", "loom-doom-capture", ""} {
		tempPath := filepath.Join(os.TempDir(), tempSubdir, "doom-capture")
		if err := writeEmbeddedCapture(tempPath); err == nil {
			return tempPath, nil
		}
	}

	return "", fmt.Errorf("capture helper (run make doom-shim): extract embedded helper failed")
}

func writeEmbeddedCapture(targetPath string) error {
	if isCaptureUpToDate(targetPath, embeddedCapture) {
		return nil
	}

	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	f, err := os.CreateTemp(dir, "doom-capture-*.tmp")
	if err != nil {
		return err
	}
	tmpName := f.Name()
	defer func() {
		_ = os.Remove(tmpName)
	}()

	if _, err := f.Write(embeddedCapture); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Chmod(0755); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	return os.Rename(tmpName, targetPath)
}

func isCaptureUpToDate(path string, data []byte) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	if info.Size() != int64(len(data)) {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return false
	}
	existingHash := hasher.Sum(nil)
	dataHash := sha256.Sum256(data)
	return bytes.Equal(existingHash, dataHash[:])
}

func StartGrabCapture(ctx context.Context, shmPath string, cancel context.CancelFunc) (func() error, error) {
	closeFn, _, err := startGrabCaptureWithCmd(ctx, shmPath, cancel)
	return closeFn, err
}

func startGrabCaptureWithCmd(ctx context.Context, shmPath string, cancel context.CancelFunc, diagnostics ...*CaptureDiagnostics) (func() error, *exec.Cmd, error) {
	captureBin, err := EnsureCapturePath()
	if err != nil {
		return nil, nil, err
	}

	cmd := exec.Command(captureBin, shmPath)
	parentR, parentW, err := os.Pipe()
	if err != nil {
		return nil, nil, fmt.Errorf("create capture parent death pipe: %w", err)
	}
	cmd.ExtraFiles = []*os.File{parentR}
	cmd.Env = append(os.Environ(), ParentFDEnv+"=3")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = parentR.Close()
		_ = parentW.Close()
		return nil, nil, fmt.Errorf("capture stdout pipe: %w", err)
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		_ = parentR.Close()
		_ = parentW.Close()
		return nil, nil, fmt.Errorf("start doom-capture: %w", err)
	}
	_ = parentR.Close()
	if len(diagnostics) > 0 && diagnostics[0] != nil {
		diagnostics[0].markRunning(true, nil)
	}

	readyCh := make(chan error, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			if strings.TrimSpace(scanner.Text()) == "READY" {
				readyCh <- nil
				return
			}
		}
		if err := scanner.Err(); err != nil {
			readyCh <- err
			return
		}
		readyCh <- errors.New("capture surface exited before becoming ready")
	}()

	select {
	case err := <-readyCh:
		if err != nil {
			_ = parentW.Close()
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			_ = cmd.Wait()
			errDetail := strings.TrimSpace(stderrBuf.String())
			if errDetail != "" {
				return nil, nil, fmt.Errorf("initialize capture grab surface: %s (%w)", errDetail, err)
			}
			return nil, nil, fmt.Errorf("initialize capture grab surface: %w", err)
		}
	case <-time.After(3 * time.Second):
		_ = parentW.Close()
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_ = cmd.Wait()
		errDetail := strings.TrimSpace(stderrBuf.String())
		if errDetail != "" {
			return nil, nil, fmt.Errorf("timeout waiting for capture grab surface: %s", errDetail)
		}
		return nil, nil, fmt.Errorf("timeout waiting for capture grab surface")
	case <-ctx.Done():
		_ = parentW.Close()
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_ = cmd.Wait()
		errDetail := strings.TrimSpace(stderrBuf.String())
		if errDetail != "" {
			return nil, nil, fmt.Errorf("%w: %s", ctx.Err(), errDetail)
		}
		return nil, nil, ctx.Err()
	}

	exitCh := make(chan error, 1)
	stopped := make(chan struct{})
	var closeOnce sync.Once

	// Monitor child exit: if helper exits unexpectedly (e.g. quit key / F10 / crash), cancel session
	go func() {
		waitErr := cmd.Wait()
		exitCh <- waitErr
		if len(diagnostics) > 0 && diagnostics[0] != nil {
			diagnosticErr := waitErr
			if detail := strings.TrimSpace(stderrBuf.String()); detail != "" && waitErr != nil {
				diagnosticErr = fmt.Errorf("%w: %s", waitErr, detail)
			}
			diagnostics[0].markRunning(false, diagnosticErr)
		}
		select {
		case <-stopped:
			// intentional teardown via closeFn
		default:
			if waitErr == nil && cancel != nil {
				cancel()
			}
		}
	}()

	closeFn := func() error {
		var closeErr error
		closeOnce.Do(func() {
			close(stopped)
			_ = parentW.Close()
			if cmd.Process != nil {
				_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
				select {
				case err := <-exitCh:
					if err != nil && !errors.Is(err, os.ErrProcessDone) {
						var exitErr *exec.ExitError
						if !errors.As(err, &exitErr) || exitErr.ExitCode() != 0 {
							closeErr = err
						}
					}
				case <-time.After(1 * time.Second):
					_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
					<-exitCh
				}
			}
		})
		return closeErr
	}

	return closeFn, cmd, nil
}
