package doom

import (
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

func TestShimScrubsEnvAndLDPreloadForGrandchild(t *testing.T) {
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("cc not installed")
	}
	dir := t.TempDir()
	dummySrc := filepath.Join(dir, "dummy.c")
	dummySO := filepath.Join(dir, "libdummy.so")
	if err := os.WriteFile(dummySrc, []byte("int loom_dummy_symbol(void) { return 42; }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("cc", "-O2", "-shared", "-fPIC", "-o", dummySO, dummySrc).CombinedOutput(); err != nil {
		t.Fatalf("compile dummy.so: %v\n%s", err, out)
	}
	shimSO := filepath.Join(dir, "libloomdoom.so")
	if err := os.WriteFile(shimSO, embeddedShim, 0600); err != nil {
		t.Fatal(err)
	}
	stubSrc := filepath.Join(dir, "stub.c")
	stubBin := filepath.Join(dir, "stub")
	const stubCode = `
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <sys/wait.h>
int main(void) {
    pid_t pid = fork();
    if (pid < 0) return 2;
    if (pid == 0) {
        char *argv[] = {"/bin/sh", "-c", "printf 'FRAME=%s\nPARENT=%s\nINPUT=%s\nMODE=%s\nPRELOAD=%s\n' \"$LOOM_DOOM_FRAME_SHM\" \"$LOOM_DOOM_PARENT_FD\" \"$LOOM_DOOM_INPUT_SHM\" \"$LOOM_DOOM_INPUT_MODE\" \"$LD_PRELOAD\"", NULL};
        execv("/bin/sh", argv);
        _exit(127);
    }
    int status = 0;
    if (waitpid(pid, &status, 0) < 0) return 3;
    return WIFEXITED(status) ? WEXITSTATUS(status) : 4;
}
`
	if err := os.WriteFile(stubSrc, []byte(stubCode), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("cc", "-O2", "-o", stubBin, stubSrc).CombinedOutput(); err != nil {
		t.Fatalf("compile stub engine: %v\n%s", err, out)
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	// Close read end first so any goroutine blocked in write gets EPIPE immediately.
	defer w.Close()
	defer r.Close()

	framePath := filepath.Join(dir, "frame.shm")
	inputPath := filepath.Join(dir, "input.shm")
	cmd := exec.Command(stubBin)
	cmd.ExtraFiles = []*os.File{r}
	cmd.Env = append(os.Environ(),
		"LD_PRELOAD="+dummySO+":"+shimSO,
		FrameSHMEnv+"="+framePath,
		ParentFDEnv+"=3",
		"LOOM_DOOM_INPUT_SHM="+inputPath,
		"LOOM_DOOM_INPUT_MODE=terminal",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("stub engine failed: %v\n%s", err, out)
	}
	text := string(out)
	for _, want := range []string{"FRAME=\n", "PARENT=\n", "INPUT=\n", "MODE=\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("grandchild leaked env var; expected %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "libloomdoom.so") {
		t.Errorf("grandchild LD_PRELOAD still contains libloomdoom.so:\n%s", text)
	}
	if !strings.Contains(text, "PRELOAD="+dummySO) {
		t.Errorf("grandchild LD_PRELOAD lost other entry %s:\n%s", dummySO, text)
	}
}

func TestWriteTerminalBoundedDoesNotBlock(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	// Close read end first so any goroutine blocked in write gets EPIPE immediately.
	defer w.Close()
	defer r.Close()
	fd := int(w.Fd())
	if err := syscall.SetNonblock(fd, true); err != nil {
		t.Fatal(err)
	}
	chunk := make([]byte, 4096)
	for {
		if _, err := syscall.Write(fd, chunk); err != nil {
			break
		}
	}
	if err := syscall.SetNonblock(fd, false); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	err = writeTerminalBounded(w, "\x1b[?1004l\x1b[<u", 50*time.Millisecond)
	elapsed := time.Since(start)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("writeTerminalBounded err = %v, want timeout", err)
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("writeTerminalBounded blocked for %v", elapsed)
	}
}

func TestMotionReserveAndPendingKeyReleases(t *testing.T) {
	q, err := createInputQueue(filepath.Join(t.TempDir(), "input.shm"))
	if err != nil {
		t.Fatal(err)
	}
	defer q.close()
	head := (*uint32)(unsafe.Pointer(&q.mapped[0]))
	tail := (*uint32)(unsafe.Pointer(&q.mapped[4]))

	p := &inputTranslator{
		mode: "terminal",
		emit: q.push,
		free: q.free,
	}
	// Flood with motion while the consumer is stopped.
	const motions = 400
	for i := 0; i < motions; i++ {
		if err := p.motion(1, 2); err != nil {
			t.Fatalf("motion %d failed: %v", i, err)
		}
	}
	if got := q.free(); got < inputMotionReserve {
		t.Fatalf("motion consumed reserved slots: free=%d, want >= %d", got, inputMotionReserve)
	}
	// Now fill the remaining slots completely with key presses and release them
	// while the consumer is still stopped. No error may be returned.
	now := time.Now()
	presses := 0
	for q.free() > 0 {
		if err := p.key('w', 1, 0, true, now); err != nil {
			t.Fatalf("key press while filling reserve failed: %v", err)
		}
		presses++
	}
	// Emit additional presses & releases when completely full.
	for _, code := range []int{'w', 'a', 's', 'd'} {
		if err := p.key(code, 1, 0, true, now); err != nil {
			t.Fatalf("key press %c on full ring returned error: %v", rune(code), err)
		}
		if err := p.key(code, 3, 0, true, now); err != nil {
			t.Fatalf("key release %c on full ring returned error: %v", rune(code), err)
		}
	}
	if len(p.pending) == 0 {
		t.Fatal("expected pending key events while ring was full")
	}

	// Consumer drains everything and translator flushes pending events.
	var totalDX, totalDY int32
	releases := map[int32]int{}
	drain := func() {
		for {
			tVal := atomic.LoadUint32(tail)
			hVal := atomic.LoadUint32(head)
			if tVal == hVal {
				break
			}
			off := 64 + int(tVal%inputCapacity)*inputEventSize
			ev := q.mapped[off : off+inputEventSize]
			typ := binary.LittleEndian.Uint32(ev[:4])
			switch typ {
			case 0x400:
				totalDX += int32(binary.LittleEndian.Uint32(ev[28:32]))
				totalDY += int32(binary.LittleEndian.Uint32(ev[32:36]))
			case 0x301:
				sym := int32(binary.LittleEndian.Uint32(ev[20:24]))
				releases[sym]++
			}
			atomic.StoreUint32(tail, tVal+1)
		}
	}
	drain()
	if err := p.expire(now); err != nil {
		t.Fatalf("expire flush failed: %v", err)
	}
	drain()
	for _, code := range []int32{'w', 'a', 's', 'd'} {
		if releases[code] < 1 {
			t.Errorf("missing key release for %c after consumer resumed (got %d)", rune(code), releases[code])
		}
	}
	if totalDX != motions || totalDY != motions*2 {
		t.Errorf("accumulated motion lost: got (%d, %d), want (%d, %d)", totalDX, totalDY, motions, motions*2)
	}
}

func TestInvalidateSHMSequenceRejectsSymlinkAndNonRegular(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.shm")
	initial := make([]byte, shmHeaderSize)
	initial[0] = 42
	if err := os.WriteFile(target, initial, 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.shm")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := invalidateSHMSequence(link); err == nil {
		t.Fatal("expected error for symlink in invalidateSHMSequence")
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != 42 {
		t.Fatalf("symlink target was modified: got[0]=%d, want 42", got[0])
	}
	sub := filepath.Join(dir, "subdir")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	if err := invalidateSHMSequence(sub); err == nil {
		t.Fatal("expected error for directory in invalidateSHMSequence")
	}
}

func TestClickToGrabAndFocusLossWhenShortcutChannelFull(t *testing.T) {
	var emitted []sdlEvent
	p := &inputTranslator{
		mode:        "terminal",
		clickToGrab: true,
		emit: func(e sdlEvent) error {
			emitted = append(emitted, e)
			return nil
		},
		// Simulate a full shortcut channel that drops the toggle without
		// calling toggleMouse().
		shortcut: func(int) error { return nil },
	}
	if err := p.sequence("\x1b[<0;10;10M", time.Now()); err != nil {
		t.Fatalf("clickToGrab sequence failed: %v", err)
	}
	if !p.clickToGrab {
		t.Fatal("p.clickToGrab became false even though shortcut was dropped")
	}
	if p.mouse {
		t.Fatal("p.mouse became true even though shortcut was dropped")
	}

	// Now simulate grabbed mouse + held button + focus loss when shortcut drops.
	p.mouse = true
	p.clickToGrab = false
	p.buttons = 1
	p.pixels = true
	if err := p.sequence("\x1b[O", time.Now()); err != nil {
		t.Fatalf("focus loss sequence failed: %v", err)
	}
	if p.mouse {
		t.Fatal("focus loss grab release was lost when shortcut channel was full")
	}
	if !p.clickToGrab {
		t.Fatal("p.clickToGrab should be restored to true after focus loss")
	}
	if p.buttons != 0 {
		t.Fatalf("held buttons not cleared after focus loss: %d", p.buttons)
	}
	if len(emitted) == 0 || binary.LittleEndian.Uint32(emitted[len(emitted)-1][:4]) != 0x402 {
		t.Fatalf("expected button release event 0x402 on focus loss, got %v", emitted)
	}
}

func TestRendererRunExitWriteBounded(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	// Fill the pipe so any write to w blocks.
	fd := int(w.Fd())
	if err := syscall.SetNonblock(fd, true); err != nil {
		t.Fatal(err)
	}
	chunk := make([]byte, 4096)
	for {
		if _, err := syscall.Write(fd, chunk); err != nil {
			break
		}
	}
	if err := syscall.SetNonblock(fd, false); err != nil {
		t.Fatal(err)
	}

	ctxDone := make(chan struct{})
	close(ctxDone)

	done := make(chan error, 1)
	go func() {
		renderer := Renderer{Out: w, InputMode: "terminal"}
		done <- renderer.Run(ctxDone, nil, 30)
	}()

	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "timed out") {
			t.Fatalf("Renderer.Run exit err = %v, want timeout", err)
		}
	case <-time.After(750 * time.Millisecond):
		// Unblock the writer so the goroutine exits before the test finishes.
		_ = r.Close()
		t.Fatal("Renderer.Run blocked on exit write to full pipe")
	}
}

func TestRendererRunExitWriteHealthyOrder(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	ctxDone := make(chan struct{})
	close(ctxDone)

	renderer := Renderer{Out: w, InputMode: "terminal"}
	if err := renderer.Run(ctxDone, nil, 30); err != nil {
		t.Fatalf("Renderer.Run failed on healthy pipe: %v", err)
	}
	_ = w.Close()

	buf := make([]byte, 4096)
	n, _ := r.Read(buf)
	got := string(buf[:n])
	want := mouseTracking(false)
	if got != want {
		t.Fatalf("Renderer.Run exit sequence = %q, want %q", got, want)
	}
}

func TestMouseGrabSyncFullShortcutChannel(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()

	// Output pipe for the renderer.
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer outR.Close()
	defer outW.Close()

	// Use a full shortcut channel (cap 32) like openKeyboard.
	keys := make(chan int, 32)
	fillKeys := func() {
		for len(keys) < cap(keys) {
			keys <- 'i' // harmless local shortcut
		}
	}
	drainInto := func(s *renderState, mg *mouseGrabState) {
		for {
			select {
			case k := <-keys:
				s.handleKey(k)
			default:
				if want, ok := mg.take(); ok {
					s.mouse = want
				}
				return
			}
		}
	}

	mg := newMouseGrabState()
	fillKeys()
	translator := &inputTranslator{
		mode:      "terminal",
		mouse:     true,
		mouseGrab: mg,
		emit:      func(sdlEvent) error { return nil },
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- readKeys(ctx, int(pr.Fd()), keys, cancel, translator)
	}()

	state := renderState{mouse: true}
	// Send focus loss while the shortcut channel is completely full.
	if _, err := pw.WriteString("\x1b[O"); err != nil {
		t.Fatal(err)
	}
	// Give readKeys one poll cycle to process the sequence.
	time.Sleep(80 * time.Millisecond)
	drainInto(&state, mg)
	if state.mouse {
		t.Fatalf("after focus loss with full channel: renderer mouse=%v, want false", state.mouse)
	}

	// Send a click-to-grab while the shortcut channel is full again.
	fillKeys()
	if _, err := pw.WriteString("\x1b[<0;10;10M"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(80 * time.Millisecond)
	cancel()
	<-done
	drainInto(&state, mg)

	if !translator.mouse || !state.mouse {
		t.Fatalf("after release+click with full channel: parser=%v renderer=%v, want both true", translator.mouse, state.mouse)
	}
}

func TestForgetPointerClearsPendingDeltas(t *testing.T) {
	var emitted []sdlEvent
	full := true
	p := &inputTranslator{
		mode:  "terminal",
		mouse: true,
		emit: func(e sdlEvent) error {
			if full {
				return errInputQueueFull
			}
			emitted = append(emitted, e)
			return nil
		},
	}
	if err := p.motion(150, -40); err != nil {
		t.Fatal(err)
	}
	if p.pendDX != 150 || p.pendDY != -40 {
		t.Fatalf("expected pending delta (150, -40), got (%d, %d)", p.pendDX, p.pendDY)
	}
	p.forgetPointer()
	if p.pendDX != 0 || p.pendDY != 0 {
		t.Fatalf("forgetPointer left pending delta (%d, %d), want (0, 0)", p.pendDX, p.pendDY)
	}
	full = false
	if err := p.flushPending(); err != nil {
		t.Fatal(err)
	}
	if len(emitted) != 0 {
		t.Fatalf("delayed motion event emitted after forgetPointer: %v", emitted)
	}
}

func TestPendingQueueCapPreservesReleasesAndFreesBackingArray(t *testing.T) {
	var emitted []sdlEvent
	full := true
	p := &inputTranslator{
		mode: "terminal",
		emit: func(e sdlEvent) error {
			if full {
				return errInputQueueFull
			}
			emitted = append(emitted, e)
			return nil
		},
	}
	now := time.Now()
	for i := 0; i < 400; i++ {
		if err := p.key('w', 1, 0, true, now); err != nil {
			t.Fatal(err)
		}
	}
	if len(p.pending) > 256 {
		t.Fatalf("pending queue grew past cap: len=%d, want <= 256", len(p.pending))
	}
	// Key release must never be dropped even when pending is at cap.
	if err := p.key('w', 3, 0, true, now); err != nil {
		t.Fatal(err)
	}
	full = false
	if err := p.flushPending(); err != nil {
		t.Fatal(err)
	}
	if cap(p.pending) != 0 {
		t.Fatalf("pending kept old backing array after drain: cap=%d, want 0", cap(p.pending))
	}
	foundRelease := false
	for _, e := range emitted {
		if binary.LittleEndian.Uint32(e[0:4]) == 0x301 {
			foundRelease = true
			break
		}
	}
	if !foundRelease {
		t.Fatal("key release was dropped when pending queue was at cap")
	}
}

func TestShimRejectsOversizedFrameSHM(t *testing.T) {
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("cc not installed")
	}
	dir := t.TempDir()
	// Intercept shm_open so a buggy fallback never touches /dev/shm/loom_doom_shm.
	interceptSrc := filepath.Join(dir, "intercept.c")
	interceptSO := filepath.Join(dir, "libintercept.so")
	const interceptCode = `
#include <errno.h>
#include <stdio.h>
int shm_open(const char *name, int oflag, unsigned int mode) {
    (void)oflag; (void)mode;
    fprintf(stderr, "FALLBACK_TO_SHM_OPEN:%s\n", name ? name : "");
    errno = EACCES;
    return -1;
}
`
	if err := os.WriteFile(interceptSrc, []byte(interceptCode), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("cc", "-O2", "-shared", "-fPIC", "-o", interceptSO, interceptSrc).CombinedOutput(); err != nil {
		t.Fatalf("compile libintercept.so: %v\n%s", err, out)
	}
	shimSO := filepath.Join(dir, "libloomdoom.so")
	if err := os.WriteFile(shimSO, embeddedShim, 0600); err != nil {
		t.Fatal(err)
	}
	stubSrc := filepath.Join(dir, "stub.c")
	stubBin := filepath.Join(dir, "stub")
	if err := os.WriteFile(stubSrc, []byte("int main(void) { return 0; }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("cc", "-O2", "-o", stubBin, stubSrc).CombinedOutput(); err != nil {
		t.Fatalf("compile stub: %v\n%s", err, out)
	}

	oversized := "/" + strings.Repeat("a", 4096)
	cmd := exec.Command(stubBin)
	cmd.Env = append(os.Environ(),
		"LD_PRELOAD="+interceptSO+":"+shimSO,
		FrameSHMEnv+"="+oversized,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("stub exited unexpectedly: %v\n%s", err, out)
	}
	text := string(out)
	if strings.Contains(text, "FALLBACK_TO_SHM_OPEN") {
		t.Fatalf("shim fell back to shared shm_open for oversized %s:\n%s", FrameSHMEnv, text)
	}
	if !strings.Contains(text, "LOOM_DOOM_FRAME_SHM path too long") {
		t.Fatalf("expected clear too-long error for %s, got:\n%s", FrameSHMEnv, text)
	}
}

func TestInvalidateSHMSequenceRejectsFIFO(t *testing.T) {
	fifo := filepath.Join(t.TempDir(), "loom_doom_fifo")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- invalidateSHMSequence(fifo)
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("invalidateSHMSequence succeeded on a FIFO, want error")
		}
	case <-time.After(500 * time.Millisecond):
		// Unblock the open(O_WRONLY) goroutine before failing.
		if fd, err := syscall.Open(fifo, syscall.O_RDONLY|syscall.O_NONBLOCK, 0); err == nil {
			_ = syscall.Close(fd)
		}
		<-done
		t.Fatal("invalidateSHMSequence blocked on a FIFO without O_NONBLOCK")
	}
}
