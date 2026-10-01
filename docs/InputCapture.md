# Input Capture Architecture — `loom-doom --mode capture`

`loom-doom --mode capture` replaces the terminal-based SGR/keyboard translator with a
small visible SDL2 grab surface that captures raw OS-level key and mouse events. This mode
delivers sub-frame latency, true key-up events (solving the synthetic-release limitation of
terminal input), and sub-pixel mouse delta accuracy — all without requiring `root`,
`/dev/input` access, or exotic kernel drivers.

---

## 1. Why Capture Mode?

| Concern | Terminal Mode | Capture Mode |
| :--- | :--- | :--- |
| Key-up events | Synthetic (80 ms timer) | True SDL `SDL_KEYUP` |
| Mouse delta | SGR pixel approximation | `SDL_MOUSEMOTION` xrel/yrel |
| Cursor visibility | Visible in host terminal | Hidden (grab surface) |
| Distro requirements | None | SDL2 (already present) |
| Root / `/dev/input` | Not needed | Not needed |
| Wayland / X11 | Works | Works (SDL2 abstracts both) |

The small-grab-surface approach was chosen over two alternatives:

- **evdev (`/dev/input/event*`)** — requires `root` or `input` group membership; brittle
  device enumeration across distros; does not hide the OS cursor.
- **Wayland `libei` / XDG InputCapture portal** — portal-gated (user must approve), still
  in flux on Fedora/GNOME 46, does not work on X11.

---

## 2. Process Architecture

```
Terminal (Tilix / Foot)
  └── loom-doom (Go)           [cmd/loom-doom/main.go]
        └── RunSession()       [internal/doom/session.go]
              ├── createInputQueue()     → /dev/shm/loom_doom_input_*  (SHM ring)
              ├── StartGrabCapture()     → doom-capture process
              │     [doom/capture/loomdoom_capture.c]
              │       ├── Creates a visible SDL2 or transparent display-bounds SDL3 input surface
              │       ├── SDL_ShowCursor(0) + SDL_SetRelativeMouseMode(1)
              │       │     Wayland: zwp_pointer_constraints hides OS cursor
              │       │     X11:     XGrabPointer hides OS cursor
              │       ├── Writes "READY\n" to stdout → Go unblocks
              │       ├── Polls SDL events: KEYDOWN/KEYUP/MOUSEMOTION/BUTTONS
              │       ├── Writes SDL_Event structs into SHM input ring (sole writer)
              │       ├── Grab toggle: Esc or M → releases grab, restores cursor
              │       ├── Focus tracking: releases held keys on FOCUS_LOST
              │       └── Quit: F10 or Ctrl-Q → exits → Go cancel() propagates
              ├── Runner.Run()           [internal/doom/runner.go]
              │     └── chocolate-doom  (SDL_VIDEODRIVER=dummy, LD_PRELOAD=libloomdoom.so)
              │           └── libloomdoom.so shim  [doom/shim/loomdoom_shim.c]
              │                 ├── SDL_PollEvent      → reads from SHM input ring
              │                 ├── SDL_GetRelativeMouseState → reads from SHM
              │                 └── SDL_RenderPresent  → writes framebuffer to SHM
              └── renderStream()        [internal/doom/render.go]
                    └── reads SHM framebuffer → ANSI terminal output
```

---

## 3. Input Ring Buffer ABI

Shared between the Go host process, the `doom-capture` C helper, and `libloomdoom.so`.

| Field | Offset | Size | Notes |
| :--- | :--- | :--- | :--- |
| `head` | 0 | 4 bytes (`uint32`) | Read index |
| `tail` | 4 | 4 bytes (`uint32`) | Write index |
| Capture status | 8 | 4 bytes | Running, grab, focus, relative mouse, and error flags |
| Key event count | 12 | 4 bytes | Successfully written key down/up events |
| Mouse event count | 16 | 4 bytes | Successfully written mouse motion/button/wheel events |
| Capture request | 20 | 4 bytes | Atomic request; value `1` asks SDL3 helper to regrab, helper clears it |
| Last error | 24 | 40 bytes | First helper error, NUL-padded UTF-8 |
| Ring slots | 64 | 256 × 56 bytes | `SDL_Event` union |

- **Path**: `/dev/shm/loom_doom_input_*` (unique suffix per session)
- **Total size**: `64 + 256 × 56 = 14 464 bytes`
- **Event size**: 56 bytes — matches `sizeof(SDL_Event)` on 64-bit Linux
- **Writer in terminal mode**: `inputTranslator` goroutine in `input.go`
- **Writer in capture mode**: `doom-capture` C process only (SGR mouse push suppressed)
- **Reader**: `libloomdoom.so` shim intercepting `SDL_PollEvent`

> [!IMPORTANT]
> The single-writer invariant is enforced by disabling SGR mouse injection in `input.go`
> when `mode == "capture"`. Both writer paths sharing the ring without a mutex would
> corrupt events. Only `doom-capture` writes in capture mode.

---

## 4. Go Lifecycle Manager (`capture.go`)

`StartGrabCapture(ctx, binPath, cancel)` in [`internal/doom/capture.go`](file:///home/uwe/projects/loom-games/internal/doom/capture.go):

1. **Extract**: `doom-capture` binary is embedded via `//go:embed doom-capture`; extracted to
   a temp path with `chmod 0700` if not already present at `binPath`.
2. **Start**: `exec.CommandContext` with `cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}`
   — places the helper in its own process group for clean kill.
3. **READY handshake**: reads stdout line-by-line; blocks until `"READY"` is received (or
   process exits). Guarantees grab is active before the game starts.
4. **Monitor goroutine**: `cmd.Wait()` result is sent on `exitCh chan error` (buffered 1).
   If the exit was unexpected (not via `closeFn`), `cancel()` is called to propagate
   session teardown.
5. **Teardown (`closeFn`)**: sets `stopped` flag, sends `SIGTERM` to the process group
   (`syscall.Kill(-pid, SIGTERM)`), waits up to 1 s, then `SIGKILL`. `sync.Once`
   prevents double teardown.

### Path Resolution (mirrors shim pattern)

1. Explicit `--doom-capture` flag (if provided)
2. `LOOM_DOOM_CAPTURE` environment variable
3. `./doom-capture` in CWD
4. Embedded binary (extracted on first use)

---

## 5. C Helper (`loomdoom_capture.c`)

Source: [`doom/capture/loomdoom_capture.c`](file:///home/uwe/projects/loom-games/doom/capture/loomdoom_capture.c)

Built with: `gcc -O2 -Wall -Wextra -Werror -std=c11`

SDL2 is loaded at runtime via `dlopen("libSDL2-2.0.so.0", RTLD_LAZY)` — no compile-time
SDL2 dev headers required. Symbols are resolved with `dlsym` before `SDL_Init`.

Set `LOOM_DOOM_CAPTURE_TRACE=/path/to/capture.log` to opt in to a helper trace. It records the
selected SDL video driver, window flags after creation and raise, focus request errors, surface
presentation errors, and each raw SDL event type (including window-event IDs). The trace is
written by the helper and flushed after each line so it can be inspected while capture is running.
The capture surface uses an approximately 50% alpha magenta fill when its SDL pixel format has an
alpha channel; otherwise the helper logs that format and tries `SDL_SetWindowOpacity(0.5)`.

For the opt-in M5 focus/shrink canary, set `LOOM_DOOM_CAPTURE_SHRINK=1`. The helper creates a
fullscreen-desktop window on the display under the pointer when SDL reports global pointer
coordinates, waits up to two seconds for keyboard and mouse focus, then exits fullscreen, shrinks
to 1×1, and re-presents. The SDL Wayland backend does not expose global pointer coordinates, so it
falls back to the primary display and traces that choice. The timestamped trace records the phases,
flags, and per-second mouse-motion event counts after shrinking. With the variable unset, capture
keeps the normal 32×32 window behavior.

For the opt-in SDL3 capture path, run `LOOM_DOOM_CAPTURE_SDL3=1 loom-doom --mode capture`.
This bypasses the normal SDL2 helper path and loads `libSDL3.so.0` directly. It creates a
borderless transparent window positioned and sized to the display bounds without entering the
fullscreen state. It presents a fully transparent surface by default, raises the window, and
enables relative mouse mode. Set `LOOM_DOOM_CAPTURE_TINT=1` to show the faint magenta alpha `0x20`
debug tint. SDL3 re-presents after expose, logical resize, and pixel-size resize events so the
buffer tracks HiDPI fullscreen dimensions. Keyboard, relative motion, buttons, and wheel events are
translated into the existing SDL2 event ABI and written to the shared input ring. F12 or focus loss
releases the grab by disabling relative mode and hiding the window; press `m` in the terminal to
regrab. Ctrl+Q or F10 in the helper quits the session. `LOOM_DOOM_CAPTURE_TRACE` records every SDL3
window event by name, windowed-fullscreen positioning and final geometry, focus/grab
changes, errors, per-second ring counter deltas, and the final partial counter bucket. Auto-regrab
on terminal focus remains a future step. The default SDL2 behavior is unchanged.

Key behaviors:

| Event | Action |
| :--- | :--- |
| `SDL_KEYDOWN` / `SDL_KEYUP` | Written verbatim to SHM ring |
| `SDL_MOUSEMOTION` | Written as `SDL_MOUSEMOTION` with `xrel`/`yrel` |
| `SDL_MOUSEBUTTONDOWN/UP` | Written verbatim to SHM ring |
| `SDL_WINDOWEVENT_FOCUS_LOST` | SDL2 releases held keys; SDL3 releases the grab, stops relative mode, and hides its window |
| SDL2 `Esc` or `M` key | Releases grab; cursor visible |
| SDL2 `F10` or `Ctrl-Q` | Calls `SDL_Quit()` and exits with code 0 |
| SDL3 `F12` or `FOCUS_LOST` | Disables relative mode and hides the surface; helper stays available |
| SDL3 `F10` or `Ctrl-Q` | Exits helper and cancels the session |
| SDL3 TUI `m` | Sets the SHM regrab request; helper shows and sizes to display bounds again |

---

## 6. Compile & Embed

```makefile
DOOM_CAPTURE    := doom-capture
INTERNAL_CAPTURE := internal/doom/doom-capture

$(DOOM_CAPTURE): doom/capture/loomdoom_capture.c
	gcc -O2 -Wall -Wextra -Werror -std=c11 -o $@ $<

$(INTERNAL_CAPTURE): $(DOOM_CAPTURE)
	cp $(DOOM_CAPTURE) $(INTERNAL_CAPTURE)
```

Run `make doom-shim` (which rebuilds both the shim and capture binary) after editing
`loomdoom_capture.c`. The compiled binary is committed to `internal/doom/doom-capture`
and embedded at build time, so end-users need no C toolchain.

---

## 7. Grab Hotkeys

| Key | Effect |
| :--- | :--- |
| `Esc` | Release grab; cursor visible; press any key to re-grab |
| `M` | Same as Esc — toggle |
| `F10` | Quit capture helper → session ends |
| `Ctrl-Q` | Same as F10 |

---

## 8. Wayland vs. X11 Notes

`SDL_SetRelativeMouseMode(1)` is the single cross-platform API call that:
- On **Wayland/GNOME**: triggers `zwp_pointer_constraints_v1` (pointer lock) — cursor is
  hidden and confined to the surface by the compositor.
- On **X11**: calls `XGrabPointer` — cursor is hidden and confined to the SDL window.

The 32×32 borderless window is intentionally visible so Wayland compositors can focus it.
The helper raises the window and explicitly requests input focus; a compositor may still
deny activation, in which case the info bar reports `focus no` and SDL's focus error.

The grab surface approach is tested and confirmed working on:
- Fedora 40 + GNOME 46 (Wayland, `wayland-0`)
- Ubuntu 24.04 (X11 fallback via XWayland)

---

## 9. Research Notes

The following alternatives were evaluated and ruled out during the design phase:

### `evdev` / `libevdev`
- Reads from `/dev/input/event*` kernel device nodes.
- **Pros**: kernel-level, distro-independent, true raw events.
- **Cons**: requires `root` or `input` group; device node enumeration is fragile;
  does not interact with the compositor cursor stack.

### Wayland `libei` / XDG InputCapture Portal
- D-Bus portal (`org.freedesktop.portal.InputCapture`) + `libei` for event stream.
- **Pros**: Wayland-native, compositor-endorsed.
- **Cons**: portal-gated (requires user approval dialog); only available on Wayland;
  unstable API on Fedora 40 / GNOME 46 at time of research; no X11 fallback.

### Chosen: SDL2 Grab Surface
- Transparent 16×16 SDL borderless window + `SDL_SetRelativeMouseMode`.
- **Pros**: works on both Wayland and X11; no permissions needed; SDL2 already present;
  cursor hidden at compositor level; clean release via hotkey.
- **Cons**: visible window in `wmctrl -l` (but invisible to user); requires a display
  connection (cannot run in SSH-only headless).
