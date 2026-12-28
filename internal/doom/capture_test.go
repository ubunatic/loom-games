package doom

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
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

func TestCaptureSDL2ABIConstants(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "doom", "capture", "loomdoom_capture.c"))
	if err != nil {
		t.Fatalf("read capture helper source: %v", err)
	}

	constantPattern := regexp.MustCompile(`(?m)^\s*(SDL(?:3)?_[A-Z0-9_]+)\s*=\s*(0x[0-9a-fA-F]+|[0-9]+)\s*,?`)
	constants := make(map[string]uint64)
	for _, match := range constantPattern.FindAllSubmatch(source, -1) {
		value, err := strconv.ParseUint(string(match[2]), 0, 32)
		if err != nil {
			t.Fatalf("parse %s value: %v", match[1], err)
		}
		constants[string(match[1])] = value
	}

	// Values checked against SDL2's SDL_events.h, SDL_video.h, SDL_scancode.h.
	want := map[string]uint64{
		"SDL_INIT_VIDEO": 0x20, "SDL_INIT_EVENTS": 0x4000,
		"SDL_WINDOW_SHOWN": 0x4, "SDL_WINDOW_BORDERLESS": 0x10,
		"SDL_WINDOW_INPUT_FOCUS":   0x200,
		"SDL_WINDOW_ALWAYS_ON_TOP": 0x8000,
		"SDL_QUIT":                 0x100, "SDL_WINDOWEVENT": 0x200,
		"SDL_KEYDOWN": 0x300, "SDL_KEYUP": 0x301,
		"SDL_MOUSEMOTION": 0x400, "SDL_MOUSEBUTTONDOWN": 0x401,
		"SDL_MOUSEBUTTONUP": 0x402, "SDL_MOUSEWHEEL": 0x403,
		"SDL_WINDOWEVENT_ENTER": 10, "SDL_WINDOWEVENT_LEAVE": 11,
		"SDL_WINDOWEVENT_FOCUS_GAINED": 12, "SDL_WINDOWEVENT_FOCUS_LOST": 13,
		"SDL_SCANCODE_M": 16, "SDL_SCANCODE_Q": 20,
		"SDL_SCANCODE_ESCAPE": 41, "SDL_SCANCODE_F10": 67, "SDL_SCANCODE_F11": 68, "SDL_SCANCODE_F12": 69,
		// Values pinned against upstream SDL3 SDL_video.h, SDL_events.h, and SDL_keycode.h.
		"SDL3_INIT_VIDEO": 0x20, "SDL3_INIT_EVENTS": 0x4000,
		"SDL3_WINDOW_BORDERLESS":  0x10,
		"SDL3_WINDOW_TRANSPARENT": 0x40000000, "SDL3_WINDOW_INPUT_FOCUS": 0x200,
		"SDL3_EVENT_QUIT": 0x100, "SDL3_EVENT_WINDOW_SHOWN": 0x202,
		"SDL3_EVENT_WINDOW_EXPOSED": 0x204, "SDL3_EVENT_WINDOW_RESIZED": 0x206,
		"SDL3_EVENT_WINDOW_PIXEL_SIZE_CHANGED": 0x207, "SDL3_EVENT_WINDOW_MOUSE_ENTER": 0x20c,
		"SDL3_EVENT_WINDOW_MOUSE_LEAVE":  0x20d,
		"SDL3_EVENT_WINDOW_FOCUS_GAINED": 0x20e, "SDL3_EVENT_WINDOW_FOCUS_LOST": 0x20f,
		"SDL3_EVENT_WINDOW_CLOSE_REQUESTED":  0x210,
		"SDL3_EVENT_WINDOW_ENTER_FULLSCREEN": 0x217, "SDL3_EVENT_WINDOW_LEAVE_FULLSCREEN": 0x218,
		"SDL3_EVENT_KEY_DOWN": 0x300, "SDL3_EVENT_KEY_UP": 0x301,
		"SDL3_EVENT_MOUSE_MOTION": 0x400, "SDL3_EVENT_MOUSE_BUTTON_DOWN": 0x401,
		"SDL3_EVENT_MOUSE_BUTTON_UP": 0x402, "SDL3_EVENT_MOUSE_WHEEL": 0x403,
		"SDL3_KEY_ESCAPE": 0x1b,
	}
	for name, expected := range want {
		if actual, ok := constants[name]; !ok || actual != expected {
			t.Errorf("%s = %d (present %t), want %d", name, actual, ok, expected)
		}
	}

	for _, assertion := range []string{
		"sizeof(SDL_Event) == 56",
		"offsetof(SDL_WindowEventLayout, event) == 12",
		"offsetof(SDL_KeyboardEventLayout, scancode) == 16",
		"offsetof(SDL_KeyboardEventLayout, modifiers) == 24",
		"surface format=%s code=0x%08x",
		"surface method=SDL_MapRGBA color=magenta alpha=128 presented",
		"surface update error: %s",
		"sizeof(SDL3_Event) == 128",
		"offsetof(SDL3_SurfaceFormatPrefix, format) == 4",
		"offsetof(SDL3_SurfaceFormatPrefix, width) == 8",
		"offsetof(SDL3_SurfaceFormatPrefix, height) == 12",
		"offsetof(SDL3_KeyboardEventLayout, keycode) == 28",
		"libSDL3.so.0",
		"capture backend=SDL3 selected library=libSDL3.so.0",
		"capture backend=SDL2 fallback=SDL3-unavailable error=%s",
		"capture backend=SDL2 selected fallback=libSDL3.so.0-unavailable",
		"SDL3 present reason=%s size=%dx%d format=%s alpha=0x%02x tint=%s",
		"LOOM_DOOM_CAPTURE_TINT",
		"SDL3 ring_events_per_second keys=%u mouse=%u",
		"ring->reserved + 4",
		"ring->reserved + 8",
		"ev->type == 0x300u || ev->type == 0x301u",
		"ev->type >= 0x400u && ev->type <= 0x403u",
		"SDL3 window_event=%s",
		"SDL3 windowed-fullscreen phase=start",
		"SDL3 windowed-fullscreen phase=regrab",
		"SDL3 final window position=%d,%d size=%dx%d",
		"SDL3 startup focus loss ignored before first FOCUS_GAINED",
		"SDL3 capture released by=FOCUS_LOST window=hidden",
		"SDL3 HUD action requested by=%s",
		"quit-key-F10",
		"quit-key-Ctrl-Q",
		"SDL_SCANCODE_F12 = 69",
		"SDL3 exit reason=%s",
		"SDL3 ring_events_per_second keys=%u mouse=%u interval_ms=%d final=1",
		"SDL3 input ring full; key event dropped",
		"SDL3 input ring full; mouse event dropped",
		"SDL3 regrab request received",
		"SDL3 capture released by=",
		"SDL3_EVENT_WINDOW_EXPOSED",
		"SDL3_EVENT_WINDOW_PIXEL_SIZE_CHANGED",
		"SDL3_EVENT_MOUSE_BUTTON_DOWN",
		"offsetof(SDL3_MouseWheelEventLayout, integer_x) == 44",
		"sizeof(SDL3_KeyboardEventLayout) == 40",
		"sizeof(SDL3_MouseMotionEventLayout) == 48",
		"sizeof(SDL3_MouseButtonEventLayout) == 40",
		"sizeof(SDL3_MouseWheelEventLayout) == 56",
		"sizeof(SDL3_WindowEventLayout) == 32",
		"printf(\"READY\\n\")",
		"SDL3 missing symbol=SDL_",
		"SDL3_SYM(relative_mode_fn, SetWindowRelativeMouseMode)",
	} {
		if !strings.Contains(string(source), assertion) {
			t.Errorf("capture helper is missing SDL2 ABI assertion %q", assertion)
		}
	}
	if strings.Contains(string(source), "SDL3_SYM(fullscreen_fn, SetWindowFullscreen)") ||
		strings.Contains(string(source), "SDL3_WINDOW_FULLSCREEN =") {
		t.Error("SDL3 capture must use windowed fullscreen without fullscreen state")
	}
	for _, retired := range []string{"LOOM_DOOM_CAPTURE_SHRINK", "SDL_SetWindowOpacity", "phase=shrink"} {
		if strings.Contains(string(source), retired) {
			t.Errorf("retired capture canary %q remains in helper", retired)
		}
	}
}

func TestSDL3CaptureFillIsTransparentBlackOrPremultipliedTint(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "doom", "capture", "loomdoom_capture.c"))
	if err != nil {
		t.Fatalf("read capture helper source: %v", err)
	}
	fill := "uint32_t color = 0;\n    if (alpha != 0) {\n        const uint8_t red = (uint8_t)((255u * alpha) / 255u);\n        const uint8_t green = (uint8_t)((32u * alpha) / 255u);\n        const uint8_t blue = (uint8_t)((160u * alpha) / 255u);\n        color = map_rgba(surface, red, green, blue, alpha);"
	if !strings.Contains(string(source), fill) {
		t.Fatal("SDL3 untinted fill must be zero; enabled tint must premultiply every RGB channel by alpha")
	}
}

func TestSDL3LoadedFunctionsMatchUpstreamHeaders(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "doom", "capture", "loomdoom_capture.c"))
	if err != nil {
		t.Fatalf("read capture helper source: %v", err)
	}

	// Declaration names checked against libsdl-org/SDL include/SDL3 headers.
	upstreamHeaders := map[string]string{
		"SDL_init.h":    "bool SDL_Init(SDL_InitFlags flags); void SDL_Quit(void);",
		"SDL_video.h":   "SDL_Window *SDL_CreateWindow(const char *title, int w, int h, SDL_WindowFlags flags); void SDL_DestroyWindow(SDL_Window *window); SDL_WindowFlags SDL_GetWindowFlags(SDL_Window *window); bool SDL_RaiseWindow(SDL_Window *window); bool SDL_ShowWindow(SDL_Window *window); bool SDL_HideWindow(SDL_Window *window); SDL_Surface *SDL_GetWindowSurface(SDL_Window *window); bool SDL_UpdateWindowSurface(SDL_Window *window); const char *SDL_GetCurrentVideoDriver(void); bool SDL_SyncWindow(SDL_Window *window); SDL_DisplayID SDL_GetDisplayForWindow(SDL_Window *window); bool SDL_GetDisplayBounds(SDL_DisplayID displayID, SDL_Rect *rect); bool SDL_SetWindowPosition(SDL_Window *window, int x, int y); bool SDL_SetWindowSize(SDL_Window *window, int w, int h); bool SDL_GetWindowSize(SDL_Window *window, int *w, int *h); bool SDL_GetWindowPosition(SDL_Window *window, int *x, int *y);",
		"SDL_mouse.h":   "bool SDL_SetWindowRelativeMouseMode(SDL_Window *window, bool enabled);",
		"SDL_events.h":  "bool SDL_PollEvent(SDL_Event *event);",
		"SDL_timer.h":   "void SDL_Delay(Uint32 ms);",
		"SDL_surface.h": "Uint32 SDL_MapSurfaceRGBA(SDL_Surface *surface, Uint8 r, Uint8 g, Uint8 b, Uint8 a); bool SDL_FillSurfaceRect(SDL_Surface *dst, const SDL_Rect *rect, Uint32 color);",
		"SDL_error.h":   "const char *SDL_GetError(void);",
		"SDL_pixels.h":  "const char *SDL_GetPixelFormatName(SDL_PixelFormat format);",
	}
	declarationPattern := regexp.MustCompile(`\b(SDL_[A-Za-z0-9_]+)\s*\(`)
	declared := make(map[string]string)
	for header, prototypes := range upstreamHeaders {
		for _, match := range declarationPattern.FindAllStringSubmatch(prototypes, -1) {
			declared[match[1]] = header
		}
	}

	loadedPattern := regexp.MustCompile(`SDL3_SYM\([^,]+,\s*([A-Za-z0-9_]+)\);`)
	loaded := make(map[string]bool)
	for _, match := range loadedPattern.FindAllSubmatch(source, -1) {
		loaded["SDL_"+string(match[1])] = true
	}
	if len(loaded) == 0 {
		t.Fatal("no SDL3 dlsym names found")
	}
	for name := range loaded {
		if header, ok := declared[name]; !ok {
			t.Errorf("SDL3 helper loads %s, absent from the pinned upstream headers", name)
		} else if !strings.Contains(upstreamHeaders[header], name+"(") {
			t.Errorf("SDL3 declaration for %s is not recorded in %s", name, header)
		}
	}
	for name, header := range declared {
		if !loaded[name] {
			t.Errorf("pinned SDL3 header declaration %s (%s) is not loaded by the helper", name, header)
		}
	}
}

func TestCaptureStartupFailureReturnsWithoutDebug(t *testing.T) {
	t.Setenv("LOOM_DOOM_CAPTURE", filepath.Join(t.TempDir(), "missing-doom-capture"))
	err := RunSession(context.Background(), Runner{Mode: "capture"}, Renderer{}, 35)
	if err == nil || !strings.Contains(err.Error(), "capture helper") {
		t.Fatalf("RunSession error = %v, want capture helper startup error", err)
	}
}

func TestCaptureRegrabRequestHeader(t *testing.T) {
	queue := &inputQueue{mapped: make([]byte, inputSHMSize)}
	queue.requestCaptureRegrab()
	if got := atomic.LoadUint32((*uint32)(unsafe.Pointer(&queue.mapped[inputRequestOffset]))); got != captureRequestRegrab {
		t.Fatalf("capture request at SHM offset %d = %d, want %d", inputRequestOffset, got, captureRequestRegrab)
	}
	if inputStatusOffset != 8 || inputKeysOffset != 12 || inputMouseOffset != 16 || inputRequestOffset != 20 || inputErrorOffset != 24 || inputErrorSize != 36 || inputLastInputOffset != 60 {
		t.Fatalf("input header ABI changed unexpectedly: status=%d keys=%d mouse=%d request=%d error=%d+%d timestamp=%d",
			inputStatusOffset, inputKeysOffset, inputMouseOffset, inputRequestOffset, inputErrorOffset, inputErrorSize, inputLastInputOffset)
	}
	source, err := os.ReadFile(filepath.Join("..", "..", "doom", "capture", "loomdoom_capture.c"))
	if err != nil {
		t.Fatal(err)
	}
	for _, assertion := range []string{
		"offsetof(input_ring, reserved) + 12 == 20",
		"offsetof(input_ring, reserved) + 16 == 24",
		"offsetof(input_ring, reserved) + 52 == INPUT_LAST_INPUT_OFFSET",
		"offsetof(input_ring, ui_head) == 64u + INPUT_CAPACITY * 56u",
		"scancode == SDL_SCANCODE_F12",
		"scancode == SDL_SCANCODE_F11",
		"UI_ACTION_RENDER_MODE_CYCLE : UI_ACTION_RENDER_TOGGLE)",
		"scancode == SDL_SCANCODE_G &&",
		"if (grab_active)",
		"push_event(ring, &translated)",
		"toggle_hud(ring, (modifiers & 0x0003) != 0)",
		"push_ui_action(ring, hide ? UI_ACTION_HUD_HIDE : UI_ACTION_HUD_CYCLE)",
		"SDL3 HUD action requested by=%s",
		"SDL3 capture released by=%s",
		"scancode == SDL_SCANCODE_ESCAPE",
		"SDL2 capture released by=Ctrl+G",
		"STATUS_HUD_TOGGLE_MASK",
		"INPUT_ERROR_SIZE",
		"SDL3 regrab request received",
		"SDL3 capture released by=",
		"LOOM_DOOM_CAPTURE_TINT",
		"SDL3 present reason=%s size=%dx%d",
		"SDL3 ring_events_per_second keys=%u mouse=%u",
		"motion_remainder_x",
	} {
		if !strings.Contains(string(source), assertion) {
			t.Errorf("capture helper is missing M8 invariant %q", assertion)
		}
	}
}

func TestCaptureHUDStatusCounterAndInputTimestamp(t *testing.T) {
	queue := &inputQueue{mapped: make([]byte, inputSHMSize)}
	status := (*uint32)(unsafe.Pointer(&queue.mapped[inputStatusOffset]))
	atomic.StoreUint32(status, inputStatusBackendSDL3|7<<inputStatusHUDToggleShift)
	if got := queue.hudToggleCount(); got != 7 {
		t.Fatalf("HUD action counter = %d, want 7 from status bits 8-30", got)
	}
	event := sdlEvent{}
	event.put(0, 0x300)
	if err := queue.push(event); err != nil {
		t.Fatal(err)
	}
	keys, mouse := queue.inputCounters()
	if keys != 1 || mouse != 0 || queue.lastInputTimestamp() == 0 {
		t.Fatalf("input metrics keys=%d mouse=%d timestamp=%d", keys, mouse, queue.lastInputTimestamp())
	}
	if _, ok := queue.lastInputLatencyMS(); !ok {
		t.Fatal("missing monotonic input latency timestamp")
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
			strings.Contains(stderrBuf.String(), "Failed to create grab window") ||
			strings.Contains(stderrBuf.String(), "Authorization required, but no authorization protocol specified") {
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

func TestCaptureFallsBackToTerminalMode(t *testing.T) {
	// A helper that exits before it is ready.
	helper, err := exec.LookPath("false")
	if err != nil {
		t.Skip("no false command")
	}
	t.Setenv("LOOM_DOOM_CAPTURE", helper)
	start := func(r *Renderer) (string, func() error, error) {
		d := &CaptureDiagnostics{}
		r.Capture, r.InputMode = d, "capture"
		return startCaptureInput(context.Background(), filepath.Join(t.TempDir(), "input"), func() {}, r, d)
	}

	r := Renderer{CaptureFallback: "fell back", Debug: true}
	mode, stop, err := start(&r)
	if err != nil || mode != "terminal" || stop != nil || r.InputMode != "terminal" || r.Capture != nil || r.Notice != "fell back" {
		t.Fatalf("automatic capture = %q, %v; renderer %+v", mode, err, r)
	}
	r = Renderer{}
	if _, _, err := start(&r); err == nil {
		t.Fatal("explicit capture did not report the helper error")
	}
	r = Renderer{Debug: true}
	if mode, _, err := start(&r); err != nil || mode != "capture" || r.Capture == nil {
		t.Fatalf("debug capture = %q, %v", mode, err)
	}
}
