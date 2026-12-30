package doom

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

func TestTerminalF12SequencesBecomeHUDHotkey(t *testing.T) {
	for _, tc := range []struct {
		seq  string
		want int
	}{
		{"\x1b[24~", hudToggleKey}, {"\x1b[24;2~", hudHideKey}, {"\x1b[24;5~", hudToggleKey},
		{"\x1b[23~", renderModeToggleKey}, {"\x1b[23;2~", renderModeToggleKey},
	} {
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		translator := &inputTranslator{mode: "terminal", emit: func(sdlEvent) error { t.Fatal("F12 sequence forwarded to Doom"); return nil }}
		ctx, cancel := context.WithCancel(context.Background())
		keys := make(chan int, 4)
		if _, err := writer.Write([]byte(tc.seq + "q")); err != nil {
			t.Fatal(err)
		}
		if err := readKeys(ctx, int(reader.Fd()), keys, cancel, translator); err != nil {
			t.Fatal(err)
		}
		reader.Close()
		writer.Close()
		if len(keys) != 1 || <-keys != tc.want {
			t.Fatalf("sequence %q produced keys %v, want %d", tc.seq, keys, tc.want)
		}
	}
}

func TestInputKeyMappings(t *testing.T) {
	for _, tc := range []struct{ code, scan, sym int }{
		{'w', 26, 'w'}, {'a', 4, 'a'}, {'s', 22, 's'}, {'d', 7, 'd'},
		{'Y', 28, 'y'}, {'N', 17, 'n'}, {32, 44, 32}, {13, 40, 13}, {27, 41, 27}, {9, 43, 9},
		{57350, 80, 1<<30 | 80}, {57351, 79, 1<<30 | 79}, {57352, 82, 1<<30 | 82}, {57353, 81, 1<<30 | 81},
		{57441, 225, 1<<30 | 225}, {57442, 224, 1<<30 | 224}, {57443, 226, 1<<30 | 226},
		{'1', 30, '1'}, {'2', 31, '2'}, {'3', 32, '3'}, {'4', 33, '4'}, {'5', 34, '5'}, {'6', 35, '6'}, {'7', 36, '7'},
	} {
		if scan, sym := keyMapping(tc.code); scan != tc.scan || sym != tc.sym {
			t.Errorf("code %d: %d/%d, want %d/%d", tc.code, scan, sym, tc.scan, tc.sym)
		}
	}
}

func TestInputQueueSerializationAndWrap(t *testing.T) {
	q, err := createInputQueue(filepath.Join(t.TempDir(), "input"))
	if err != nil {
		t.Fatal(err)
	}
	defer q.close()
	head := (*uint32)(unsafe.Pointer(&q.mapped[0]))
	tail := (*uint32)(unsafe.Pointer(&q.mapped[4]))
	atomic.StoreUint32(head, ^uint32(0)-1)
	atomic.StoreUint32(tail, ^uint32(0)-1)
	e := sdlEvent{}
	e.put(0, 0x300)
	e[12] = 1
	e.put(16, 26)
	e.put(20, 'w')
	for i := 0; i < inputCapacity; i++ {
		if err := q.push(e); err != nil {
			t.Fatal(err)
		}
	}
	if err := q.push(e); err == nil {
		t.Fatal("overwrote full queue")
	}
	if got := atomic.LoadUint32(head); got != inputCapacity-2 {
		t.Fatalf("wrapped head %d", got)
	}
	offset := 64 + (inputCapacity-2)*56
	if !reflect.DeepEqual(q.mapped[offset:offset+56], e[:]) {
		t.Fatal("event bytes differ")
	}
	atomic.AddUint32(tail, 1)
	if err := q.push(e); err != nil {
		t.Fatal(err)
	}
}

func TestInputTranslationTimingKittyAndModes(t *testing.T) {
	for _, mode := range []string{"choco", "terminal", "hybrid"} {
		t.Run(mode, func(t *testing.T) {
			var events []sdlEvent
			p := inputTranslator{mode: mode, emit: func(e sdlEvent) error { events = append(events, e); return nil }}
			now := time.Now()
			if err := p.key('s', 1, 0, false, now); err != nil {
				t.Fatal(err)
			}
			p.expire(now.Add(74 * time.Millisecond))
			if mode != "terminal" {
				if len(events) != 0 {
					t.Fatal("native keyboard mode injected key")
				}
				return
			}
			if len(events) != 1 || events[0][12] != 1 || binary.LittleEndian.Uint32(events[0][16:20]) != 22 {
				t.Fatal("keydown missing")
			}
			// A legacy report cannot distinguish autorepeat from a fresh tap.
			// Emit it as a repeat, but preserve the original bounded deadline.
			if err := p.key('s', 1, 0, false, now.Add(50*time.Millisecond)); err != nil {
				t.Fatal(err)
			}
			p.expire(now.Add(74 * time.Millisecond))
			if len(events) != 2 || events[1][13] != 1 {
				t.Fatal("legacy repeat was not emitted as a repeat")
			}
			p.expire(now.Add(75 * time.Millisecond))
			if len(events) != 3 || binary.LittleEndian.Uint32(events[2][:4]) != 0x301 || events[2][12] != 0 {
				t.Fatal("bounded tap release missing")
			}
			events = nil
			p.sequence("\x1b[?1u", now) // Kitty protocol reply without event-type flag.
			p.sequence("\x1b[119u", now)
			p.expire(now.Add(75 * time.Millisecond))
			if p.kittyReports || len(events) != 2 || events[1][12] != 0 {
				t.Fatal("reply without flag 2 did not use bounded legacy tap")
			}
			events = nil
			p.sequence("\x1b[?11u", now)
			p.sequence("\x1b[?1u", now) // A later reply without flag 2 clears negotiation.
			p.sequence("\x1b[119u", now)
			p.expire(now.Add(75 * time.Millisecond))
			if p.kittyReports || len(events) != 2 || events[1][12] != 0 {
				t.Fatal("near-miss reply retained Kitty release mode")
			}
			events = nil
			p.sequence("\x1b[119;1:1u", now)
			p.sequence("\x1b[119;1:2u", now)
			p.expire(now.Add(time.Hour))
			if len(events) != 2 {
				t.Fatal("Kitty press expired")
			}
			p.sequence("\x1b[119;1:3u", now)
			if len(events) != 3 || binary.LittleEndian.Uint32(events[2][:4]) != 0x301 {
				t.Fatal("Kitty release missing")
			}
			events = nil
			p.sequence("\x1b[1;5:1A", now)
			p.sequence("\x1b[1;1:3A", now)
			if len(events) != 4 || binary.LittleEndian.Uint32(events[0][16:20]) != 224 || binary.LittleEndian.Uint32(events[1][16:20]) != 82 {
				t.Fatal("modified arrow/modifier pairing missing")
			}
			events = nil
			p.sequence("\x1b[100u", now)
			p.expire(now.Add(time.Second))
			if len(events) != 2 || events[1][12] != 0 {
				t.Fatal("CSI-u without release support left key held")
			}
			events = nil
			p.sequence("\x1b[?11u", now)
			p.sequence("\x1b[A", now)
			p.expire(now.Add(time.Second))
			if len(events) != 1 {
				t.Fatal("negotiated Kitty arrow expired")
			}
			p.sequence("\x1b[1;1:3A", now)
			if len(events) != 2 || events[1][12] != 0 {
				t.Fatal("negotiated arrow not released")
			}
			for _, nearMiss := range []string{"\x1b[?111u", "\x1b[?2;11u", "\x1b[?u", "\x1b[?31u"} {
				probe := inputTranslator{mode: "terminal", emit: func(sdlEvent) error { return nil }}
				if err := probe.sequence(nearMiss, now); err != nil {
					t.Fatal(err)
				}
				if probe.kittyReports {
					t.Fatalf("near-miss Kitty reply %q enabled release reporting", nearMiss)
				}
			}
			for _, validReply := range []struct {
				seq  string
				want bool
			}{{"\x1b[?1u", false}, {"\x1b[?3u", true}, {"\x1b[?11u", true}, {"\x1b[?15u", true}} {
				probe := inputTranslator{mode: "terminal", emit: func(sdlEvent) error { return nil }}
				if err := probe.sequence(validReply.seq, now); err != nil {
					t.Fatal(err)
				}
				if probe.kittyReports != validReply.want {
					t.Fatalf("Kitty reply %q enabled release reporting = %v, want %v", validReply.seq, probe.kittyReports, validReply.want)
				}
			}
			probeEvents := 0
			probe := inputTranslator{mode: "terminal", emit: func(sdlEvent) error { probeEvents++; return nil }}
			if err := probe.sequence("\x1b[119;1:4u", now); err != nil {
				t.Fatal(err)
			}
			if probeEvents != 0 {
				t.Fatal("invalid Kitty event action emitted input")
			}
		})
	}
}

func TestInputMouseTranslation(t *testing.T) {
	for _, mode := range []string{"choco", "terminal", "hybrid"} {
		t.Run(mode, func(t *testing.T) {
			var events []sdlEvent
			p := inputTranslator{mode: mode, emit: func(e sdlEvent) error { events = append(events, e); return nil }}
			now := time.Now()
			p.sequence("\x1b[<0;10;20M", now)
			if len(events) != 0 {
				t.Fatal("mouse injected while disabled")
			}
			p.toggleMouse()
			for _, seq := range []string{"\x1b[<0;10;20M", "\x1b[<32;13;18M", "\x1b[<0;13;18m", "\x1b[<2;13;18M"} {
				if err := p.sequence(seq, now); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "choco" {
				if len(events) != 0 {
					t.Fatal("native mode injected mouse")
				}
				return
			}
			if len(events) != 4 || events[0][16] != 1 || events[3][16] != 3 {
				t.Fatal("mouse buttons missing")
			}
			if int32(binary.LittleEndian.Uint32(events[1][28:32])) != 24 || int32(binary.LittleEndian.Uint32(events[1][32:36])) != -16 {
				t.Fatal("relative motion wrong")
			}
			p.toggleMouse()
			if len(events) != 5 || binary.LittleEndian.Uint32(events[4][:4]) != 0x402 {
				t.Fatal("toggle left button held")
			}
		})
	}
}

func TestTerminalReleaseClearsHeldKeysAndMouseButtons(t *testing.T) {
	var events []sdlEvent
	var shortcuts []int
	p := inputTranslator{mode: "terminal", emit: func(e sdlEvent) error { events = append(events, e); return nil }}
	p.shortcut = func(key int) error {
		shortcuts = append(shortcuts, key)
		if keyHasBinding("mouse_toggle", key) {
			return p.toggleMouse()
		}
		return nil
	}
	now := time.Now()
	if err := p.key('w', 1, 0, true, now); err != nil {
		t.Fatal(err)
	}
	p.mouse = true
	if err := p.sequence("\x1b[<0;10;10M", now); err != nil {
		t.Fatal(err)
	}
	if err := p.sequence("\x1b[<2;10;10M", now); err != nil {
		t.Fatal(err)
	}
	if err := p.sequence("\x1b[O", now); err != nil {
		t.Fatal(err)
	}
	if len(events) != 6 || binary.LittleEndian.Uint32(events[3][:4]) != 0x301 || binary.LittleEndian.Uint32(events[4][:4]) != 0x402 || binary.LittleEndian.Uint32(events[5][:4]) != 0x402 {
		t.Fatalf("focus loss events = %v, want key up and both button ups", len(events))
	}
	if len(p.held) != 0 || p.buttons != 0 || p.mouse || p.position {
		t.Fatalf("focus loss left input active: held=%d buttons=%d mouse=%v position=%v", len(p.held), p.buttons, p.mouse, p.position)
	}
	if len(shortcuts) != 1 || shortcuts[0] != int('m') {
		t.Fatalf("focus loss shortcuts = %v, want [mouse toggle]", shortcuts)
	}
}

func TestTerminalClickToGrabConsumesInitiatingPress(t *testing.T) {
	var events []sdlEvent
	var shortcuts []int
	p := inputTranslator{mode: "terminal", emit: func(e sdlEvent) error { events = append(events, e); return nil }}
	p.clickToGrab = true
	p.shortcut = func(key int) error {
		shortcuts = append(shortcuts, key)
		if keyHasBinding("mouse_toggle", key) {
			return p.toggleMouse()
		}
		return nil
	}
	now := time.Now()
	for _, seq := range []string{"\x1b[<32;10;10M", "\x1b[<64;10;10M", "\x1b[<0;10;10M"} {
		if err := p.sequence(seq, now); err != nil {
			t.Fatal(err)
		}
	}
	if len(shortcuts) != 1 || shortcuts[0] != int('m') {
		t.Fatalf("grab shortcuts = %v, want [mouse toggle]", shortcuts)
	}
	if len(events) != 0 {
		t.Fatalf("initiating and ineligible clicks emitted %d gameplay events", len(events))
	}
	if p.clickToGrab || !p.mouse {
		t.Fatalf("click-to-grab state after eligible press: armed=%v mouse=%v", p.clickToGrab, p.mouse)
	}
}

func TestTerminalCtrlGtogglesMouseGrab(t *testing.T) {
	var shortcuts []int
	p := inputTranslator{mode: "terminal", clickToGrab: true, emit: func(sdlEvent) error { return nil }}
	p.shortcut = func(key int) error {
		shortcuts = append(shortcuts, key)
		if keyHasBinding("mouse_toggle", key) {
			return p.toggleMouse()
		}
		return nil
	}
	if err := p.sequence("\x1b[103;5u", time.Now()); err != nil {
		t.Fatal(err)
	}
	if !p.mouse || p.clickToGrab {
		t.Fatalf("Ctrl+G while released: mouse=%v clickToGrab=%v, want grabbed", p.mouse, p.clickToGrab)
	}
	if err := p.sequence("\x1b[103;5u", time.Now()); err != nil {
		t.Fatal(err)
	}
	if p.mouse || !p.clickToGrab {
		t.Fatalf("Ctrl+G while grabbed: mouse=%v clickToGrab=%v, want released", p.mouse, p.clickToGrab)
	}
	if len(shortcuts) != 2 || shortcuts[0] != int('m') || shortcuts[1] != int('m') {
		t.Fatalf("Ctrl+G shortcuts = %v, want two mouse toggles", shortcuts)
	}
}

func TestTerminalReleasedMouseTrackingRetainsButtonsOnly(t *testing.T) {
	got := terminalMouseTracking(false)
	for _, want := range []string{"\x1b[?1003l", "\x1b[?1000h", "\x1b[?1006h", "\x1b[?1004h"} {
		if !strings.Contains(got, want) {
			t.Fatalf("released tracking %q missing %q", got, want)
		}
	}
}

func TestInputMouseResolutionScaling(t *testing.T) {
	for _, tc := range []struct {
		cols      int
		override  int
		wantScale int
	}{
		{cols: 0, wantScale: 8},    // default fallback
		{cols: 80, wantScale: 16},  // coarse grid -> higher sensitivity
		{cols: 120, wantScale: 10}, // intermediate terminal size
		{cols: 160, wantScale: 8},  // standard doom terminal resolution
		{cols: 200, wantScale: 6},
		{cols: 240, wantScale: 5},
		{cols: 320, wantScale: 4},              // fine grid -> lower sensitivity
		{cols: 500, wantScale: 4},              // clamped to minMouseScale (4)
		{cols: 40, wantScale: 16},              // clamped to maxMouseScale (16)
		{cols: 160, override: 6, wantScale: 6}, // explicit override
	} {
		p := inputTranslator{cols: tc.cols, mouseScale: tc.override}
		if got := p.sensitivity(); got != tc.wantScale {
			t.Errorf("cols=%d override=%d: sensitivity = %d, want %d", tc.cols, tc.override, got, tc.wantScale)
		}
	}
}

func TestInputMouseJitterFreeAndSweep(t *testing.T) {
	var events []sdlEvent
	p := inputTranslator{
		mode: "terminal",
		cols: 160, // standard grid -> scale = 8
		emit: func(e sdlEvent) error { events = append(events, e); return nil },
	}
	now := time.Now()
	p.toggleMouse()

	// Initial position at (100, 100)
	if err := p.sequence("\x1b[<0;100;100M", now); err != nil {
		t.Fatal(err)
	}

	// 1. Single-cell fine adjustments: ensure clean, jitter-free delta mapping without deadzones or skips
	singleCellTests := []struct {
		seq    string
		wantDx int32
		wantDy int32
	}{
		{"\x1b[<32;101;100M", 8, 0},   // +1 cell X -> exactly +8 units
		{"\x1b[<32;100;100M", -8, 0},  // -1 cell X -> exactly -8 units
		{"\x1b[<32;100;101M", 0, 8},   // +1 cell Y -> exactly +8 units
		{"\x1b[<32;100;100M", 0, -8},  // -1 cell Y -> exactly -8 units
		{"\x1b[<32;101;101M", 8, 8},   // diagonal single-cell adjustment
		{"\x1b[<32;100;100M", -8, -8}, // diagonal single-cell return
	}

	for _, sc := range singleCellTests {
		events = nil
		if err := p.sequence(sc.seq, now); err != nil {
			t.Fatal(err)
		}
		if len(events) != 1 || binary.LittleEndian.Uint32(events[0][:4]) != 0x400 {
			t.Fatalf("expected 1 motion event, got %d", len(events))
		}
		gotDx := int32(binary.LittleEndian.Uint32(events[0][28:32]))
		gotDy := int32(binary.LittleEndian.Uint32(events[0][32:36]))
		if gotDx != sc.wantDx || gotDy != sc.wantDy {
			t.Errorf("seq %s: got dx=%d dy=%d, want dx=%d dy=%d", sc.seq, gotDx, gotDy, sc.wantDx, sc.wantDy)
		}
	}

	// 2. Full mouse drags: ensure responsive 90° - 180° turns within terminal bounds
	// A 20-cell drag produces 160 units (~90° turn)
	events = nil
	if err := p.sequence("\x1b[<32;120;100M", now); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("expected motion event for 20-cell drag, got %d", len(events))
	}
	turn90Dx := int32(binary.LittleEndian.Uint32(events[0][28:32]))
	if turn90Dx != 160 {
		t.Errorf("20-cell drag: got dx=%d, want 160 (quarter-turn / 90° responsiveness)", turn90Dx)
	}

	// A 40-cell drag produces 320 units (~180° turn)
	events = nil
	if err := p.sequence("\x1b[<32;160;100M", now); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("expected motion event for 40-cell drag, got %d", len(events))
	}
	turn180Dx := int32(binary.LittleEndian.Uint32(events[0][28:32]))
	if turn180Dx != 320 {
		t.Errorf("40-cell drag: got dx=%d, want 320 (half-turn / 180° responsiveness)", turn180Dx)
	}
}

func TestGameplayReaderPTY(t *testing.T) {
	master, slave := testPTY(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events := make(chan sdlEvent, 32)
	p := &inputTranslator{mode: "terminal", emit: func(e sdlEvent) error { events <- e; return nil }}
	keys, closeInput, err := openKeyboard(ctx, slave, cancel, p)
	if err != nil {
		t.Fatal(err)
	}
	defer closeInput()
	master.Write([]byte("s\x1b[A\x1b"))
	wantDown := map[int]bool{22: false, 82: false, 41: false}
	wantUp := map[int]bool{22: false, 82: false, 41: false}
	deadline := time.After(time.Second)
	for count := 0; count < 6; count++ {
		select {
		case e := <-events:
			scan := int(binary.LittleEndian.Uint32(e[16:20]))
			if e[12] == 1 {
				wantDown[scan] = true
			} else {
				wantUp[scan] = true
			}
		case <-deadline:
			t.Fatal("incomplete timed presses")
		}
	}
	for scan, down := range wantDown {
		if !down || !wantUp[scan] {
			t.Fatalf("unpaired key %d", scan)
		}
	}
	select {
	case k := <-keys:
		t.Fatalf("gameplay leaked shortcut %d", k)
	default:
	}
	master.Write([]byte("v\x1b[118;1:1u"))
	for range 2 {
		select {
		case key := <-keys:
			if key != 'v' {
				t.Fatalf("view shortcut = %d", key)
			}
		case <-time.After(time.Second):
			t.Fatal("view shortcut lost")
		}
	}
	master.Write([]byte("\x1b[109;1:1u\x1b[113;1:1u"))
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("Kitty quit failed")
	}
}

func testPTY(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { master.Close() })
	if err := unix.IoctlSetPointerInt(int(master.Fd()), unix.TIOCSPTLCK, 0); err != nil {
		t.Fatal(err)
	}
	n, err := unix.IoctlGetInt(int(master.Fd()), unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { slave.Close() })
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 120, Row: 12}); err != nil {
		t.Fatal(err)
	}
	return master, slave
}

func TestKeyboardRawKeysQuitAndRestore(t *testing.T) {
	for _, quit := range []string{"q", "Q", "\x03", "\x1b[21~"} {
		t.Run(fmt.Sprintf("quit-%q", quit), func(t *testing.T) {
			master, slave := testPTY(t)
			before, err := term.GetState(int(slave.Fd()))
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			keys, closeInput, err := openKeyboard(ctx, slave, cancel)
			if err != nil {
				t.Fatal(err)
			}
			defer closeInput()
			if _, err := master.Write([]byte("rRvVmMiIcC")); err != nil {
				t.Fatal(err)
			}
			for _, want := range []byte("rRvVmMiIcC") {
				select {
				case got := <-keys:
					if got != int(want) {
						t.Fatalf("key = %d, want %d", got, want)
					}
				case <-time.After(time.Second):
					t.Fatal("raw key required Enter or blocked")
				}
			}
			if _, err := master.Write([]byte(quit)); err != nil {
				t.Fatal(err)
			}
			select {
			case <-ctx.Done():
			case <-time.After(time.Second):
				t.Fatal("quit did not cancel")
			}
			if err := closeInput(); err != nil {
				t.Fatal(err)
			}
			after, err := term.GetState(int(slave.Fd()))
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatalf("terminal not restored: %v", err)
			}
		})
	}
}

func TestKeyboardIdleCancellationAndNonterminal(t *testing.T) {
	_, slave := testPTY(t)
	before, err := term.GetState(int(slave.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	_, closeInput, err := openKeyboard(ctx, slave, cancel)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	start := time.Now()
	if err := closeInput(); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("idle reader blocked teardown")
	}
	after, err := term.GetState(int(slave.Fd()))
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("cancellation left input raw: %v", err)
	}
	f, err := os.CreateTemp(t.TempDir(), "input")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	keys, closeInput, err := openKeyboard(context.Background(), f, func() {})
	if err != nil || keys != nil {
		t.Fatalf("nonterminal input: %v %v", keys, err)
	}
	if err := closeInput(); err != nil {
		t.Fatal(err)
	}
}

func TestKeyboardInterruptedEscape(t *testing.T) {
	for _, input := range []string{"\x1bq", "\x1b[\x03"} {
		t.Run(fmt.Sprintf("input-%q", input), func(t *testing.T) {
			master, slave := testPTY(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			_, closeInput, err := openKeyboard(ctx, slave, cancel)
			if err != nil {
				t.Fatal(err)
			}
			defer closeInput()
			if _, err := master.Write([]byte(input)); err != nil {
				t.Fatal(err)
			}
			select {
			case <-ctx.Done():
			case <-time.After(time.Second):
				t.Fatal("escape delayed quit")
			}
		})
	}
}

func TestKeyboardQuitBypassesFullEventQueue(t *testing.T) {
	master, slave := testPTY(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, closeInput, err := openKeyboard(ctx, slave, cancel)
	if err != nil {
		t.Fatal(err)
	}
	defer closeInput()
	// Do not consume mode events: quitting must work even when the renderer
	// is busy and the event buffer is full.
	if _, err := master.Write([]byte(strings.Repeat("rIvVm", 128) + "\x1b[21~")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("queued mode/info events delayed quit")
	}
}

func TestKeyboardEscapeReportsAndFragmentedF10(t *testing.T) {
	master, slave := testPTY(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keys, closeInput, err := openKeyboard(ctx, slave, cancel)
	if err != nil {
		t.Fatal(err)
	}
	defer closeInput()
	// Mouse releases end in m, and modified keys can contain hotkey letters.
	if _, err := master.Write([]byte("\x1b[<0;10;20m\x1b[1;2R\x1bOPv")); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-keys:
		if got != 'v' {
			t.Fatalf("escape report leaked hotkey %d", got)
		}
	case <-time.After(time.Second):
		t.Fatal("key after escape reports missing")
	}
	for _, part := range []string{"\x1b", "[", "2", "1"} {
		if _, err := master.Write([]byte(part)); err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Millisecond)
		if ctx.Err() != nil {
			t.Fatal("incomplete F10 canceled session")
		}
	}
	if _, err := master.Write([]byte("~")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("fragmented F10 did not quit")
	}
}

func TestSessionStartupErrorRestoresInput(t *testing.T) {
	_, slave := testPTY(t)
	before, err := term.GetState(int(slave.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	runner, _ := testRunner(t)
	runner.Binary = "/loom-doom-missing-binary"
	if err := RunSession(context.Background(), runner, Renderer{In: slave, Out: slave}, 35); err == nil {
		t.Fatal("accepted nonexistent runner")
	}
	after, err := term.GetState(int(slave.Fd()))
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("error left input raw: %v", err)
	}
}

func TestSessionQuitReapsChildAndRestoresInput(t *testing.T) {
	master, slave := testPTY(t)
	before, err := term.GetState(int(slave.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	runner, path := testRunner(t)
	runner.Env = append(runner.Env, "LOOM_DOOM_TEST_WAIT=1")
	// Keep this test independent of any live or stale default capture mapping.
	// A PTY output left undrained could otherwise fill and block Draw.
	out, err := os.CreateTemp(t.TempDir(), "render-output")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- RunSession(ctx, runner, Renderer{In: slave, Out: out}, 35) }()
	var pid int
	for ctx.Err() == nil {
		data, err := os.ReadFile(path)
		if err == nil {
			pid, _ = strconv.Atoi(string(data))
		}
		if pid != 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := master.Write([]byte("q")); err != nil {
		t.Error(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		cancel()
		if pid != 0 {
			_ = syscall.Kill(-pid, syscall.SIGKILL)
		}
		<-done
		t.Fatal("session did not finish after quit")
	}
	if pid == 0 {
		t.Fatal("child did not start")
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child still exists: %v", err)
	}
	after, err := term.GetState(int(slave.Fd()))
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("session left input raw: %v", err)
	}
}

// Releases of keys still held at quit must be consumed, not left for the shell.
func TestSessionQuitDrainsLateKeyReleases(t *testing.T) {
	master, slave := testPTY(t)
	runner, _ := testRunner(t)
	runner.Mode = "terminal"
	runner.Env = append(runner.Env, "LOOM_DOOM_TEST_WAIT=1")
	out, err := os.CreateTemp(t.TempDir(), "render-output")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- RunSession(ctx, runner, Renderer{In: slave, Out: out}, 35) }()
	waitOutput := func(want string) {
		for ctx.Err() == nil {
			data, err := os.ReadFile(out.Name())
			if err == nil && strings.Contains(string(data), want) {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("no %q in output", want)
	}
	waitOutput("\x1b[>11u")
	if _, err := master.Write([]byte("q")); err != nil {
		t.Fatal(err)
	}
	waitOutput("\x1b[<u\x1b[c")
	if _, err := master.Write([]byte("\x1b[99;5:3u\x1b[100;5:3u\x1b[?62;22c")); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	// Cooked mode holds input back until a newline, so send one.
	if _, err := master.Write([]byte("\n")); err != nil {
		t.Fatal(err)
	}
	var buf [128]byte
	n, err := slave.Read(buf[:])
	if err != nil || string(buf[:n]) != "\n" {
		t.Fatalf("shell would read %q: %v", buf[:n], err)
	}
}

// In active play a slip while moving or firing must not end a terminal game.
func TestQuitKeysHeldBackInPlay(t *testing.T) {
	play := GameStats{Known: true, Playing: true}
	menu := GameStats{Known: true, Playing: true, Menu: true}
	for _, tc := range []struct {
		name  string
		stats GameStats
		input string
		quit  bool
	}{
		{"q in play", play, "q", false},
		{"Ctrl+C in play", play, "\x03", false},
		{"Alt+q in play", play, "\x1bq", false},
		{"Kitty q in play", play, "\x1b[113;1:1u", false},
		{"Kitty Ctrl+C in play", play, "\x1b[99;5:1u", false},
		{"F10 in play", play, "\x1b[21~", true},
		{"Kitty F10 in play", play, "\x1b[57373;1:1u", true},
		{"F10 with event type in play", play, "\x1b[21;1:1~", true},
		{"q in menu", menu, "q", true},
		{"Kitty Ctrl+C in menu", menu, "\x1b[99;5:1u", true},
		{"q outside play", GameStats{Known: true}, "q", true},
		{"Ctrl+C with unknown state", GameStats{}, "\x03", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			master, slave := testPTY(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			state := &edgeState{}
			state.update(tc.stats)
			p := &inputTranslator{mode: "terminal", edgeState: state, emit: func(sdlEvent) error { return nil }}
			keys, closeInput, err := openKeyboard(ctx, slave, cancel, p)
			if err != nil {
				t.Fatal(err)
			}
			defer closeInput()
			// The view key after the input shows that the input was read.
			if _, err := master.Write([]byte(tc.input + "v")); err != nil {
				t.Fatal(err)
			}
			quit := false
			select {
			case <-ctx.Done():
				quit = true
			case <-keys:
				quit = ctx.Err() != nil
			case <-time.After(time.Second):
				t.Fatal("input not read")
			}
			if quit != tc.quit {
				t.Fatalf("quit = %v, want %v", quit, tc.quit)
			}
		})
	}
}

func TestTerminalPlayKeys(t *testing.T) {
	const ctrl, use, w, shift = 224, 44, 26, 225
	play := &edgeState{}
	play.update(GameStats{Known: true, Playing: true})
	var got []string
	p := &inputTranslator{mode: "terminal", edgeState: play, spaceShoots: true, emit: func(e sdlEvent) error {
		got = append(got, fmt.Sprintf("%d:%d", binary.LittleEndian.Uint32(e[16:20]), e[12]))
		return nil
	}}
	check := func(name string, keys [][3]int, want ...string) {
		t.Helper()
		got = nil
		for _, k := range keys {
			if err := p.key(k[0], k[1], k[2], true, time.Now()); err != nil {
				t.Fatal(err)
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("%s: events = %v, want %v", name, got, want)
		}
	}
	ev := func(scan, down int) string { return fmt.Sprintf("%d:%d", scan, down) }
	check("fire while walking", [][3]int{{' ', 1, 0}, {'w', 1, 0}, {'w', 3, 0}, {' ', 3, 0}},
		ev(ctrl, 1), ev(w, 1), ev(w, 0), ev(ctrl, 0))
	check("use", [][3]int{{'e', 1, 0}, {'e', 3, 0}}, ev(use, 1), ev(use, 0))
	check("Ctrl held after fire key", [][3]int{{ctrlCode, 1, 4}, {' ', 1, 4}, {' ', 3, 4}, {ctrlCode, 3, 0}},
		ev(ctrl, 1), ev(ctrl, 1), ev(ctrl, 0))
	check("fire key held after Ctrl", [][3]int{{' ', 1, 0}, {ctrlCode, 1, 4}, {ctrlCode, 3, 0}, {' ', 3, 0}},
		ev(ctrl, 1), ev(ctrl, 1), ev(ctrl, 0))
	check("fire while running", [][3]int{{shift - 225 + 57441, 1, 1}, {' ', 1, 1}, {' ', 3, 1}},
		ev(shift, 1), ev(ctrl, 1), ev(ctrl, 0))
	p.releaseInput()

	got = nil
	for _, seq := range []string{"\x1b[57448;5:1u", "\x1b[1;5:1C", "\x1b[1;5:3C", "\x1b[57448;5:3u", "\x1b[57447;2:1u", "\x1b[57447;2:3u"} {
		if err := p.sequence(seq, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{ev(ctrl, 1), ev(ctrl, 1), ev(79, 1), ev(ctrl, 1), ev(79, 0), ev(ctrl, 0), ev(shift, 1), ev(shift, 0)}; !slices.Equal(got, want) {
		t.Fatalf("right Ctrl and Shift: events = %v, want %v", got, want)
	}
	p.releaseInput()

	check("Alt fires while walking", [][3]int{{altCode, 1, 2}, {'w', 1, 2}, {'w', 3, 2}, {altCode, 3, 2}},
		ev(ctrl, 1), ev(ctrl, 1), ev(w, 1), ev(ctrl, 1), ev(w, 0), ev(ctrl, 0))
	p.releaseInput()
	check("one of two fire keys released", [][3]int{{' ', 1, 0}, {altCode, 1, 2}, {altCode, 3, 2}, {' ', 3, 0}},
		ev(ctrl, 1), ev(ctrl, 1), ev(ctrl, 0))
	p.spaceShoots = false
	check("Space uses by default", [][3]int{{' ', 1, 0}, {' ', 3, 0}, {altCode, 1, 2}, {altCode, 3, 2}},
		ev(use, 1), ev(use, 0), ev(ctrl, 1), ev(ctrl, 0))
	p.spaceShoots = true

	check("press in play", [][3]int{{' ', 1, 0}}, ev(ctrl, 1))
	play.update(GameStats{Known: true, Playing: true, Menu: true})
	check("release in menu", [][3]int{{' ', 3, 0}}, ev(ctrl, 0))
	check("menu keys unchanged", [][3]int{{' ', 1, 0}, {' ', 3, 0}}, ev(use, 1), ev(use, 0))
}

func TestRendererPTYInfoAndTerminalCleanup(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprintf("error-%v", fail), func(t *testing.T) {
			master, slave := testPTY(t)
			reader := makeSHM(t, 2)
			if fail {
				f, err := os.OpenFile(reader.file.Name(), os.O_WRONLY, 0)
				if err != nil {
					t.Fatal(err)
				}
				_, err = f.WriteAt([]byte{0, 0, 0, 0}, 8)
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			keys := make(chan int, 2)
			keys <- 'i'
			keys <- 'm'
			done := make(chan error, 1)
			go func() { done <- (Renderer{Out: slave, Mode: RenderHalf, keys: keys}).Run(ctx.Done(), reader, 35) }()
			var output strings.Builder
			finished := false
			var renderErr error
			deadline := time.Now().Add(3 * time.Second)
			for time.Now().Before(deadline) {
				poll := []unix.PollFd{{Fd: int32(master.Fd()), Events: unix.POLLIN}}
				if _, err := unix.Poll(poll, 20); err != nil {
					if errors.Is(err, unix.EINTR) {
						continue
					}
					t.Fatal(err)
				}
				if poll[0].Revents&unix.POLLIN != 0 {
					buf := make([]byte, 65536)
					n, err := unix.Read(int(master.Fd()), buf)
					if err != nil {
						if errors.Is(err, unix.EINTR) {
							continue
						}
						t.Fatal(err)
					}
					output.Write(buf[:n])
				}
				if strings.Contains(output.String(), "FPS") {
					cancel()
				}
				if !finished {
					select {
					case renderErr = <-done:
						finished = true
					default:
					}
				}
				if finished && strings.Contains(output.String(), "\x1b[?25h") {
					break
				}
			}
			cancel()
			if !finished {
				renderErr = <-done
			}
			if (renderErr != nil) != fail {
				t.Fatalf("render error = %v", renderErr)
			}
			got := output.String()
			for _, want := range []string{"\x1b[?25l", "\x1b[?7l", "\x1b[?7h", "\x1b[?25h", "\x1b[?1000l", "\x1b[?1006l"} {
				if !strings.Contains(got, want) {
					t.Errorf("missing terminal state sequence %q", want)
				}
			}
			if !fail && (!strings.Contains(got, "\x1b[?1000h") || !strings.Contains(got, "\x1b[?1006h") || !strings.Contains(got, "FPS") || strings.Contains(got, "\x1b[13;1H")) {
				t.Fatal("info missing or drawing overflowed height")
			}
		})
	}
}

func TestGameplayKeysPassCleanlyWithoutInterception(t *testing.T) {
	master, slave := testPTY(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events := make(chan sdlEvent, 64)
	p := &inputTranslator{
		mode: "terminal",
		emit: func(e sdlEvent) error {
			events <- e
			return nil
		},
	}
	keys, closeInput, err := openKeyboard(ctx, slave, cancel, p)
	if err != nil {
		t.Fatal(err)
	}
	defer closeInput()

	testInputs := []struct {
		input    string
		wantScan int
	}{
		{"w", 26}, {"W", 26},
		{"a", 4}, {"A", 4},
		{"s", 22}, {"S", 22},
		{"d", 7}, {"D", 7},
		{" ", 44},
		{"e", 8}, {"E", 8},
		{"\t", 43},
		{"1", 30}, {"2", 31}, {"3", 32}, {"4", 33}, {"5", 34}, {"6", 35}, {"7", 36},
		{"f", 9}, {"F", 9},
	}

	for _, tc := range testInputs {
		for len(events) > 0 {
			<-events
		}
		if _, err := master.Write([]byte(tc.input)); err != nil {
			t.Fatal(err)
		}
		found := false
		deadline := time.After(time.Second)
		for !found {
			select {
			case e := <-events:
				scan := int(binary.LittleEndian.Uint32(e[16:20]))
				if scan == tc.wantScan && e[12] == 1 {
					found = true
				}
			case <-deadline:
				t.Fatalf("input %q timed out waiting for keydown scan %d", tc.input, tc.wantScan)
			}
		}
		// Ensure nothing leaked into UI keys channel
		select {
		case k := <-keys:
			t.Fatalf("input %q leaked to UI keys: %d", tc.input, k)
		default:
		}
	}

	// Verify CSI-u gameplay keys ('s' = 115, 'f' = 102) emit game events and do not leak
	for _, csi := range []struct {
		seq      string
		wantScan int
	}{
		{"\x1b[115;1:1u", 22}, // 's'
		{"\x1b[102;1:1u", 9},  // 'f'
		{"\x1b[119;1:1u", 26}, // 'w'
	} {
		for len(events) > 0 {
			<-events
		}
		if _, err := master.Write([]byte(csi.seq)); err != nil {
			t.Fatal(err)
		}
		found := false
		deadline := time.After(time.Second)
		for !found {
			select {
			case e := <-events:
				scan := int(binary.LittleEndian.Uint32(e[16:20]))
				if scan == csi.wantScan && e[12] == 1 {
					found = true
				}
			case <-deadline:
				t.Fatalf("CSI-u %q timed out waiting for keydown scan %d", csi.seq, csi.wantScan)
			}
		}
		select {
		case k := <-keys:
			t.Fatalf("CSI-u %q leaked to UI keys: %d", csi.seq, k)
		default:
		}
	}

	// Verify 'v' and 'V' are intercepted as UI shortcuts and NOT emitted as game events
	for _, vKey := range []byte{'v', 'V'} {
		if _, err := master.Write([]byte{vKey}); err != nil {
			t.Fatal(err)
		}
		select {
		case k := <-keys:
			if k != int(vKey) {
				t.Fatalf("expected UI key %q, got %d", vKey, k)
			}
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for UI key %q", vKey)
		}
		select {
		case e := <-events:
			t.Fatalf("UI key %q emitted game event: %+v", vKey, e)
		default:
		}
	}
}
