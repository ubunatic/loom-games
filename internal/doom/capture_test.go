package doom

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestEnsureCapturePath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	// 1. LOOM_DOOM_CAPTURE env override
	envCapture := filepath.Join(dir, "env-capture")
	if err := os.WriteFile(envCapture, []byte("env"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LOOM_DOOM_CAPTURE", envCapture)

	got, err := EnsureCapturePath()
	if err != nil || got != envCapture {
		t.Fatalf("LOOM_DOOM_CAPTURE got %q, %v, want %q", got, err, envCapture)
	}

	// Missing env file errors
	t.Setenv("LOOM_DOOM_CAPTURE", filepath.Join(dir, "missing"))
	if _, err := EnsureCapturePath(); err == nil {
		t.Fatal("expected error for missing LOOM_DOOM_CAPTURE")
	}
	t.Setenv("LOOM_DOOM_CAPTURE", "")

	// 2. Local ./doom-capture binary
	localCapture := filepath.Join(dir, "doom-capture")
	if err := os.WriteFile(localCapture, []byte("local"), 0755); err != nil {
		t.Fatal(err)
	}

	got, err = EnsureCapturePath()
	if err != nil || got != localCapture {
		t.Fatalf("local doom-capture got %q, %v, want %q", got, err, localCapture)
	}

	// 3. Extraction to cache directory
	if err := os.Remove(localCapture); err != nil {
		t.Fatal(err)
	}
	cacheDir := filepath.Join(dir, "cache")
	t.Setenv("XDG_CACHE_HOME", cacheDir)

	expectedCache := filepath.Join(cacheDir, "loom-doom", "doom-capture")
	got, err = EnsureCapturePath()
	if err != nil || got != expectedCache {
		t.Fatalf("extracted capture: got %q, %v, want %q", got, err, expectedCache)
	}

	extracted, err := os.ReadFile(expectedCache)
	if err != nil {
		t.Fatalf("read extracted capture: %v", err)
	}
	if !bytes.Equal(extracted, embeddedCapture) {
		t.Fatal("extracted capture bytes do not match embedded bytes")
	}
}

func TestCaptureStartupFailureReturnsWithoutDebug(t *testing.T) {
	t.Setenv("LOOM_DOOM_CAPTURE", filepath.Join(t.TempDir(), "missing-doom-capture"))
	err := RunSession(context.Background(), Runner{Mode: "capture"}, Renderer{}, 35)
	if err == nil || !strings.Contains(err.Error(), "capture helper") {
		t.Fatalf("RunSession error = %v, want capture helper startup error", err)
	}
}

func TestStartGrabCaptureLifecycle(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("skipping graphical grab capture test in headless environment")
	}

	dir := t.TempDir()
	shmPath := filepath.Join(dir, "input_shm")
	q, err := createInputQueue(shmPath)
	if err != nil {
		t.Fatal(err)
	}
	defer q.close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	stopCapture, err := StartGrabCapture(ctx, shmPath, cancel)
	if err != nil {
		if strings.Contains(err.Error(), "SDL_Init failed") ||
			strings.Contains(err.Error(), "Failed to create grab window") ||
			strings.Contains(err.Error(), "exited before becoming ready") {
			t.Skipf("SDL display unavailable: %v", err)
		}
		t.Fatalf("StartGrabCapture failed: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	if err := stopCapture(); err != nil {
		t.Fatalf("stopCapture failed: %v", err)
	}
}

func TestStartGrabCaptureUnexpectedExitCancelsSession(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("skipping graphical grab capture test in headless environment")
	}

	dir := t.TempDir()
	shmPath := filepath.Join(dir, "input_shm")
	q, err := createInputQueue(shmPath)
	if err != nil {
		t.Fatal(err)
	}
	defer q.close()

	sessionCtx, sessionCancel := context.WithCancel(context.Background())
	defer sessionCancel()

	canceled := make(chan struct{})
	cancelWrapper := func() {
		sessionCancel()
		close(canceled)
	}

	stopCapture, cmd, err := startGrabCaptureWithCmd(sessionCtx, shmPath, cancelWrapper)
	if err != nil {
		if strings.Contains(err.Error(), "SDL_Init failed") ||
			strings.Contains(err.Error(), "Failed to create grab window") ||
			strings.Contains(err.Error(), "exited before becoming ready") {
			t.Skipf("SDL display unavailable: %v", err)
		}
		t.Fatalf("startGrabCaptureWithCmd failed: %v", err)
	}
	defer stopCapture()

	// Terminate helper process directly to simulate unexpected exit or window crash
	_ = syscall.Kill(cmd.Process.Pid, syscall.SIGTERM)

	select {
	case <-canceled:
		// success: session was notified and cancelled
	case <-time.After(2 * time.Second):
		t.Fatal("session was not cancelled after capture helper exit")
	}
}

func TestGrabCaptureTestFlagAndEventForwarding(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("skipping graphical grab capture test in headless environment")
	}

	captureBin, err := EnsureCapturePath()
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	shmPath := filepath.Join(dir, "input_shm")
	q, err := createInputQueue(shmPath)
	if err != nil {
		t.Fatal(err)
	}
	defer q.close()

	cmd := exec.Command(captureBin, shmPath, "--test")
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf
	if err := cmd.Run(); err != nil {
		if strings.Contains(stderrBuf.String(), "SDL_Init failed") ||
			strings.Contains(stderrBuf.String(), "Failed to create grab window") {
			t.Skipf("SDL display unavailable: %s", stderrBuf.String())
		}
		t.Fatalf("doom-capture --test failed: %v (stderr: %s)", err, stderrBuf.String())
	}

	head := atomic.LoadUint32((*uint32)(unsafe.Pointer(&q.mapped[0])))
	tail := atomic.LoadUint32((*uint32)(unsafe.Pointer(&q.mapped[4])))
	if head < 2 || head <= tail {
		t.Fatalf("expected ring buffer head to advance by at least 2 events, got head=%d tail=%d", head, tail)
	}

	// 1. Keydown event
	offset0 := 64
	evType0 := binary.LittleEndian.Uint32(q.mapped[offset0 : offset0+4])
	if evType0 != 0x300 { // SDL_KEYDOWN
		t.Fatalf("expected SDL_KEYDOWN (0x300), got 0x%x", evType0)
	}
	scancode0 := binary.LittleEndian.Uint32(q.mapped[offset0+16 : offset0+20])
	if scancode0 != 16 { // SDL_SCANCODE_M
		t.Fatalf("expected scancode 16 (SDL_SCANCODE_M), got %d", scancode0)
	}

	// 2. Synthetic keyup event from release_held_keys
	offset1 := 64 + inputEventSize
	evType1 := binary.LittleEndian.Uint32(q.mapped[offset1 : offset1+4])
	if evType1 != 0x301 { // SDL_KEYUP
		t.Fatalf("expected SDL_KEYUP (0x301), got 0x%x", evType1)
	}
	scancode1 := binary.LittleEndian.Uint32(q.mapped[offset1+16 : offset1+20])
	if scancode1 != 16 { // SDL_SCANCODE_M
		t.Fatalf("expected release scancode 16 (SDL_SCANCODE_M), got %d", scancode1)
	}
}
