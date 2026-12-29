# Input Capture Architecture — `loom-doom --mode capture`

`loom-doom --mode capture` replaces the terminal-based SGR/keyboard translator with a
small visible SDL2 grab surface that captures raw OS-level key and mouse events. This mode
delivers sub-frame latency, true key-up events in every terminal (terminal mode has them only where the Kitty keyboard
protocol is supported), and sub-pixel mouse delta accuracy — all without requiring `root`,
`/dev/input` access, or exotic kernel drivers.

---

## 1. Why Capture Mode?

| Concern | Terminal Mode | Capture Mode |
| :--- | :--- | :--- |
| Key-up events | Kitty keyboard protocol where supported (Kitty, Foot, Alacritty), else a bounded 75 ms tap; legacy repeats cannot safely infer a hold | True SDL `SDL_KEYUP` |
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
              │       ├── F12 / Shift-F12 / F11 / Shift-F11 write ordered UI actions to SHM; never reach Doom
              │       ├── SDL3: Ctrl+G or Esc (Esc reaches Doom first) releases grab; SDL2: Esc/M toggles it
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
| Capture status / HUD count | 8 | 4 bytes | Low byte has running/grab/focus/relative/error/backend flags; bits 8–30 count F12 events |
| Key event count | 12 | 4 bytes | Successfully written key down/up events |
| Mouse event count | 16 | 4 bytes | Successfully written mouse motion/button/wheel events |
| Capture request | 20 | 4 bytes | Atomic request; value `1` asks SDL3 helper to regrab, helper clears it |
| Last error | 24 | 36 bytes | First helper error, NUL-padded UTF-8 |
| Last input time | 60 | 4 bytes | Monotonic milliseconds when the latest key/mouse event entered the ring; `uint32` wrap |
| Ring slots | 64 | 256 × 56 bytes | `SDL_Event` union |
| UI action indexes | 14,400 | 8 bytes | Atomic head and tail counters |
| UI action slots | 14,408 | 56 bytes | Ordered F12, Shift-F12, F11, and Shift-F11 actions consumed by the renderer |

- **Path**: `/dev/shm/loom_doom_input_*` (unique suffix per session)
- **Total size**: `64 + 256 × 56 + 64 = 14 464 bytes`
- **Event size**: 56 bytes — matches `sizeof(SDL_Event)` on 64-bit Linux
- **Writer in terminal mode**: `inputTranslator` goroutine in `input.go`
- **Writer in capture mode**: `doom-capture` C process only (SGR mouse push suppressed)
- **Readers**: `libloomdoom.so` reads game events while intercepting `SDL_PollEvent`; the Go renderer drains the ordered UI-action queue.

> [!IMPORTANT]
> The single-writer invariant is enforced by disabling SGR mouse injection in `input.go`
> when `mode == "capture"`. Both writer paths sharing the ring without a mutex would
> corrupt events. Only `doom-capture` writes in capture mode.

The UI-action queue is separate from the SDL game-event ring because a status snapshot
cannot preserve the order of multiple HUD hotkeys received between renderer ticks. Keep
the queue indexes and slots, total SHM size, and field offsets synchronized across the Go,
capture-helper, and preload-shim layouts; the game-event ring continues to start at byte 64.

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

The helper first loads `libSDL3.so.0` at runtime and uses its transparent display-bounds
capture surface. If SDL3 cannot be loaded, it falls back to `libSDL2-2.0.so.0` (or
`libSDL2.so`) and uses the small visible SDL2 surface. Neither path needs SDL development
headers at build time; symbols are resolved with `dlsym`.

Set `LOOM_DOOM_CAPTURE_TRACE=/path/to/capture.log` to opt in to a helper trace. It records the
selected SDL video driver, window flags after creation and raise, focus request errors, surface
presentation errors, and each raw SDL event type (including window-event IDs). The trace is
written by the helper and flushed after each line so it can be inspected while capture is running.
`loom-doom --mode capture` automatically uses SDL3 when `libSDL3.so.0` loads, otherwise it
uses the SDL2 fallback. The `--debug` info line reports the selected backend; the trace records
the selection and, for SDL3, every window event, display-bounds geometry, focus/grab changes,
errors, per-second ring counter deltas, and the final partial counter bucket.

The SDL3 surface is borderless and transparent, positioned and sized to display bounds without
entering fullscreen state. Untinted pixels are zero RGBA; set `LOOM_DOOM_CAPTURE_TINT=1` for a
faint magenta tint with premultiplied alpha. It re-presents after expose and resize events, and
forwards keys, relative motion, buttons, and wheel events through the existing input ring. Press
`Ctrl+G` (not forwarded) or `Esc` (forwarded to Doom first) or move focus away to release and hide the surface. `F12` cycles no HUD → simple HUD → full
HUD → no HUD, `Shift-F12` hides it immediately, `F11` cycles row rendering mode, and `Shift-F11` cycles the glyph render mode (terminal `r`). The helper
consumes these keys and sends ordered actions through the appended SHM UI ring, so Doom never
receives them. In the terminal, press
`Enter`, `Ctrl+G` or `m`, or click, to grab again; `Esc`, the arrow keys and `WASD` are sent to Doom and then grab. `Ctrl+Q` or `F10` in the grabber quits the session. The SDL2 fallback keeps its small
visible window and existing controls.

Movement keys: the capture shim translates `W`/`S` to Doom's up/down and `A`/`D` to strafe
(`,`/`.`), in capture, terminal and hybrid modes; the arrows keep working. Only the scancode
changes, so cheats like `idkfa` and save names still get the letters: the launcher sets
`vanilla_keyboard_mapping 0` and the shim adds the text event Doom expects. `LOOM_DOOM_WASD=0`
turns this off. The native `choco` mode keeps Doom's own bindings.

Wayland findings: SDL2 surface alpha was treated as opaque, and GNOME previously made an SDL3
window opaque after a fullscreen transition. SDL 3.4.16's Wayland backend supports transparent
alpha buffers, and its buffer requires premultiplied color channels; nonzero RGB with zero alpha
produced a magenta glow. The current owner run confirms pointer capture on the default Wayland
backend but reports the updated tint window is opaque, despite transparent/fullscreen flags and
3072x1728 window/renderer output. This conflicts with the earlier X11 owner observation of tint;
do not combine those as one result. Wayland translucency remains unresolved pending renderer,
window-format, and backbuffer-alpha diagnostics plus owner-operated visual confirmation. The
backbuffer readback is pre-present only and cannot establish compositor output. Wayland pointer
lock only engages while the pointer is over the capture surface, so the display-bounds window
must remain over the pointer while grabbed.

Key behaviors:

| Event | Action |
| :--- | :--- |
| `SDL_KEYDOWN` / `SDL_KEYUP` | Written verbatim to SHM ring |
| `SDL_MOUSEMOTION` | Written as `SDL_MOUSEMOTION` with `xrel`/`yrel` |
| `SDL_MOUSEBUTTONDOWN/UP` | Written verbatim to SHM ring |
| `SDL_WINDOWEVENT_FOCUS_LOST` | SDL2 releases held keys; SDL3 releases the grab, stops relative mode, and hides its window |
| SDL2 `Esc` or `M` key | Toggles grab; cursor visible while released |
| `F12` | Cycle no HUD → simple HUD → full HUD → no HUD; consumed by helper |
| `Shift-F12` | Hide HUD immediately; consumed by helper |
| `F11` | Cycle row update mode (full-incremental, full, incremental); consumed by helper |
| `Shift-F11` | Cycle render glyph density (`six`, `half`, `quad`); consumed by helper |
| `Ctrl+G` | Releases grab (SDL3 also `Esc`, which is forwarded to Doom before the release); consumed even if already released; plain `g` is forwarded |
| SDL2 `F10` or `Ctrl-Q` | Calls `SDL_Quit()` and exits with code 0 |
| SDL3 `Ctrl+G` or `FOCUS_LOST` | Disables relative mode and hides the surface; helper stays available |
| SDL3 `F10` or `Ctrl-Q` | Exits helper and cancels the session |
| SDL3 TUI `m`, `Enter`, `Ctrl+G` or mouse click | Sets the SHM regrab request; helper shows and sizes to display bounds again |

---

## 6. Compile & Embed

```makefile
doom-shim: $(DOOM_SHIM) $(DOOM_CAPTURE)

refresh-doom-helpers: doom-shim
	cp $(DOOM_SHIM) $(INTERNAL_SHIM)
	cp $(DOOM_CAPTURE) $(INTERNAL_CAPTURE)
	sha256sum $(DOOM_HELPER_SRCS) > $(DOOM_HELPER_HASH)

check-doom-helpers:
	@sha256sum -c --status $(DOOM_HELPER_HASH) || ...
```

Normal builds (`make build-doom`, `make doom-shim`, `go install`) use the committed copies in
`internal/doom/libloomdoom.so` and `internal/doom/doom-capture` and never rewrite tracked files,
so end-users need no C toolchain.

Run `make refresh-doom-helpers` after editing `doom/shim/loomdoom_shim.c` or
`doom/capture/loomdoom_capture.c`, then commit the updated binaries and
`internal/doom/helpers.sha256`. Run `make check-doom-helpers` (also run by `make check`) to
verify that the recorded C source hashes match the committed helpers.

---

## 7. Grab Hotkeys

| Key | Effect |
| :--- | :--- |
| `Esc` | Toggle grab; cursor visible while released |
| `M` | Same as Esc — toggle |
| `Ctrl+G` | Release grab; harmless and consumed while already released |
| `F12` | Cycle no HUD → simple HUD → full HUD → no HUD; never forwarded to Doom |
| `Shift-F12` | Hide HUD immediately; never forwarded to Doom |
| `F11` | Cycle row update mode (full-incremental, full, incremental); never forwarded to Doom |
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

The graphical integration test needs a usable display connection. In a headless shell,
stale `DISPLAY` or `WAYLAND_DISPLAY` values can make it attempt the test and fail on display
authorization instead of taking its no-display skip path. For headless verification, clear
both variables explicitly: `env -u DISPLAY -u WAYLAND_DISPLAY make test-q1`.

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

## 10. Platform Scope and Container Findings

The capture path is verified on Linux Wayland and X11 hosts. This does not establish
native, windowless capture on macOS or Windows. The SDL2 fallback creates a small focusable
surface; SDL3's transparent display-bounds surface still needs per-platform verification
for permissions, focus, keyboard events, relative motion, and teardown.

The install-test container remains for published `go install`, IWAD download, and
headless-frame smoke checks. Bounded Wayland and X11 container probes failed in SDL
initialization because the image had no usable SDL2 video backend. Podman on macOS and
Windows runs Linux containers in a VM, so socket forwarding is not a portable way to
attach an SDL Linux window to the native host desktop. See
[`ContainerInstall.md`](ContainerInstall.md) and [the container/native capture research](studies/2026-10-06-container-and-native-capture-research.md).

Cross-platform native input capture without a visible capture surface is tracked in
[issue 069](../issues/069-native-cross-platform-mouse-and-keyboard-capture-for-loom-doom.md).
Use platform canaries before selecting native APIs, then move the stable reusable capture
backends into Loom Grab. The container-capture investigation is closed in [issue 068](../issues/068-discover-and-support-loom-doom-capture-mode-in-containers.md).

## 11. M1 Standalone SDL3 Canary

`doom/canary/input_capture.c` is a standalone SDL3 event/focus probe. It loads SDL3 at
runtime and is separate from the production `doom/capture/loomdoom_capture.c` helper. Build
with `make doom-capture-canary`; run with an explicit `SDL_VIDEODRIVER` using
`make run-doom-capture-canary`. See [`doom/canary/README.md`](../doom/canary/README.md) for
the physical-input procedure, synthetic-input distinction, visibility/permission notes, and
evidence template. The canary prints key down/up, relative motion, focus transitions,
relative-mode and mouse-grab request/release results, quit reasons, SDL version/backend, and
teardown status. It creates a hidden desktop-fullscreen window with `SDL_WINDOW_FULLSCREEN`
and `SDL_WINDOW_TRANSPARENT` set at creation. It draws premultiplied blue/cyan
(`24,64,128,128`, representing blue `48,128,255` at 50% alpha) and does not request global
window opacity. It presents the tint while hidden,
explicitly shows the window unless `--hidden` is passed, logs window and renderer-output
dimensions, then presents the tint again. It redraws on expose, resize, pixel-size, display-scale,
restore, fullscreen-transition, and render-reset events. While focused, it requests SDL relative
mode and a window mouse grab after `FOCUS_GAINED`. It explicitly releases both on focus loss and
requests them again on focus gain. SDL cannot promise the OS will never remove focus; Alt+Tab and
normal OS focus switching are not trapped.
The `not_hidden` state field only reports that SDL's hidden flag is clear; it does not prove
that the compositor displayed the surface. Flags and successful API requests are diagnostics,
not proof of visibility or delivered input.
Its bounded `--duration=N` option is for controlled startup/teardown checks only.

The canary creates a hidden borderless window with `SDL_WINDOW_FULLSCREEN` at creation, then
confirms the fullscreen request with `SDL_SetWindowFullscreen(window, true)`. SDL3 defines that
flag as desktop-resolution fullscreen; no exclusive display mode is selected. The flag at
creation lets SDL initialize the window/renderer at desktop size. The passed initial dimensions
are 640x360, but SDL documents these as ignored for desktop fullscreen. SDL/window-manager policy
can still reject or alter fullscreen. While hidden,
the canary creates a renderer, verifies SDL retained the transparent-window flag, logs renderer
name and window pixel format/alpha support, and reads back the clear once to report backbuffer
format and pixel RGBA where available. If the backbuffer readback does not preserve alpha 128,
it retries with SDL's `opengles2` renderer; SDL 3.4.16's Wayland GL path requests an 8-bit alpha
channel for transparent windows. The retry must report positive backbuffer alpha bits and alpha
128; if renderer creation or verification fails, it hides/destroys the window and exits before
showing. This pre-present readback cannot prove compositor output. The latest owner-provided
Wayland diagnostics showed `window_format=SDL_PIXELFORMAT_XRGB8888 alpha_bits=0` but
`BACKBUFFER_ALPHA ... SDL_PIXELFORMAT_ABGR8888 alpha_bits=8 rgba=24,64,128,128`. The source at
`5e33089` only retries when backbuffer alpha fails, so that report does not trigger the fallback
and the window remains opaque. The follow-up must gate on both window-format and backbuffer
alpha, then re-query the window format after choosing a renderer. It fills and presents premultiplied blue/cyan with alpha 128/255. It does not call `SDL_SetWindowOpacity`,
avoiding a second opacity multiplier. It then shows the window, logs SDL window and renderer-output sizes,
and presents again because backbuffer contents may not survive mapping. Expose, resize, pixel
size, display-scale, restore, fullscreen-transition, and renderer-reset events trigger another
full-target clear and present. If setup fails before showing, it exits while hidden; if a later
redraw fails, it hides the window before cleanup. The renderer is destroyed before its window. These flags and API
success do not prove the compositor honors per-pixel alpha or presents the expected desktop
size. Transparent-window and alpha support varies by backend/compositor, so the operator must
verify the dimensions and translucency visually. Keep Wayland and X11 reports distinct: the
latest owner report says Wayland pointer capture works but the window is opaque; an earlier X11
tint observation is not Wayland evidence. Pointer confinement from mouse grab is
separate from OS window focus: the canary releases grab and relative mode on focus loss, but
cannot prevent focus changes or trap Alt+Tab.

### Recorded Linux tool checks (2026-10-10)

Host: Fedora Linux 44 Workstation, x86_64, kernel `7.2.8-200.fc44.x86_64`; SDL 3.4.16.
The shell session was a Wayland session (`wayland-0`) with `DISPLAY=:0` (XWayland).
Permissions/prompts and actual compositor visibility were not independently assessed in
these noninteractive runs. Neither physical nor synthetic key/mouse input was sent, so
these runs are **not input-event validation**.

- **Wayland:** `SDL_VIDEODRIVER=wayland`; SDL reported driver `wayland`. A shown (not hidden)
  borderless window was requested; SDL flags reported no focus at creation. Relative-mode
  request returned success. No key, motion, focus-loss, or regrab events were observed in
the bounded run. `--duration=1` completed with `TEARDOWN complete`.
- **X11/XWayland:** `SDL_VIDEODRIVER=x11`; SDL reported driver `x11`. A shown (not hidden)
  borderless window was requested; SDL flags reported focus, and SDL emitted focus-gained
  followed by a successful relative-mode regrab request. No key, motion, or focus-loss
  events were observed in the bounded run. `--duration=1` completed with `TEARDOWN complete`.
  Separate X11 checks with `--hidden` reported `hidden=yes`, `focused=no`, and skipped the
  relative-mode request; `--transparent` reported `transparent=yes`, `focused=yes`, and a
  regrab request. Their physical visibility and input events were not assessed.

These bounded results establish startup, backend/focus reporting, and teardown, but do not
establish physical relative mouse delivery or permission policy on Linux. Existing Xvfb/frame
tests are not evidence for those behaviors.

An owner-supplied SDL X11 log from before the focus-control refinement showed ordinary
key-down and key-up events after focus gain, then focus loss while returning to the terminal;
Ctrl+C completed teardown. That log contained no `MOTION` events. It is focused-window
keyboard evidence only, not mouse evidence. The current canary additionally requests and
releases mouse grab and relative mode with focus transitions. This control behavior has not
been physically checked; no automated input checks were run for this refinement.

Native Windows and macOS hosts were unavailable; permissions, visibility, focus, input, and
teardown remain unverified there. Issue #069 remains open; owner-run Linux mouse-motion
evidence and native Windows/macOS runs are still required before M1 can be called verified.

## Game values bar

Below the image, `loom-doom` shows health, armor, ammo, arms and keys as text. The shim reads them
from Chocolate Doom's own variables through the binary's symbol table, not from pixels. This needs
an unstripped 3.1.1 binary (the one `make deps` builds on CachyOS); otherwise the bar is omitted.
The values follow the pixels in the frame SHM, with flags for in-level, menu and status bar.

## goom engine

[goom](https://github.com/ubunatic/goom), a pure Go Doom engine, is built into `loom-doom` and is
the default engine. `loom-doom` starts itself again as `loom-doom engine` (a hidden subcommand),
with no window, no preload shim and no SDL: the engine speaks the same frame and input shared
memory itself and plays audio through PulseAudio/PipeWire. MIDI music needs an `.sf2` SoundFont.
Without `--mode`, goom starts in capture mode (over SSH only with a waypipe display; see LoomDoom.md). `--mode choco` or `hybrid` selects Chocolate Doom,
as does `--engine chocolate`.
There is no native window, so choco and hybrid modes are not available.
Settings and saves live in `~/.config/goom`, apart from Chocolate Doom's.
