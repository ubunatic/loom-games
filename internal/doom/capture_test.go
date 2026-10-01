package doom

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

	stopCapture, err := StartGrabCapture(ctx, shmPath)
	if err != nil {
		// If running in CI or headless container where SDL video init fails, skip gracefully
		if strings.Contains(err.Error(), "SDL_Init failed") || strings.Contains(err.Error(), "Failed to create grab window") {
			t.Skipf("SDL display unavailable: %v", err)
		}
		t.Fatalf("StartGrabCapture failed: %v", err)
	}

	// Capture is running and ready
	time.Sleep(50 * time.Millisecond)

	if err := stopCapture(); err != nil {
		t.Fatalf("stopCapture failed: %v", err)
	}
}
