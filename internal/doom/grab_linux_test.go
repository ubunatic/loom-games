package doom

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// terminalOutput collects a renderer's output from a pipe. Not draining it
// stalls the renderer at its next write.
type terminalOutput struct {
	r, w *os.File
	mu   sync.Mutex
	text strings.Builder
}

func (o *terminalOutput) drain() {
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := o.r.Read(buf)
			o.mu.Lock()
			o.text.Write(buf[:n])
			o.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
}

// has reports whether got occurs count times, waiting for it to happen.
func (o *terminalOutput) has(got string, count int) bool {
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		o.mu.Lock()
		n := strings.Count(o.text.String(), got)
		o.mu.Unlock()
		if n >= count {
			return true
		}
	}
	return false
}

func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(time.Second); !done(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

// runRenderer starts the real Renderer.Run on a terminal that is not read yet.
// The shared memory stays uninitialized, so only mode changes are written.
func runRenderer(t *testing.T, renderer Renderer) *terminalOutput {
	t.Helper()
	r, w := stalledPipe(t)
	out := &terminalOutput{r: r, w: w}
	renderer.Out, renderer.InputMode = w, "terminal"
	reader := makeSHM(t, 0)
	stop, done := make(chan struct{}), make(chan error, 1)
	go func() { done <- renderer.Run(stop, reader, 35) }()
	t.Cleanup(func() {
		close(stop)
		<-done
	})
	return out
}

func TestQuickRegrabDuringStalledWriteResendsPixelMode(t *testing.T) {
	grab, pixel := newMouseGrabState(), newPixelMouse()
	parser := &inputTranslator{mode: "terminal", mouseGrab: grab, pixel: pixel, probed: true, mouseScale: 8, cellW: 8, cellH: 16, emit: func(sdlEvent) error { return nil }}
	pixel.supported.Store(true)
	out := runRenderer(t, Renderer{pixel: pixel, mouseGrab: grab})
	taken := func() bool { return grab.wanted.Load() == mouseGrabUnset }
	reply := func() {
		if err := parser.sequence("\x1b[?1016;1$y", time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	set := func(want bool) {
		if err := parser.setMouse(want); err != nil {
			t.Fatal(err)
		}
		grab.request(want)
	}

	set(true)
	waitFor(t, "the renderer to take the grab", taken) // its write is now stalled
	set(false)
	set(true)
	out.drain()
	if !out.has(pixelEnable+pixelQuery, 2) {
		t.Fatal("re-grab did not send the pixel mode and query again")
	}
	reply() // to the first query: stale
	reply() // to the second query
	if !parser.pixels {
		t.Fatal("parser counts cells while the terminal reports pixels")
	}
}
