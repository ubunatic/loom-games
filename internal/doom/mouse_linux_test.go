package doom

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"slices"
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

// pixelTranslator is an 80x24 terminal with 10x20 pixel cells (scale 16).
func pixelTranslator(events *[]sdlEvent) *inputTranslator {
	p := &inputTranslator{mode: "terminal", pixel: newPixelMouse(), emit: func(e sdlEvent) error { *events = append(*events, e); return nil }}
	p.resize(winSize{cols: 80, rows: 24, width: 800, height: 480})
	return p
}

func feed(t *testing.T, p *inputTranslator, now time.Time, seqs ...string) {
	t.Helper()
	for _, seq := range seqs {
		if err := p.sequence(seq, now); err != nil {
			t.Fatal(err)
		}
	}
}

func motion(events []sdlEvent) (x, y int) {
	for _, e := range events {
		if binary.LittleEndian.Uint32(e[0:4]) == 0x400 {
			x += int(int32(binary.LittleEndian.Uint32(e[28:32])))
			y += int(int32(binary.LittleEndian.Uint32(e[32:36])))
		}
	}
	return x, y
}

func TestPixelMouseNegotiation(t *testing.T) {
	for reply, want := range map[string]bool{
		"\x1b[?1016;1$y": true, "\x1b[?1016;2$y": true,
		"\x1b[?1016;0$y": false, "\x1b[?1016;3$y": false, "\x1b[?1016;4$y": false,
		"\x1b[?2004;2$y": false, "\x1b[?1016$y": false,
	} {
		var events []sdlEvent
		p := pixelTranslator(&events)
		p.mouse = true
		feed(t, p, time.Now(), reply)
		if got := p.pixel.supported.Load(); got != want || p.pixels || len(events) != 0 {
			t.Errorf("reply %q: supported %v (want %v), pixel units %v, %d events", reply, got, want, p.pixels, len(events))
		}
	}
	// Without a cell pixel size, pixel coordinates cannot be scaled.
	p := &inputTranslator{mode: "terminal", pixel: newPixelMouse()}
	p.resize(winSize{cols: 80, rows: 24})
	feed(t, p, time.Now(), "\x1b[?1016;2$y")
	if p.pixel.supported.Load() {
		t.Error("enabled pixel reports without a known cell size")
	}
}

func TestPixelMouseScalingKeepsRemainders(t *testing.T) {
	var events []sdlEvent
	p := pixelTranslator(&events)
	now := time.Now()
	feed(t, p, now, "\x1b[?1016;2$y")
	p.mouse = true
	// Reports before the enable acknowledgement are still in cells.
	feed(t, p, now, "\x1b[<35;10;5M", "\x1b[<35;11;5M")
	if x, _ := motion(events); x != 16 {
		t.Fatalf("cell motion before acknowledgement = %d, want 16", x)
	}
	events = nil
	p.pixel.queries.Add(1)
	feed(t, p, now, "\x1b[?1016;1$y")
	// One cell's width in one-pixel steps turns as far as one cell step, and
	// switching units causes no jump.
	for px := 401; px <= 411; px++ {
		feed(t, p, now, fmt.Sprintf("\x1b[<35;%d;100M", px))
	}
	if x, y := motion(events); x != 16 || y != 0 {
		t.Fatalf("pixel motion over one cell = %d,%d, want 16,0", x, y)
	}
	// 0.8 units per pixel vertically must not be lost.
	events = nil
	for py := 101; py <= 120; py++ {
		feed(t, p, now, fmt.Sprintf("\x1b[<35;411;%dM", py))
	}
	if _, y := motion(events); y < 15 || y > 16 {
		t.Fatalf("slow vertical motion over one cell = %d, want 16", y)
	}
	// Kitty reports leaving the window with bit 8; its position is garbage.
	events = nil
	feed(t, p, now, "\x1b[<288;0;0M")
	if len(events) != 0 {
		t.Fatalf("leave report produced %d events", len(events))
	}
	// Buttons still work, including coordinates at or left of the origin.
	feed(t, p, now, "\x1b[<0;0;-3M", "\x1b[<0;0;-3m")
	var types []uint32
	for _, e := range events {
		if v := binary.LittleEndian.Uint32(e[0:4]); v != 0x400 {
			types = append(types, v)
		}
	}
	if !slices.Equal(types, []uint32{0x401, 0x402}) {
		t.Fatalf("button events = %#v", types)
	}
	// Release returns to cells.
	if err := p.toggleMouse(); err != nil {
		t.Fatal(err)
	}
	if p.pixels {
		t.Fatal("pixel units kept after release")
	}
}

func TestPixelMouseTrackingSequences(t *testing.T) {
	pixel := newPixelMouse()
	r := Renderer{InputMode: "terminal", pixel: pixel}
	if got := r.mouseTracking(true); strings.Contains(got, "1016") {
		t.Fatalf("unconfirmed terminal got pixel mode: %q", got)
	}
	pixel.supported.Store(true)
	on := r.mouseTracking(true)
	// 1006 and 1016 select the same coordinate format, so the last one wins.
	if sgr, px, query := strings.Index(on, "?1006h"), strings.Index(on, "?1016h"), strings.Index(on, "?1016$p"); sgr < 0 || px < sgr || query < px {
		t.Fatalf("enable order: %q", on)
	}
	off := r.mouseTracking(false)
	if px, sgr := strings.Index(off, "?1016l"), strings.Index(off, "?1006h"); px < 0 || sgr < px {
		t.Fatalf("release order: %q", off)
	}
	if !strings.Contains(mouseTracking(false), "\x1b[?1016l") {
		t.Fatalf("exit sequence keeps pixel mode: %q", mouseTracking(false))
	}
}

// The reply arrives on stdin like any other input and must not turn into keys.
func TestPixelMouseReplyDoesNotLeak(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	ctx, cancel := context.WithCancel(context.Background())
	keys, done := make(chan int, 32), make(chan error, 1)
	var events []sdlEvent
	p := pixelTranslator(&events)
	go func() { done <- readKeys(ctx, int(reader.Fd()), keys, cancel, p) }()
	if _, err := writer.WriteString("\x1b[?1016;2$ym"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-p.pixel.changed:
	case <-time.After(2 * time.Second):
		t.Fatal("support was not signalled")
	}
	select {
	case key := <-keys:
		if key != 'm' {
			t.Errorf("first key = %d, want m", key)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("key after the reply was swallowed")
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 || len(keys) != 0 {
		t.Fatalf("reply leaked: %d events, %d keys", len(events), len(keys))
	}
}

// run ticks the edge-turn clock every 20ms and returns the horizontal motion.
func run(t *testing.T, p *inputTranslator, events *[]sdlEvent, now *time.Time, duration time.Duration) int {
	t.Helper()
	*events = nil
	for end := now.Add(duration); now.Before(end); {
		*now = now.Add(20 * time.Millisecond)
		p.tick(*now)
	}
	x, y := motion(*events)
	if y != 0 {
		t.Fatalf("edge turning moved vertically by %d", y)
	}
	return x
}

func TestEdgeTurning(t *testing.T) {
	turn := doomSpec.Controls.Mouse.EdgeTurn
	if !turn.Enabled || turn.Columns != 2 || turn.Rate <= 0 {
		t.Fatalf("edge turn spec = %+v", turn)
	}
	var events []sdlEvent
	p := &inputTranslator{mode: "terminal", cols: 80, rows: 24, emit: func(e sdlEvent) error { events = append(events, e); return nil }}
	now := time.Unix(100, 0)
	report := func(x, y int) { feed(t, p, now, fmt.Sprintf("\x1b[<35;%d;%dM", x, y)) }
	turned := func() int { return run(t, p, &events, &now, time.Second) }
	grab := func() {
		if err := p.toggleMouse(); err != nil {
			t.Fatal(err)
		}
	}
	// About one second of turning at the spec rate, allowing for the first tick.
	steady := func(got, sign int) {
		t.Helper()
		if got*sign < turn.Rate*9/10 || got*sign > turn.Rate {
			t.Fatalf("turned %d in one second, want about %d", got, sign*turn.Rate)
		}
	}
	still := func(when string) {
		t.Helper()
		if got := turned(); got != 0 {
			t.Fatalf("%s: still turned %d", when, got)
		}
	}

	grab()
	// A pointer that already rests at the edge has not been moved there.
	report(80, 5)
	still("first report at the edge")
	report(80, 6)
	still("vertical movement at the edge")
	report(78, 6)
	still("inside the edge")
	report(79, 6)
	steady(turned(), 1)
	steady(turned(), 1)
	report(80, 7)
	steady(turned(), 1)
	report(78, 7)
	still("moved away")
	report(3, 7)
	still("near the left edge")
	report(2, 7)
	steady(turned(), -1)

	grab() // release
	still("released")
	report(1, 7)
	still("released with a report at the edge")
	grab()
	report(1, 7)
	still("regrab before moving")

	report(40, 7)
	report(1, 7)
	steady(turned(), -1)
	feed(t, p, now, "\x1b[O")
	still("focus lost")

	p.mouse = false
	grab()
	report(40, 7)
	report(80, 7)
	steady(turned(), 1)
	p.resize(winSize{cols: 120, rows: 40})
	p.resize(winSize{cols: 100, rows: 40})
	still("resized")

	// A stalled reader must not turn by the whole stall at once.
	report(50, 7)
	report(100, 7)
	p.tick(now)
	events = nil
	now = now.Add(time.Hour)
	p.tick(now)
	if x, _ := motion(events); x > turn.Rate/10 {
		t.Fatalf("one late tick turned %d", x)
	}

	defer func(previous bool) { doomSpec.Controls.Mouse.EdgeTurn.Enabled = previous }(turn.Enabled)
	doomSpec.Controls.Mouse.EdgeTurn.Enabled = false
	report(50, 7)
	report(100, 7)
	still("disabled in the spec")
}

func TestEdgeTurningWithPixelReports(t *testing.T) {
	var events []sdlEvent
	p := pixelTranslator(&events)
	now := time.Unix(100, 0)
	feed(t, p, now, "\x1b[?1016;2$y")
	p.mouse = true
	p.pixel.queries.Add(1)
	feed(t, p, now, "\x1b[?1016;1$y", "\x1b[<35;400;100M", "\x1b[<35;780;100M")
	if got := run(t, p, &events, &now, time.Second); got != 0 {
		t.Fatalf("turned %d outside the two edge columns", got)
	}
	feed(t, p, now, "\x1b[<35;781;100M") // first pixel of column 79
	if got := run(t, p, &events, &now, time.Second); got <= 0 {
		t.Fatalf("right edge turned %d", got)
	}
	feed(t, p, now, "\x1b[<35;21;100M")
	if got := run(t, p, &events, &now, time.Second); got != 0 {
		t.Fatalf("column 3 turned %d", got)
	}
	feed(t, p, now, "\x1b[<35;20;100M")
	if got := run(t, p, &events, &now, time.Second); got >= 0 {
		t.Fatalf("left edge turned %d", got)
	}
}

func TestKittyEscReleasesMouseAndSendsEscOnce(t *testing.T) {
	encodings := []string{
		"\x1b[27u",
		"\x1b[27;1u",
		"\x1b[27;1:1u",
		"\x1b[27;2:1u",
		"\x1b[27;65:1u",  // Caps Lock
		"\x1b[27;129:1u", // Num Lock
		"\x1b[27;193:1u", // Caps Lock + Num Lock
	}
	for _, seq := range encodings {
		t.Run(seq, func(t *testing.T) {
			var events []sdlEvent
			var shortcuts []int
			p := &inputTranslator{
				mode: "terminal",
				emit: func(e sdlEvent) error { events = append(events, e); return nil },
			}
			p.shortcut = func(key int) error {
				shortcuts = append(shortcuts, key)
				if keyHasBinding("mouse_toggle", key) {
					return p.toggleMouse()
				}
				return nil
			}
			now := time.Unix(100, 0)
			p.resize(winSize{cols: 80, rows: 24})
			p.mouse = true
			feed(t, p, now, "\x1b[<35;40;7M", "\x1b[<35;80;7M")
			events = nil

			feed(t, p, now, seq)
			if p.mouse {
				t.Fatalf("mouse still grabbed after %q", seq)
			}
			if p.edge.dir != 0 {
				t.Fatalf("edge turning still active (%d) after %q", p.edge.dir, seq)
			}
			if len(shortcuts) != 1 || shortcuts[0] != 'm' {
				t.Fatalf("shortcuts = %v, want ['m']", shortcuts)
			}
			var downs, ups int
			for _, e := range events {
				typ := binary.LittleEndian.Uint32(e[0:4])
				scan := binary.LittleEndian.Uint32(e[16:20])
				if scan == 41 {
					if typ == 0x300 {
						downs++
					} else if typ == 0x301 {
						ups++
					}
				}
			}
			if downs != 1 || ups != 1 {
				t.Fatalf("Esc down=%d up=%d, want 1/1", downs, ups)
			}
			if len(p.held) != 0 {
				t.Fatalf("held keys left after %q: %v", seq, p.held)
			}

			// Repeat and release must not release twice or leave Esc stuck.
			events = nil
			shortcuts = nil
			feed(t, p, now, "\x1b[27;1:2u", "\x1b[27;1:3u")
			if len(shortcuts) != 0 || len(events) != 0 || len(p.held) != 0 {
				t.Fatalf("repeat/release produced shortcuts=%v events=%d held=%v", shortcuts, len(events), p.held)
			}
		})
	}
}

func TestKittyCtrlGRepeatReleaseAndUppercase(t *testing.T) {
	var events []sdlEvent
	var shortcuts []int
	p := &inputTranslator{
		mode:  "terminal",
		mouse: true,
		emit:  func(e sdlEvent) error { events = append(events, e); return nil },
	}
	p.shortcut = func(key int) error {
		shortcuts = append(shortcuts, key)
		if keyHasBinding("mouse_toggle", key) {
			return p.toggleMouse()
		}
		return nil
	}
	now := time.Unix(100, 0)
	// Uppercase Ctrl+G (e.g. Shift/Caps Lock) toggles.
	feed(t, p, now, "\x1b[71;6:1u")
	if p.mouse || len(shortcuts) != 1 || len(events) != 0 {
		t.Fatalf("uppercase Ctrl+G: mouse=%v shortcuts=%v events=%d", p.mouse, shortcuts, len(events))
	}
	// Repeat and release of Ctrl+G must not leak 'g' to the game.
	shortcuts = nil
	events = nil
	feed(t, p, now, "\x1b[103;5:2u", "\x1b[103;5:3u", "\x1b[71;6:2u", "\x1b[71;6:3u")
	if len(shortcuts) != 0 || len(events) != 0 {
		t.Fatalf("Ctrl+G repeat/release leaked shortcuts=%v events=%d", shortcuts, len(events))
	}
}

func TestGrabbedCSILessThanRequiresMouseFinalByte(t *testing.T) {
	var events []sdlEvent
	p := &inputTranslator{
		mode:  "terminal",
		mouse: true,
		emit:  func(e sdlEvent) error { events = append(events, e); return nil },
	}
	now := time.Unix(100, 0)
	for _, seq := range []string{"\x1b[<0;10;10X", "\x1b[<0;10;10u", "\x1b[<35;10;10~", "\x1b[<0;10;10A"} {
		feed(t, p, now, seq)
	}
	if len(events) != 0 || p.buttons != 0 || p.position {
		t.Fatalf("invalid CSI < accepted: events=%d buttons=%d position=%v", len(events), p.buttons, p.position)
	}
	feed(t, p, now, "\x1b[<0;10;10M", "\x1b[<0;10;10m")
	if len(events) != 2 {
		t.Fatalf("valid SGR mouse press/release produced %d events, want 2", len(events))
	}
}

func TestEdgeTurningStopsWhenNotPlayingMenuOrPaused(t *testing.T) {
	var events []sdlEvent
	es := &edgeState{}
	p := &inputTranslator{
		mode:      "terminal",
		mouse:     true,
		edgeState: es,
		emit:      func(e sdlEvent) error { events = append(events, e); return nil },
	}
	now := time.Unix(100, 0)
	p.resize(winSize{cols: 80, rows: 24})
	es.update(GameStats{Known: true, Playing: true, Menu: false})
	feed(t, p, now, "\x1b[<35;40;7M", "\x1b[<35;80;7M")
	if got := run(t, p, &events, &now, time.Second); got <= 0 {
		t.Fatalf("expected turning during active play, got %d", got)
	}

	// Menu open stops turning; closing resumes while still at the edge.
	es.update(GameStats{Known: true, Playing: true, Menu: true})
	if got := run(t, p, &events, &now, time.Second); got != 0 {
		t.Fatalf("turned %d while menu open", got)
	}
	es.update(GameStats{Known: true, Playing: true, Menu: false})
	if got := run(t, p, &events, &now, time.Second); got <= 0 {
		t.Fatalf("expected turning to resume after menu closed, got %d", got)
	}

	// Not playing stops turning; starting a level resumes.
	es.update(GameStats{Known: true, Playing: false, Menu: false})
	if got := run(t, p, &events, &now, time.Second); got != 0 {
		t.Fatalf("turned %d while not playing", got)
	}
	es.update(GameStats{Known: true, Playing: true, Menu: false})
	if got := run(t, p, &events, &now, time.Second); got <= 0 {
		t.Fatalf("expected turning to resume when playing, got %d", got)
	}

	// Unknown stats (stripped binary) keep turning allowed.
	es.update(GameStats{Known: false})
	if got := run(t, p, &events, &now, time.Second); got <= 0 {
		t.Fatalf("expected turning when stats unknown, got %d", got)
	}

	// Pause key toggles pause: repeat and release must not toggle again.
	es.update(GameStats{Known: true, Playing: true, Menu: false})
	feed(t, p, now, "\x1b[57362;1:1u", "\x1b[57362;1:2u", "\x1b[57362;1:3u")
	if got := run(t, p, &events, &now, time.Second); got != 0 {
		t.Fatalf("turned %d while paused", got)
	}
	// Second Pause press resumes.
	feed(t, p, now, "\x1b[57362u")
	if got := run(t, p, &events, &now, time.Second); got <= 0 {
		t.Fatalf("expected turning to resume after unpause, got %d", got)
	}

	// Leaving a level while paused clears pause for the next level.
	feed(t, p, now, "\x1b[57362u")
	es.update(GameStats{Known: true, Playing: false, Menu: false})
	es.update(GameStats{Known: true, Playing: true, Menu: false})
	if got := run(t, p, &events, &now, time.Second); got <= 0 {
		t.Fatalf("expected pause cleared after leaving level, got %d", got)
	}
}

func TestPixelMouseIgnoresStaleModeReport(t *testing.T) {
	var events []sdlEvent
	p := pixelTranslator(&events)
	r := Renderer{InputMode: "terminal", pixel: p.pixel}
	now := time.Now()
	feed(t, p, now, "\x1b[?1016;2$y")

	// Quick grab #1, release, grab #2 before grab #1's DECRPM arrives.
	_ = r.sendMouseTracking(true)
	p.mouse = true
	if err := p.toggleMouse(); err != nil {
		t.Fatal(err)
	}
	_ = r.sendMouseTracking(true)
	p.mouse = true

	// Stale reply from grab #1 must not enable pixel scaling while cell
	// reports are still in flight.
	feed(t, p, now, "\x1b[?1016;1$y")
	if p.pixels {
		t.Fatal("stale DECRPM reply switched to pixel scaling")
	}
	feed(t, p, now, "\x1b[<35;10;5M", "\x1b[<35;11;5M")
	if x, _ := motion(events); x != 16 {
		t.Fatalf("cell motion after stale reply = %d, want 16", x)
	}

	// Current reply from grab #2 enables pixel scaling.
	feed(t, p, now, "\x1b[?1016;1$y")
	if !p.pixels {
		t.Fatal("latest DECRPM reply did not enable pixel scaling")
	}
}
