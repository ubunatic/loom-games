package doom

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// openKeyboard owns terminal input for the session. Polling bounds shutdown
// latency without closing stdin or leaving a blocked reader behind.
func openKeyboard(ctx context.Context, in *os.File, cancel context.CancelFunc, options ...*inputTranslator) (<-chan int, func() error, error) {
	if in == nil {
		in = os.Stdin
	}
	fd := int(in.Fd())
	if !term.IsTerminal(fd) {
		return nil, func() error { return nil }, nil
	}
	state, err := term.MakeRaw(fd)
	if err != nil {
		return nil, nil, fmt.Errorf("keyboard raw mode: %w", err)
	}
	inputCtx, stop := context.WithCancel(ctx)
	keys := make(chan int, 32)
	done := make(chan struct{})
	var readErr error
	go func() {
		defer close(done)
		defer close(keys)
		readErr = readKeys(inputCtx, fd, keys, cancel, options...)
		if readErr != nil {
			cancel()
		}
	}()
	var once sync.Once
	var closeErr error
	closeInput := func() error {
		once.Do(func() {
			stop()
			<-done
			var exitErr error
			if len(options) > 0 && options[0] != nil && options[0].beforeRestore != nil {
				exitErr = options[0].beforeRestore(fd)
			}
			closeErr = errors.Join(readErr, exitErr, term.Restore(fd, state))
		})
		return closeErr
	}
	return keys, closeInput, nil
}

var deviceAttributesReply = regexp.MustCompile(`\x1b\[\?[0-9;]*c`)

// drainUntilDeviceAttributes discards input until a DA1 reply, the timeout or
// a read failure. Only the input reader's owner may call it, after it stopped.
func drainUntilDeviceAttributes(fd int, timeout time.Duration) {
	poll := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	var buf [256]byte
	var tail []byte
	for deadline := time.Now().Add(timeout); time.Now().Before(deadline); {
		n, err := unix.Poll(poll, 20)
		if errors.Is(err, unix.EINTR) || err == nil && n == 0 {
			continue
		}
		if err != nil || poll[0].Revents&unix.POLLIN == 0 {
			return
		}
		n, err = unix.Read(fd, buf[:])
		if errors.Is(err, unix.EINTR) || errors.Is(err, unix.EAGAIN) {
			continue
		}
		if err != nil || n == 0 {
			return
		}
		tail = append(tail, buf[:n]...)
		if deviceAttributesReply.Match(tail) {
			return
		}
		if len(tail) > 64 {
			tail = tail[len(tail)-64:]
		}
	}
}

func readKeys(ctx context.Context, fd int, keys chan<- int, cancel context.CancelFunc, options ...*inputTranslator) error {
	var translator *inputTranslator
	if len(options) > 0 {
		translator = options[0]
	}
	if translator != nil {
		if term.IsTerminal(fd) {
			translator.resize(terminalSize(fd))
		}
		translator.shortcut = func(key int) error {
			if keyHasBinding("quit", key) {
				if key != forceQuitKey && translator.quitHeldBack() {
					return nil
				}
				cancel()
				return nil
			}
			if translator.mouseGrab != nil && translator.mode == "terminal" && keyHasBinding("mouse_toggle", key) {
				want := !translator.mouse
				err := translator.setMouse(want)
				translator.mouseGrab.request(want)
				return err
			}
			select {
			case keys <- key:
				regrab := translator.captureRegrab != nil && translator.captureRegrab()
				if (translator.mode != "capture" || !regrab) && keyHasBinding("mouse_toggle", key) {
					return translator.toggleMouse()
				}
			default:
			}
			return nil
		}
	}
	poll := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	var buf [1]byte
	var sequence []byte
	var sequenceAt, sizedAt time.Time
	watchSize := translator != nil && term.IsTerminal(fd)
	for ctx.Err() == nil {
		if watchSize && time.Since(sizedAt) >= 100*time.Millisecond {
			sizedAt = time.Now()
			translator.resize(terminalSize(fd))
		}
		if translator != nil {
			if err := translator.expire(time.Now()); err != nil {
				return err
			}
			if err := translator.tick(time.Now()); err != nil {
				return err
			}
		}
		if len(sequence) > 0 && time.Since(sequenceAt) > 100*time.Millisecond {
			if translator != nil && len(sequence) == 1 {
				if err := translator.key(27, 1, 0, false, time.Now()); err != nil {
					return err
				}
				if translator.mode == "capture" {
					// Esc reaches the game, then takes the grab back.
					if err := translator.shortcut(grabKey); err != nil {
						return err
					}
				}
				if translator.mode == "terminal" && doomSpec.HasBinding("grab_release", "Esc") {
					if err := translator.releaseInput(); err != nil {
						return err
					}
				}
			}
			sequence = nil
		}
		n, err := unix.Poll(poll, 20)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return fmt.Errorf("poll keyboard: %w", err)
		}
		if n == 0 {
			continue
		}
		if poll[0].Revents&unix.POLLNVAL != 0 {
			return fmt.Errorf("keyboard descriptor closed")
		}
		if poll[0].Revents&unix.POLLIN == 0 {
			return fmt.Errorf("keyboard disconnected")
		}
		n, err = unix.Read(fd, buf[:])
		if errors.Is(err, unix.EINTR) || errors.Is(err, unix.EAGAIN) {
			continue
		}
		if err != nil {
			return fmt.Errorf("read keyboard: %w", err)
		}
		if n == 0 {
			return fmt.Errorf("keyboard reached EOF")
		}
		key := buf[0]
		// Interrupt remains immediate even inside an incomplete escape report.
		if doomSpec.HasBinding("quit", "Ctrl-C") && key == 3 {
			if translator.quitHeldBack() {
				continue
			}
			cancel()
			return nil
		}
		if len(sequence) > 0 {
			sequenceAt = time.Now()
			sequence = append(sequence, key)
			if len(sequence) == 2 && key != '[' && key != 'O' {
				sequence = nil
				if translator != nil && translator.mode == "terminal" && !keyHasBinding("quit", int(key)) {
					if err := translator.key(int(key), 1, 2, false, time.Now()); err != nil {
						return err
					}
					continue
				}
			} else {
				if len(sequence) > 2 && key >= 0x40 && key <= 0x7e {
					if string(sequence) == "\x1b[21~" && doomSpec.HasBinding("quit", "F10") {
						cancel()
						return nil
					}
					if translator != nil {
						if err := translator.sequence(string(sequence), time.Now()); err != nil {
							return err
						}
					}
					sequence = nil
				}
				if len(sequence) > 64 {
					sequence = nil
				}
				continue
			}
		}
		if translator != nil && translator.mode == "capture" && strings.IndexByte("wasdWASD", key) >= 0 {
			if err := translator.grabWith(int(key), 0, time.Now()); err != nil {
				return err
			}
			continue
		}
		if translator != nil && translator.mode == "capture" && (key == 7 || key == 13) {
			if err := translator.shortcut(grabKey); err != nil {
				return err
			}
			continue
		}
		if translator != nil && translator.mode == "terminal" && key == 7 && doomSpec.HasBinding("grab_release", "Ctrl+G") {
			if err := translator.toggleMouseGrab(); err != nil {
				return err
			}
			continue
		}
		if translator != nil && key != 0x1b {
			if keyHasBinding("mouse_toggle", int(key)) {
				if err := translator.shortcut(int(key)); err != nil {
					return err
				}
				continue
			} else if translator.mode == "terminal" && !localActionKey(int(key)) {
				code, mods := int(key), 0
				if code == 0 {
					code, mods = 32, 4
				}
				if code >= 'A' && code <= 'Z' {
					mods = 1
				}
				if code > 0 && code < 27 && code != 9 && code != 13 {
					code += 96
					mods = 4
				}
				if err := translator.key(code, 1, mods, false, time.Now()); err != nil {
					return err
				}
				continue
			}
		}
		switch key {
		case 0x1b:
			sequence = append(sequence, key)
			sequenceAt = time.Now()
		case 0:
			// Ignore NUL from terminals that send an unsupported key report.
		default:
			if keyHasBinding("quit", int(key)) {
				if translator.quitHeldBack() {
					continue
				}
				cancel()
				return nil
			}
			if localActionKey(int(key)) {
				select {
				case keys <- int(key):
				default:
				}
			}
		}
	}
	return nil
}

func terminalSize(fd int) winSize {
	ws, err := unix.IoctlGetWinsize(fd, unix.TIOCGWINSZ)
	if err != nil {
		return winSize{}
	}
	return winSize{cols: int(ws.Col), rows: int(ws.Row), width: int(ws.Xpixel), height: int(ws.Ypixel)}
}

// sdlEvent is SDL2's 56-byte event union, serialized explicitly to avoid Go/C
// struct padding differences. SDL's scancode values are part of its stable ABI.
type sdlEvent [inputEventSize]byte

func (e *sdlEvent) put(offset int, value int) {
	binary.LittleEndian.PutUint32(e[offset:offset+4], uint32(value))
}

func keyMapping(code int) (scan, sym int) {
	if code >= 'A' && code <= 'Z' {
		code += 'a' - 'A'
	}
	if code >= 'a' && code <= 'z' {
		return code - 'a' + 4, code
	}
	if code >= '1' && code <= '9' {
		return code - '1' + 30, code
	}
	switch code {
	case 13:
		return 40, 13
	case 27:
		return 41, 27
	case 9:
		return 43, 9
	case 32:
		return 44, 32
	case 57350:
		scan = 80 // Kitty left
	case 57351:
		scan = 79
	case 57352:
		scan = 82
	case 57353:
		scan = 81
	case 57362:
		scan = 72 // Kitty Pause
	case 57441:
		scan = 225 // left shift
	case 57442:
		scan = 224 // left control
	case 57443:
		scan = 226 // left alt
	default:
		return 0, 0
	}
	return scan, 1<<30 | scan
}

type heldKey struct {
	event    sdlEvent
	deadline time.Time
}

const (
	defaultMouseScale = 8
	minMouseScale     = 4
	maxMouseScale     = 16
	targetPixelWidth  = 1280
)

const hudToggleKey = 1 << 8
const hudHideKey = 1 << 9
const renderModeToggleKey = 1 << 10

// grabKey asks the capture helper to grab input again (Enter, Ctrl+G, or a click).
const grabKey = 1 << 11

// forceQuitKey is F10, which also quits during active play.
const forceQuitKey = 1 << 12

// quitHeldBack reports whether quit keys are ignored: terminal mode in active
// play, where a slip while moving or firing would end the game.
func (p *inputTranslator) quitHeldBack() bool {
	return p != nil && p.mode == "terminal" && p.edgeState.inPlay()
}

func keyHasBinding(action string, code int) bool {
	if code == hudToggleKey {
		return action == "hud_cycle" && doomSpec.HasBinding(action, "F12")
	}
	if code == hudHideKey {
		return action == "hud_hide" && doomSpec.HasBinding(action, "Shift-F12")
	}
	if code == renderModeToggleKey {
		return action == "render_toggle" && doomSpec.HasBinding(action, "F11")
	}
	if code == forceQuitKey {
		return action == "quit" && doomSpec.HasBinding("quit_in_game", "F10")
	}
	if code == 3 {
		return doomSpec.HasBinding(action, "Ctrl-C")
	}
	return doomSpec.HasBinding(action, string(rune(code)))
}

func localActionKey(code int) bool {
	for action := range doomSpec.Controls.Actions {
		if keyHasBinding(action, code) {
			return true
		}
	}
	return false
}

type inputTranslator struct {
	mode           string
	captureRegrab  func() bool
	emit           func(sdlEvent) error
	free           func() uint32
	pendDX, pendDY int
	pending        []sdlEvent
	held           map[int]heldKey
	mouse          bool
	clickToGrab    bool
	x, y           int
	position       bool
	buttons        uint32
	shortcut       func(int) error
	kittyReports   bool
	cols, rows     int
	mouseScale     int
	pixel          *pixelMouse
	mouseGrab      *mouseGrabState
	probed         bool
	pixels         bool // reports currently carry pixel coordinates
	size           winSize
	cellW, cellH   float64
	remX, remY     float64
	edge           edgeTurn
	edgeState      *edgeState
	paused         bool
	pauseReset     uint64
	keyboard       *keyboardCheck
	// playKeys maps a held key to the key sent to the game instead, so that
	// its release matches even if a menu opened in between.
	playKeys  map[int]int
	ctrlDown  bool // the physical Ctrl key is down
	spaceUses bool // Space is not a fire key
	// beforeRestore runs after the input reader stopped, still in raw mode.
	beforeRestore func(fd int) error
}

func (p *inputTranslator) sensitivity() int {
	if p.mouseScale > 0 {
		return p.mouseScale
	}
	if p.cols <= 0 {
		return defaultMouseScale
	}
	scale := targetPixelWidth / p.cols
	if scale < minMouseScale {
		return minMouseScale
	}
	if scale > maxMouseScale {
		return maxMouseScale
	}
	return scale
}

// grabWith sends one key press to the game, then asks the helper to grab input.
func (p *inputTranslator) grabWith(code, mods int, now time.Time) error {
	if err := p.key(code, 1, mods, false, now); err != nil {
		return err
	}
	if p.shortcut == nil {
		return nil
	}
	return p.shortcut(grabKey)
}

func (p *inputTranslator) key(code, action, mods int, kitty bool, now time.Time) error {
	if p.mode != "terminal" && p.mode != "capture" {
		return nil
	}
	if p.mode == "terminal" && (code == 'g' || code == 'G') && mods&4 != 0 && doomSpec.HasBinding("grab_release", "Ctrl+G") {
		if action == 1 {
			return p.toggleMouseGrab()
		}
		return nil
	}
	if p.mode == "terminal" && code == 57362 && action == 1 {
		p.syncPauseReset()
		if !p.edgeState.isBlocked() {
			p.paused = !p.paused
		}
	}
	// Right Shift and Ctrl (Kitty) act as the left ones, so that modifier bits
	// on later reports cannot leave a second key held.
	switch code {
	case 57447:
		code = 57441
	case 57448:
		code = ctrlCode
	}
	if p.mode == "terminal" {
		physicalCtrl := code == ctrlCode
		target := p.playKey(code, action)
		if physicalCtrl {
			p.ctrlDown = action != 3
		}
		// Ctrl stays down while the key or any fire key still holds it.
		if action == 3 && target == ctrlCode && (p.fireHeld() || !physicalCtrl && p.ctrlDown) {
			return nil
		}
		code = target
	}
	scan, sym := keyMapping(code)
	if scan == 0 {
		return nil
	}
	if p.held == nil {
		p.held = make(map[int]heldKey)
	}
	// Doom reads modifier keys by scancode, so terminal modifier bits must
	// also become paired modifier events, not just keysym metadata.
	if scan < 224 || scan > 226 {
		for _, modifier := range []struct{ bit, code, scan int }{{1, 57441, 225}, {2, 57443, 226}, {4, 57442, 224}} {
			_, held := p.held[modifier.scan]
			if mods&modifier.bit != 0 {
				if err := p.key(modifier.code, 1, 0, kitty, now); err != nil {
					return err
				}
			} else if held && kitty && !(modifier.code == ctrlCode && p.fireHeld()) {
				if err := p.key(modifier.code, 3, 0, true, now); err != nil {
					return err
				}
			}
		}
	}
	e := sdlEvent{}
	e.put(0, 0x300)
	e[12] = 1
	e.put(16, scan)
	e.put(20, sym)
	var sdlMods uint16
	if mods&1 != 0 {
		sdlMods |= 3
	}
	if mods&2 != 0 {
		sdlMods |= 0x300
	}
	if mods&4 != 0 {
		sdlMods |= 0xc0
	}
	binary.LittleEndian.PutUint16(e[24:26], sdlMods)
	if action == 3 {
		e.put(0, 0x301)
		e[12] = 0
		if err := p.emitNonMotion(e); err != nil {
			return err
		}
		delete(p.held, scan)
		return nil
	}
	previous, exists := p.held[scan]
	if exists {
		e[13] = 1
	}
	if err := p.emitNonMotion(e); err != nil {
		return err
	}
	deadline := time.Time{}
	if !kitty {
		deadline = now.Add(75 * time.Millisecond)
		if exists && !previous.deadline.IsZero() {
			// A legacy repeat can keep an unknowable physical hold alive forever.
			// Emit the repeat but keep the first press's bounded tap deadline.
			deadline = previous.deadline
		}
	}
	p.held[scan] = heldKey{e, deadline}
	return nil
}

// Key codes the engine reads as fire (left Ctrl) and use.
const (
	ctrlCode = 57442
	useCode  = 32
	altCode  = 57443 // left Alt
)

// playKey returns the key to send for code. Terminal play rebinds fire and use;
// a release follows its press, whatever the game shows by then.
func (p *inputTranslator) playKey(code, action int) int {
	id := code
	if id >= 'A' && id <= 'Z' {
		id += 'a' - 'A'
	}
	if action == 3 {
		if target, ok := p.playKeys[id]; ok {
			delete(p.playKeys, id)
			return target
		}
		return code
	}
	if !p.edgeState.inPlay() {
		delete(p.playKeys, id)
		return code
	}
	name := string(rune(code))
	switch code {
	case ' ':
		name = "Space"
	case altCode:
		name = "Alt"
	}
	keys := doomSpec.Controls.TerminalPlay
	target := 0
	switch {
	case slices.Contains(keys.Fire, name) && !(p.spaceUses && code == ' '):
		target = ctrlCode
	case slices.Contains(keys.Use, name):
		target = useCode
	default:
		return code
	}
	if p.playKeys == nil {
		p.playKeys = make(map[int]int)
	}
	p.playKeys[id] = target
	return target
}

// fireHeld reports whether a rebound key is holding fire.
func (p *inputTranslator) fireHeld() bool {
	for _, target := range p.playKeys {
		if target == ctrlCode {
			return true
		}
	}
	return false
}

const maxPendingEvents = 256

func isReleaseEvent(e sdlEvent) bool {
	typ := binary.LittleEndian.Uint32(e[0:4])
	return typ == 0x301 || typ == 0x402
}

func (p *inputTranslator) enqueuePending(e sdlEvent) {
	if len(p.pending) >= maxPendingEvents && !isReleaseEvent(e) {
		return
	}
	p.pending = append(p.pending, e)
}

func (p *inputTranslator) dropPendingPrefix(n int) {
	rem := len(p.pending) - n
	if rem <= 0 {
		p.pending = nil
		return
	}
	if cap(p.pending) > 2*maxPendingEvents && rem <= maxPendingEvents {
		fresh := make([]sdlEvent, rem)
		copy(fresh, p.pending[n:])
		p.pending = fresh
		return
	}
	copy(p.pending, p.pending[n:])
	p.pending = p.pending[:rem]
}

func (p *inputTranslator) flushPending() error {
	consumed := 0
	for consumed < len(p.pending) {
		err := p.emit(p.pending[consumed])
		if errors.Is(err, errInputQueueFull) {
			break
		}
		if err != nil {
			p.dropPendingPrefix(consumed)
			return err
		}
		consumed++
	}
	if consumed > 0 {
		p.dropPendingPrefix(consumed)
	}
	if len(p.pending) > 0 {
		return nil
	}
	if (p.pendDX != 0 || p.pendDY != 0) && (p.free == nil || p.free() > inputMotionReserve) {
		e := sdlEvent{}
		e.put(0, 0x400)
		e.put(16, int(p.buttons))
		e.put(28, p.pendDX)
		e.put(32, p.pendDY)
		err := p.emit(e)
		if errors.Is(err, errInputQueueFull) {
			return nil
		}
		if err != nil {
			return err
		}
		p.pendDX, p.pendDY = 0, 0
	}
	return nil
}

func (p *inputTranslator) emitNonMotion(e sdlEvent) error {
	if err := p.flushPending(); err != nil {
		return err
	}
	if len(p.pending) > 0 {
		p.enqueuePending(e)
		return nil
	}
	if err := p.emit(e); err != nil {
		if errors.Is(err, errInputQueueFull) {
			p.enqueuePending(e)
			return nil
		}
		return err
	}
	return nil
}

func (p *inputTranslator) expire(now time.Time) error {
	if err := p.flushPending(); err != nil {
		return err
	}
	for scan, held := range p.held {
		if !held.deadline.IsZero() && !now.Before(held.deadline) {
			e := held.event
			e.put(0, 0x301)
			e[12], e[13] = 0, 0
			if err := p.emitNonMotion(e); err != nil {
				return err
			}
			delete(p.held, scan)
		}
	}
	return nil
}

func (p *inputTranslator) toggleMouse() error {
	return p.setMouse(!p.mouse)
}

func (p *inputTranslator) setMouse(want bool) error {
	p.mouse = want
	p.clickToGrab = !want
	p.pixels = false
	p.forgetPointer()
	if !p.mouse {
		for _, button := range []int{1, 3} {
			if p.buttons&(1<<uint(button-1)) != 0 {
				e := sdlEvent{}
				e.put(0, 0x402)
				e[16] = byte(button)
				if err := p.emitNonMotion(e); err != nil {
					return err
				}
			}
		}
		p.buttons = 0
	}
	return nil
}

func (p *inputTranslator) sequence(seq string, now time.Time) error {
	// Common terminals encode F12 as CSI 24~; xterm modifiers append ;N.
	if strings.HasPrefix(seq, "\x1b[") && strings.HasSuffix(seq, "~") {
		parts := strings.Split(seq[2:len(seq)-1], ";")
		if len(parts) >= 1 && (parts[0] == "23" || parts[0] == "24") {
			var key int
			if parts[0] == "24" && doomSpec.HasBinding("hud_cycle", "F12") {
				key = hudToggleKey
			}
			if parts[0] == "23" && doomSpec.HasBinding("render_toggle", "F11") {
				key = renderModeToggleKey
			}
			if len(parts) > 1 && parts[1] == "2" && key == hudToggleKey && doomSpec.HasBinding("hud_hide", "Shift-F12") {
				key = hudHideKey
			}
			if key == 0 {
				return nil
			}
			if p.shortcut != nil {
				return p.shortcut(key)
			}
			return nil
		}
	}
	if seq == "\x1b[I" {
		return nil // Focus gained; grabbing remains an explicit user action.
	}
	if seq == "\x1b[O" {
		return p.releaseInput()
	}
	if strings.HasPrefix(seq, "\x1b[?") && strings.HasSuffix(seq, "$y") {
		p.modeReport(seq)
		return nil
	}
	if strings.HasPrefix(seq, "\x1b[?") && strings.HasSuffix(seq, "u") {
		// A Kitty query response has exactly one decimal flag field. Accept
		// only supported flag combinations so unrelated private CSI replies
		// cannot accidentally turn on event-type handling.
		fields := strings.Split(seq[3:len(seq)-1], ";")
		if len(fields) != 1 || fields[0] == "" {
			return nil
		}
		flags, err := strconv.Atoi(fields[0])
		if err == nil && flags >= 0 && (flags == 0 || flags == 1 || flags == 3 || flags == 7 || flags == 11 || flags == 15) {
			if p.keyboard != nil {
				p.keyboard.confirmed.Store(true)
			}
			p.kittyReports = flags&2 != 0
		}
		return nil
	}
	if p.mode == "capture" && len(seq) >= 3 && (seq[1] == '[' || seq[1] == 'O') {
		// Arrow keys (plain or with modifiers) reach the game and grab input.
		arrows := map[byte]int{'A': 57352, 'B': 57353, 'C': 57351, 'D': 57350}
		if code, ok := arrows[seq[len(seq)-1]]; ok && !strings.ContainsAny(seq[2:len(seq)-1], "<?") {
			return p.grabWith(code, 0, now)
		}
	}
	if strings.HasPrefix(seq, "\x1b[<") && p.mode == "capture" {
		// Terminal mouse reports only arrive while the grabber is released; a
		// button press (not motion or wheel) takes the grab back.
		parts := strings.Split(seq[3:len(seq)-1], ";")
		if strings.HasSuffix(seq, "M") && len(parts) == 3 && p.shortcut != nil {
			if b, err := strconv.Atoi(parts[0]); err == nil && b&(32|64) == 0 && b&3 != 3 {
				return p.shortcut(grabKey)
			}
		}
		return nil
	}
	if strings.HasPrefix(seq, "\x1b[<") {
		if len(seq) < len("\x1b[<0M") || seq[len(seq)-1] != 'M' && seq[len(seq)-1] != 'm' {
			return nil
		}
		if p.mode == "terminal" && !p.mouse && p.clickToGrab {
			parts := strings.Split(seq[3:len(seq)-1], ";")
			if len(parts) == 3 && seq[len(seq)-1] == 'M' {
				b, err := strconv.Atoi(parts[0])
				if err == nil && b >= 0 && b&(32|64) == 0 && b&3 != 3 {
					button := (b & 3) + 1
					if button == 1 || button == 3 {
						if p.mouseGrab != nil {
							err := p.setMouse(true)
							p.mouseGrab.request(true)
							return err
						}
						if p.shortcut != nil {
							bindings := doomSpec.Controls.Actions["mouse_toggle"]
							if len(bindings) > 0 {
								binding := []rune(bindings[0])
								if len(binding) > 0 {
									return p.shortcut(int(binding[0]))
								}
							}
						}
					}
				}
			}
			return nil
		}
		if !p.mouse || p.mode == "choco" || p.mode == "capture" {
			return nil
		}
		parts := strings.Split(seq[3:len(seq)-1], ";")
		if len(parts) != 3 {
			return nil
		}
		b, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil
		}
		// Kitty marks "pointer left the window" with bit 8 in pixel mode; its
		// coordinates must be ignored.
		if b&256 != 0 {
			return nil
		}
		// Pixel coordinates can reach zero or below while dragging outside.
		low := 1
		if p.pixels {
			low = -32768
		}
		x, err := strconv.Atoi(parts[1])
		if err != nil || x < low || x > 32767 {
			return nil
		}
		y, err := strconv.Atoi(parts[2])
		if err != nil || y < low || y > 32767 {
			return nil
		}
		if p.position && (x != p.x || y != p.y) {
			p.trackEdge(x, now)
			if dx, dy := p.pointerDelta(x, y); dx != 0 || dy != 0 {
				if err := p.motion(dx, dy); err != nil {
					return err
				}
			}
		}
		p.x, p.y, p.position = x, y, true
		if b&32 != 0 || b&64 != 0 || b&3 == 3 {
			return nil
		}
		button := (b & 3) + 1
		if button != 1 && button != 3 {
			return nil
		}
		e := sdlEvent{}
		e.put(0, 0x401)
		e[16], e[17], e[18] = byte(button), 1, 1
		mask := uint32(1) << uint(button-1)
		if seq[len(seq)-1] == 'm' {
			e.put(0, 0x402)
			e[17] = 0
			p.buttons &^= mask
		} else {
			p.buttons |= mask
		}
		e.put(20, x)
		e.put(24, y)
		return p.emitNonMotion(e)
	}
	if strings.HasSuffix(seq, "u") {
		parts := strings.Split(seq[2:len(seq)-1], ";")
		code, err := strconv.Atoi(strings.Split(parts[0], ":")[0])
		if err != nil {
			return nil
		}
		mods, action, kitty := 0, 1, p.kittyReports
		if len(parts) > 1 {
			fields := strings.Split(parts[1], ":")
			m, err := strconv.Atoi(fields[0])
			if err != nil || m < 1 {
				return nil
			}
			mods = m - 1
			if len(fields) > 1 {
				kitty = true
				action, err = strconv.Atoi(fields[1])
				if err != nil || action < 1 || action > 3 {
					return nil
				}
			}
		}
		if (code == 'g' || code == 'G') && mods&4 != 0 && doomSpec.HasBinding("grab_release", "Ctrl+G") && p.mode == "terminal" {
			if action == 1 {
				return p.toggleMouseGrab()
			}
			return nil
		}
		if code == 27 && p.mode == "terminal" && doomSpec.HasBinding("grab_release", "Esc") {
			if action == 1 {
				if err := p.key(27, 1, mods, kitty, now); err != nil {
					return err
				}
				return p.releaseInput()
			}
			if action == 3 {
				if _, held := p.held[41]; held {
					return p.key(27, 3, mods, kitty, now)
				}
			}
			return nil
		}
		if code == 57373 { // Kitty F10
			if action != 3 && p.shortcut != nil {
				return p.shortcut(forceQuitKey)
			}
			return nil
		}
		if code == 99 && mods&4 != 0 {
			if action != 3 && p.shortcut != nil {
				return p.shortcut(3)
			}
			return nil
		}
		if code < 128 && localActionKey(code) || p.mode != "terminal" && code < 128 {
			if action == 1 && p.shortcut != nil {
				return p.shortcut(code)
			}
			return nil
		}
		return p.key(code, action, mods, kitty, now)
	}
	if len(seq) >= 3 && (seq[1] == '[' || seq[1] == 'O') {
		code := 0
		switch seq[len(seq)-1] {
		case 'A':
			code = 57352
		case 'B':
			code = 57353
		case 'C':
			code = 57351
		case 'D':
			code = 57350
		}
		mods, action, kitty := 0, 1, p.kittyReports
		parts := strings.Split(seq[2:len(seq)-1], ";")
		if len(parts) == 2 {
			fields := strings.Split(parts[1], ":")
			m, err := strconv.Atoi(fields[0])
			if err == nil && m > 0 {
				mods = m - 1
			}
			if len(fields) == 2 {
				action, err = strconv.Atoi(fields[1])
				if err != nil || action < 1 || action > 3 {
					return nil
				}
				kitty = true
			}
		}
		if seq[len(seq)-1] == '~' && parts[0] == "21" {
			if action != 3 && p.shortcut != nil {
				return p.shortcut(forceQuitKey)
			}
			return nil
		}
		return p.key(code, action, mods, kitty, now)
	}
	return nil
}

// motion queues one relative mouse event. When the queue is near full
// (<= inputMotionReserve free slots) or pending key/button events are waiting,
// deltas are accumulated so no movement is lost and key/button slots stay free.
func (p *inputTranslator) motion(dx, dy int) error {
	if err := p.flushPending(); err != nil {
		return err
	}
	p.pendDX += dx
	p.pendDY += dy
	if len(p.pending) > 0 {
		return nil
	}
	if p.free != nil && p.free() <= inputMotionReserve {
		return nil
	}
	e := sdlEvent{}
	e.put(0, 0x400)
	e.put(16, int(p.buttons))
	e.put(28, p.pendDX)
	e.put(32, p.pendDY)
	if err := p.emit(e); err != nil {
		if errors.Is(err, errInputQueueFull) {
			return nil
		}
		return err
	}
	p.pendDX, p.pendDY = 0, 0
	return nil
}

// releaseInput pairs every terminal-mode press with a release when focus or
// the explicit grab-release binding ends input capture.
func (p *inputTranslator) releaseInput() error {
	p.edge = edgeTurn{} // first, so that a failed release cannot leave it turning
	p.playKeys, p.ctrlDown = nil, false
	for scan, held := range p.held {
		e := held.event
		e.put(0, 0x301)
		e[12], e[13] = 0, 0
		if err := p.emitNonMotion(e); err != nil {
			return err
		}
		delete(p.held, scan)
	}
	for _, button := range []int{1, 3} {
		if p.buttons&(1<<uint(button-1)) == 0 {
			continue
		}
		e := sdlEvent{}
		e.put(0, 0x402)
		e[16] = byte(button)
		if err := p.emitNonMotion(e); err != nil {
			return err
		}
	}
	p.buttons = 0
	p.forgetPointer()
	if p.mode == "terminal" && p.mouseGrab != nil {
		p.mouse = false
		p.clickToGrab = true
		p.pixels = false
		p.mouseGrab.request(false)
		return nil
	}
	if p.mode == "terminal" && p.mouse && p.shortcut != nil {
		bindings := doomSpec.Controls.Actions["mouse_toggle"]
		if len(bindings) > 0 {
			binding := []rune(bindings[0])
			if len(binding) > 0 {
				err := p.shortcut(int(binding[0]))
				// If the shortcut channel was full, toggleMouse did not run;
				// never lose a grab release on focus loss.
				if p.mouse {
					p.mouse = false
					p.clickToGrab = true
					p.pixels = false
				}
				return err
			}
		}
	}
	p.mouse = false
	p.clickToGrab = true
	p.pixels = false
	return nil
}

func (p *inputTranslator) toggleMouseGrab() error {
	if p.mouse {
		return p.releaseInput()
	}
	if p.mode == "terminal" && p.mouseGrab != nil {
		err := p.setMouse(true)
		p.mouseGrab.request(true)
		return err
	}
	if p.shortcut == nil {
		return nil
	}
	bindings := doomSpec.Controls.Actions["mouse_toggle"]
	if len(bindings) == 0 {
		return nil
	}
	binding := []rune(bindings[0])
	if len(binding) == 0 {
		return nil
	}
	return p.shortcut(int(binding[0]))
}
