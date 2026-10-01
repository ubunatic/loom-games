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

// StartGrabCapture launches the grab surface helper process against an input queue SHM file.
// It waits for the helper to confirm initialization ("READY") before returning.
func StartGrabCapture(ctx context.Context, shmPath string) (func() error, error) {
	captureBin, err := EnsureCapturePath()
	if err != nil {
		return nil, err
	}

	cmd := exec.Command(captureBin, shmPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("capture stdout pipe: %w", err)
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start doom-capture: %w", err)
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
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			_ = cmd.Wait()
			errDetail := strings.TrimSpace(stderrBuf.String())
			if errDetail != "" {
				return nil, fmt.Errorf("initialize capture grab surface: %s (%w)", errDetail, err)
			}
			return nil, fmt.Errorf("initialize capture grab surface: %w", err)
		}
	case <-time.After(3 * time.Second):
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_ = cmd.Wait()
		return nil, fmt.Errorf("timeout waiting for capture grab surface")
	case <-ctx.Done():
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_ = cmd.Wait()
		return nil, ctx.Err()
	}

	var closeOnce sync.Once
	var closeErr error
	closeFn := func() error {
		closeOnce.Do(func() {
			if cmd.Process != nil {
				_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
				done := make(chan error, 1)
				go func() { done <- cmd.Wait() }()

				select {
				case <-done:
				case <-time.After(1 * time.Second):
					_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
					<-done
				}
			}
		})
		return closeErr
	}

	return closeFn, nil
}
