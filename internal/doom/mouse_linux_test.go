package doom

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// mouseRig feeds raw terminal bytes through readKeys (over a pipe, so no PTY is
// needed) and mirrors the delivered keys into the renderer state.
type mouseRig struct {
	t     *testing.T
	in    *os.File
	keys  chan int
	state renderState
}

func newMouseRig(t *testing.T) *mouseRig {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	keys, done := make(chan int, 32), make(chan error, 1)
	translator := &inputTranslator{mode: "terminal", clickToGrab: true, cols: 80, rows: 24, emit: func(sdlEvent) error { return nil }}
	go func() { done <- readKeys(ctx, int(reader.Fd()), keys, cancel, translator) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
		_ = reader.Close()
		_ = writer.Close()
	})
	return &mouseRig{t: t, in: writer, keys: keys, state: renderState{terminalMouse: true}}
}

// toggle sends input that must toggle the grab exactly once.
func (r *mouseRig) toggle(input string, grabbed bool) {
	r.t.Helper()
	if _, err := r.in.WriteString(input); err != nil {
		r.t.Fatal(err)
	}
	select {
	case key := <-r.keys:
		r.state.handleKey(key)
	case <-time.After(2 * time.Second):
		r.t.Fatalf("input %q did not toggle the grab", input)
	}
	if r.state.mouse != grabbed {
		r.t.Fatalf("input %q: grabbed = %v, want %v", input, r.state.mouse, grabbed)
	}
}

func TestTerminalGrabAndRegrab(t *testing.T) {
	const click = "\x1b[<0;10;10M"
	for name, keys := range map[string][2]string{
		"m legacy":      {"m", "m"},
		"m kitty":       {"\x1b[109u", "\x1b[109u\x1b[109;1:3u"},
		"ctrl+g legacy": {"\a", "\a"},
		"ctrl+g kitty":  {"\x1b[57442;5u\x1b[103;5u", "\x1b[103;5:3u\x1b[57442;1:3u\x1b[103;5:1u"},
		"click":         {click, "m"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newMouseRig(t)
			r.toggle(keys[0], true)
			r.toggle(keys[1], false)
			r.toggle(keys[0], true)
			r.toggle(keys[1], false)
			r.toggle(click, true)
		})
	}
}

func TestTerminalGrabHint(t *testing.T) {
	bar := doomSpec.HUD.InfoBar
	frame := Frame{Width: 320, Height: 200, Pixels: make([]byte, 320*200*4)}
	for _, known := range []bool{false, true} {
		frame.Stats = GameStats{Known: known}
		s := renderState{mode: RenderHalf, terminalMouse: true, stats: frame.Stats}
		for _, grabbed := range []bool{false, true, false} {
			s.mouse = grabbed
			rows := s.frameRows(frame, 120, 30, 35, time.Unix(1, 0))
			// One status row in every state, so grabbing never moves the image.
			if len(rows) != 30 || s.statusHeight(120, 30) != 1 {
				t.Fatalf("known=%v grabbed=%v: %d rows, status height %d", known, grabbed, len(rows), s.statusHeight(120, 30))
			}
			last := stripColor(rows[29])
			if got := strings.Contains(last, bar.MouseReleasedHint); got == grabbed {
				t.Errorf("known=%v grabbed=%v: status row %q", known, grabbed, last)
			}
		}
	}
	if !strings.Contains(bar.MouseReleasedHint, "m or click") {
		t.Fatalf("hint = %q", bar.MouseReleasedHint)
	}
	if got := (renderState{}).statusHeight(120, 30); got != 0 {
		t.Fatalf("status row reserved outside terminal mode: %d", got)
	}
}
