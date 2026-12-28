package doom

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// stalledPipe returns a pipe that is full and that nobody reads, like the
// terminal of a dead SSH link.
func stalledPipe(t *testing.T) (r, w *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	// Closing the read end first releases any writer still blocked.
	t.Cleanup(func() { _ = r.Close(); _ = w.Close() })
	fillPipe(t, w)
	return r, w
}

func fillPipe(t *testing.T, w *os.File) {
	t.Helper()
	fd := int(w.Fd())
	if err := syscall.SetNonblock(fd, true); err != nil {
		t.Fatal(err)
	}
	for size := 4096; size > 0; size /= 2 {
		chunk := make([]byte, size)
		for {
			if _, err := syscall.Write(fd, chunk); err != nil {
				break
			}
		}
	}
	if err := syscall.SetNonblock(fd, false); err != nil {
		t.Fatal(err)
	}
}

func TestRunCancelWithStalledFrameWrite(t *testing.T) {
	_, w := stalledPipe(t)
	reader := makeSHM(t, 2)
	stop, done := make(chan struct{}), make(chan error, 1)
	go func() { done <- Renderer{Out: w, InputMode: "terminal"}.Run(stop, reader, 35) }()
	time.Sleep(200 * time.Millisecond) // let a frame write block
	close(stop)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Renderer.Run did not return after cancel while a frame write was blocked")
	}
}

func TestSessionCancelWithStalledTerminalStopsEngineAndFreesLock(t *testing.T) {
	dir := t.TempDir()
	origDir := frameSHMDir
	frameSHMDir = dir
	t.Cleanup(func() { frameSHMDir = origDir })
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	in, err := os.CreateTemp(dir, "in-*")
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	_, w := stalledPipe(t)
	report := filepath.Join(dir, "ready")
	// A fake engine: it publishes one frame and waits to be stopped.
	runner := Runner{Engine: EngineGoom, Mode: "terminal", Binary: bin, Args: []string{"-test.run=^TestIsolationHelper$"}, Env: []string{
		"LOOM_DOOM_ISO_HELPER=goom-fake-engine",
		"LOOM_DOOM_ISO_FRAME=" + filepath.Join(dir, "loom_doom_shm"),
		"LOOM_DOOM_ISO_REPORT=" + report,
		"LOOM_DOOM_ISO_RELEASE=" + filepath.Join(dir, "never"),
	}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- RunSession(ctx, runner, Renderer{In: in, Out: w}, 35) }()
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(report); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("fake engine did not start")
		}
	}
	time.Sleep(200 * time.Millisecond) // let a frame write block
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("RunSession did not return after cancel while the terminal was stalled")
	}
	lock, err := acquireGoomLock(dir, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("goom lock not released: %v", err)
	}
	_ = lock.Close()
}

func TestRunExitWritesReachSlowLink(t *testing.T) {
	r, w := stalledPipe(t)
	received := make(chan string, 1)
	go func() {
		time.Sleep(700 * time.Millisecond) // a slow link catching up
		data, _ := io.ReadAll(r)
		received <- string(data)
	}()
	stop := make(chan struct{})
	close(stop)
	if err := (Renderer{Out: w, InputMode: "terminal"}).Run(stop, nil, 30); err != nil {
		t.Fatalf("Run on a slow link: %v", err)
	}
	_ = w.Close()
	if got := <-received; !strings.HasSuffix(got, mouseTracking(false)) {
		t.Fatal("slow link did not receive the exit sequence")
	}
}
