# Loom Doom Architecture & Engine Guide

`loom-doom` is a high-performance terminal Doom player that pairs a headless instance of Chocolate Doom with a zero-latency POSIX shared memory (SHM) frame interceptor and ANSI subpixel renderers (`six`, `half`, `quad`).

The default engine is the built-in pure Go goom (see [InputCapture.md](InputCapture.md#goom-engine)). The Chocolate Doom design below applies to `--engine chocolate` and the window modes.

---

## Install

```sh
go install ubunatic.com/loom-games/cmd/loom-doom@latest && "$(go env GOPATH)/bin/loom-doom" setup
loom-doom           # in a new terminal
```

`setup` installs system packages and the doom1 shareware WAD, and sets up PATH and shell completion.

`setup` supports Arch, Debian/Ubuntu and Alpine based x86-64 systems and asks through the package manager
before installing (`--yes` skips that, `--dry-run` only shows the plan, `--no-packages`, `--no-wad`
and `--no-shell` skip a step). On Alpine (musl) it installs only a SoundFont: the embedded capture
helper needs glibc, so use `--mode terminal`. It does not install Chocolate Doom, the optional second engine.

Building needs Go 1.26 or newer; older distribution packages have to fetch it with
`GOTOOLCHAIN=auto`. `make test-install` checks the whole install in clean Arch, Ubuntu and Alpine
containers, `make test-install VERSION=latest` checks the released version.

## 1. System Architecture

```
+-------------------------------------------------------------+
|                      loom-doom CLI                          |
|  (cmd/loom-doom/main.go & internal/doom/session.go)         |
+------------------------------+------------------------------+
                               |
            +------------------+------------------+
            |                                     |
            v                                     v
+-----------------------+             +-----------------------+
|  Supervised Process   |             |   Terminal Renderer   |
|   (Chocolate Doom)    |             |   & Input Handler     |
+-----------+-----------+             +-----------+-----------+
            |                                     ^
     LD_PRELOAD shim                              |
    (libloomdoom.so)                              |
            |                                     |
            v                                     |
+-------------------------------------------------+-----------+
|          POSIX Shared Memory IPC Channels                   |
|  - Framebuffer: LOOM_DOOM_FRAME_SHM    (Lock-free atomic)   |
|  - Input Ring:  LOOM_DOOM_INPUT_SHM    (SGR -> SDL_Event)   |
|  - Parent Pipe: LOOM_DOOM_PARENT_FD    (EOF -> exit)        |
+-------------------------------------------------------------+
```

### Core Packages & Modules
* **`cmd/loom-doom/`**: Cobra CLI entry point, flag completion (`bash`, `zsh`, `fish`, `powershell`), signal handling, and runtime configuration.
* **IWAD selection**: `--wad` accepts a path or a spec-defined name (`doom1`, `freedoom1`, `freedoom2`). `loom-doom wad list` shows installed files; `loom-doom wad fetch <name>` downloads configured files and verifies size and SHA-1 before installing under `~/.local/share/games/doom`.
* **`doom/shim/loomdoom_shim.c`**: C shared library (`libloomdoom.so`) loaded via `LD_PRELOAD` into Chocolate Doom. Intercepts `SDL_UpdateTexture`, `SDL_RenderPresent`, `SDL_PollEvent`, and `SDL_PeepEvents`.
* **`internal/doom/runner.go`**: Process supervisor that launches `chocolate-doom` under `SDL_VIDEODRIVER=dummy`, creates temporary override configuration (`aspect_ratio_correct 0`, `novert 0`), and manages graceful teardown.
* **`internal/doom/render.go`**: High-performance frame resampler and ANSI terminal renderer with half-block, quadrant, and sextant glyph modes, Bayer matrix dithering, and telemetry status bar.
* **`internal/doom/input.go`**: Raw terminal keyboard and SGR mouse event translator that converts terminal stdin into SDL2 keyboard and mouse motion/button events.
* **`internal/doom/shm.go`**: Reader for the atomic shared memory frame protocol.

The renderer's glyph mode (`Renderer.Mode`: half, quad, or six) and input protocol
(`Renderer.InputMode`: terminal, capture, or choco) are separate settings. Terminal mouse
tracking and pointer-shape behavior must branch on the input mode; conflating these fields
silently skips terminal-only setup while glyph rendering continues to work.

The rendered frame includes a compact HUD: **F12** cycles no HUD → simple HUD → full HUD → no HUD;
**Shift-F12** hides it immediately. **F11** switches between full-incremental, full, and incremental row rendering modes. The simple HUD reports grab state,
FPS and frame time, recent frame times, input rates, measurable event-to-terminal latency,
terminal size, and render/color modes. Its per-cell background samples the frame beneath it
and blends that dimmed color with the panel; tune the HUD look in `spec/doom.yaml`. In capture
mode, **F12** cycles the HUD while the grab surface has focus; **Shift-F12** hides it immediately;
**F11** switches across full-incremental, full, and incremental row rendering modes;
**Ctrl+G** releases the grab. `m` requests another grab.

LAT is sampled once after each frame has been written and flushed to the terminal. It uses the
latest input event timestamp available for that frame, so intermediate events are not represented;
the measured delay includes any time an event waits for Doom's next tic before its frame is rendered.
FRAME maps frame times against twice the target frame budget, so isolated long frames are capped
in the sparkline while the numeric maximum remains uncapped.

The full HUD adds the percentage of terminal rows changed since the preceding frame, the selected
row-update mode, and timings for input-to-framebuffer capture, framebuffer-to-Go sampling, Go frame
rendering, and terminal writes. Input-to-framebuffer timing uses the first frame captured after each
new input timestamp, so idle frames do not inflate it. The terminal cannot report when a physical
display has presented those bytes, so output timing ends when the write returns.

HUD hotkeys travel through an ordered UI-action queue in shared memory, separate from the SDL game
input ring. Keep both queue layouts synchronized across the Go host, capture helper, and preload
shim when changing the SHM ABI; the framebuffer and game-event ring offsets are fixed protocol
boundaries used by multiple processes.

---

## 2. Frame Interception & IPC Protocol

### Framebuffer SHM Protocol (`LOOM_DOOM_FRAME_SHM`)
* **Header Structure** (64 bytes):
  * `seq` (`uint64` atomic sequence counter: odd during write, even when stable).
  * `width`, `height`, `pitch`, `format` (`TARGET_W=320`, `TARGET_H=200`, little-endian RGBA).
  * `timestamp_ns` (`uint64` monotonic clock timestamp).
  * `src_width`, `src_height`, `win_width`, `win_height`, `capture_source`.
* **Pixel Buffer** (256,000 bytes): $320 \times 200 \times 4$ bytes RGBA.

Each non-`goom` `loom-doom` session creates its own mode-`0600` file `loom_doom_frame_*` in `/dev/shm` and passes its path via `LOOM_DOOM_FRAME_SHM` (issue 077). The session holds `flock(LOCK_EX|LOCK_NB)` on the file for its lifetime and unlinks it on normal exit and engine start failure. In `loomdoom_shim.c`, `LOOM_DOOM_FRAME_SHM` is validated (absolute path, `< 4096` bytes, no `/../`, opened with `O_NOFOLLOW`, verified `S_ISREG`); invalid values fail without falling back. The legacy path `/dev/shm/loom_doom_shm` is kept only as a fallback when `LOOM_DOOM_FRAME_SHM` is unset or empty.

For the embedded `goom` engine (whose external module hardcodes `/dev/shm/loom_doom_shm`), `loom-doom` uses the fixed path `/dev/shm/loom_doom_shm` serialized by an exclusive non-blocking `flock` on `/dev/shm/loom_doom_shm.lock` (mode `0600`, `O_NOFOLLOW|O_CLOEXEC`, never deleted). If the lock is busy it retries for up to 3 seconds before refusing to start. The lock's open file description is inherited by the `loom-doom engine` subprocess via `LOOM_DOOM_FRAME_LOCK_FD` (fd 4, marked close-on-exec inside `engine`) so even an orphaned engine blocks a second `goom` game until it exits. After acquiring the lock, `invalidateSHMSequence` clears the header on `/dev/shm/loom_doom_shm` (tolerating a missing file on a fresh machine). If upstream `goom` later honours `LOOM_DOOM_FRAME_SHM`, this lock can be removed.

Stale cleanup runs at session start and only removes `loom_doom_frame_*` files that are regular files, owned by the current euid, at least 10 seconds old, unlocked under `flock(LOCK_EX|LOCK_NB)`, and still matching the same inode/device. `loom_doom_input_*` is intentionally left alone because older binaries do not flock it, and `/dev/shm/loom_doom_shm` is never deleted.

### Orphan Prevention (`LOOM_DOOM_PARENT_FD`)
Both the engine subprocess (Chocolate Doom via `libloomdoom.so`, or `goom` via `cmd/loom-doom`) and the capture helper (`doom-capture`) receive the read end of a pipe in `LOOM_DOOM_PARENT_FD` (fd 3, via `cmd.ExtraFiles`). Only the parent `loom-doom` process holds the write end, so if `loom-doom` dies for any reason—including `SIGKILL`—the kernel closes the write end and the children see EOF and exit promptly. Pipe EOF is used instead of Linux `Pdeathsig` because `Pdeathsig` in Go is tied to the spawning OS thread rather than the parent process.

Startup hardening (issue 058): the shim keeps its shared-memory, input-queue, and parent-pipe descriptors at fd 3 or higher (`F_DUPFD_CLOEXEC`): if the engine starts with a closed stdout, the lowest free descriptor would otherwise be the framebuffer and the engine's startup banner would overwrite the header. The runner leaves Doom's stdout and stderr unset (discarded) so engine logs never reach the terminal view.

### Clear Mode (`--clear-mode`)
The default mode clears the screen and fills the background when the layout changes. `transparent` clears once at session start and then only redraws the game rows, so the terminal background shows through; on a terminal resize it clears again without painting a background (issue 059). Choices live in the spec (`runtime.clear_mode`).

### Native Texture Tap vs. Render Readback
* **Texture Tap (Source 0)**: Intercepts `SDL_UpdateTexture` when Doom writes its internal $320\times 200$ software surface. Captures the raw raster before any window or renderer scaling.
* **Aspect Ratio Preservation**: In dummy video mode, Chocolate Doom's `aspect_ratio_correct` is disabled (`aspect_ratio_correct 0`) so the game engine does not pillarbox 266px inside the 320px buffer.

### Native Menu Overlay (`LOOM_DOOM_MENU_OVERLAY`)
* With `--native-hud`, `loom-doom` sets `LOOM_DOOM_MENU_OVERLAY=3`. A `goom` that knows this value (and runs in FullView) stops baking menus, prompts, messages and finale text into the frame and exports them as data. Any other value, or an older `goom`, keeps the baked menus.
* The data follows the fixed overlay block: a version tag at overlay byte 472 and a 16-bit size at byte 474 (32 KiB maximum), then length-prefixed JSON, the logo and cursor RGBA patches, and three slot tiles on the load and save pages.
* `internal/doom/nativehud` draws it after `renderRows`. Each covered cell keeps one scene background color; there are no shadows on the live scene. Text is always drawn 1:1. Small terminals lose spacing and logo size first, then the page scrolls (`compact.go`).
* Fonts, positions and spacing live in `spec/doom-native-fonts.yaml`. `TestNativeMenuGoldens` guards every page; after viewing the images, update it with `LOOM_UPDATE_MENU_GOLDENS=1`.
* The producer is in the `goom` module, so a change to the value or layout needs a `goom` push and a `go.mod` bump. `make test` uses the pinned `goom` (`GOWORK=off`) and does not exercise an unpublished one.

### Input Ring Buffer (`LOOM_DOOM_INPUT_SHM`)
* Lock-free atomic ring buffer holding up to 256 `SDL_Event` structs (56 bytes each).
* Translates terminal stdin escape sequences into SDL scancodes with real key-up via the Kitty keyboard protocol where supported; otherwise each press is a bounded 75 ms tap. Legacy terminal reports cannot safely distinguish autorepeat from a separate press or indicate physical release. Use `--mode capture` for continuous held-key input.

---

## 3. Terminal Geometry & Scaling Mathematics

### Cell Aspect Ratio
Standard monospace terminal character cells have an approximate **$1:2$ width-to-height ratio** (width $\approx \frac{1}{2}$ height).

### Viewport Modes
1. **Scaled Mode (`scaled`, default)**:
   - Proportional box fit that maximizes the game image within terminal bounds while preserving the $1.6:1$ visual aspect ratio.
2. **Safe Mode (`safe`)**:
   - Snaps to discrete multiples matching terminal character grid proportions:
     - **$160\text{ cols} \times 50\text{ rows}$** ($160\times 100\text{px}$ in half, $320\times 100\text{px}$ in quad, $320\times 150\text{px}$ in six).
     - **$80\text{ cols} \times 25\text{ rows}$** ($80\times 50\text{px}$ in half, $160\times 50\text{px}$ in quad, $160\times 75\text{px}$ in six).
     - **$320\text{ cols} \times 100\text{ rows}$** ($320\times 200\text{px}$ in half, $640\times 200\text{px}$ in quad, $640\times 300\text{px}$ in six).
3. **FullWidth Mode (`fullwidth`)**:
   - Stretches across 100% of available terminal columns.

---

## 4. Render Glyphs & Palettes

| Mode | Subpixels / Cell | Subpixel Grid ($160\times 50\text{ cells}$) | Glyph Block |
| :--- | :--- | :--- | :--- |
| **Sextant (`six`, default)** | $2\times 3$ | $320\times 150\text{ px}$ | Unicode Block Sextants (`\u1FB00`–`\u1FB3B`) |
| **Quadrant (`quad`)** | $2\times 2$ | $320\times 100\text{ px}$ | Unicode Quadrants (`\u2596`–`\u259F`) |
| **Half-Block (`half`)** | $1\times 2$ | $160\times 100\text{ px}$ | Unicode Upper/Lower Half (`\u2580`, `\u2584`) |

### Color Modes & Palettes
* **`truecolor` (default)**: Full 24-bit RGB truecolor (`\x1b[38;2;R;G;Bm` / `\x1b[48;2;R;G;Bm`).
* **`gray256`**: 256-level linear grayscale luminance mapping.
* **`gray16`**: 16-shade quantized grayscale.
* **`mono`**: 1-bit monochrome with $4\times 4$ ordered Bayer matrix spatial dithering.

---

## 5. Interactive Hotkeys & Controls

| Key | Function | Scope |
| :--- | :--- | :--- |
| **`r` / `R`** | Cycle render glyph density (`six` $\rightarrow$ `half` $\rightarrow$ `quad` $\rightarrow$ `six`) | UI Overlay |
| **`v` / `V`** | Cycle scaling mode (`scaled` $\rightarrow$ `fullwidth` $\rightarrow$ `safe` $\rightarrow$ `scaled`) | UI Overlay |
| **`c` / `C`** | Cycle color palette (`truecolor` $\rightarrow$ `gray256` $\rightarrow$ `gray16` $\rightarrow$ `mono`) | UI Overlay |
| **`m` / `M`** | Toggle SGR mouse tracking capture | UI / Input |
| **`Ctrl+G` / `Esc`** | Release terminal mouse capture and clear held input | UI / Input |
| **`i` / `I`** | Toggle bottom telemetry status bar | UI Overlay |
| **`F12`** | Cycle no HUD → simple HUD → full HUD → no HUD | UI Overlay |
| **`Shift-F12`** | Hide HUD immediately | UI Overlay |
| **`F11`** | Cycle row update mode (full-incremental, full, incremental) | UI Overlay |
| **`F10` / `q` / `Q`** | Quit session cleanly. In terminal mode during active play only `F10` quits; `q`, `Ctrl+Q` and `Ctrl+C` work in menus and outside play | Engine / CLI |
| **`W` `A` `S` `D`** | Player movement (Forward / Strafe Left / Backward / Strafe Right) | Game Input |
| **`Space`** | Use / Open door | Game Input |
| **`Ctrl`** | Fire weapon | Game Input |
| **`1` – `7`** | Switch weapons (Fist/Chainsaw, Pistol, Shotgun, Chaingun, Rocket, Plasma, BFG) | Game Input |
| **Mouse Motion** | Turn left/right (scaled sensitivity) + walk forward/backward (`novert 0`) | Game Input |
| **Mouse Left / Right** | Fire weapon / Forward walk | Game Input |

Terminal mode requests focus reports while it owns the keyboard. While mouse motion is
released, it keeps button-only SGR tracking active; an eligible click grabs motion tracking
and its initiating press is consumed. Losing focus, or using `Ctrl+G` / `Esc`, releases held
keys and mouse buttons; focus return does not recapture automatically. The terminal input
protocol reports pointer positions and button events, but provides no pointer confinement,
visibility control, or reliable pointer-leave event. Terminal mode pushes the documented OSC 22
`default` pointer shape during a grab and pops it on release where supported; this requests the
normal pointer shape but does not hide the pointer. The documented shape list has no hidden value.
Hiding the desktop pointer and releasing on leave therefore require terminal-specific support and
live validation; terminal mode does not claim either behavior.

### Playing over SSH

Over SSH only terminals with the Kitty keyboard protocol are supported: use Alacritty, Kitty or
Foot.

#### With waypipe (recommended)

[waypipe](https://gitlab.freedesktop.org/mstoeckl/waypipe) forwards the game host's capture window
to the player's computer, so capture mode locks and hides the pointer there. Install the `waypipe`
package on both computers, then:

```sh
waypipe ssh -t user@host
loom-doom              # on the host, without --mode
```

`Ctrl+G` releases the mouse. waypipe needs a Wayland desktop on the player's computer, so this does
not cover macOS. The owner confirmed the mouse lock this way from a Linux laptop (see
[TestedTerminals](TestedTerminals.md)).

* **Default mode.** Without `--mode`, goom in an SSH session (`SSH_CONNECTION` or `SSH_TTY` set)
  uses capture mode if `WAYLAND_DISPLAY` is a display forwarded by waypipe, otherwise terminal
  mode. waypipe names that display `wayland-` plus ten random letters or digits; names such as
  `wayland-0`, for example exported by a shell profile, do not count. A display named with
  `waypipe --display`, and `waypipe --oneshot`, are not detected: pass `--mode capture`.
* **Fallback.** If the automatically chosen helper fails to start (within 3 seconds), the game
  continues in terminal mode and a status row says so. An explicit `--mode capture` still ends with
  the error.
* An explicit `--mode` always wins; local runs and `--engine chocolate` are unchanged.

#### Terminal mode (fallback)

Without a forwarded display the game uses terminal mode. With `--mode capture` and no forwarded
display, a status row warns that capture cannot see the player's mouse, because the window opens on
the game host. The status line mentions waypipe when there is room.

* **Unsupported terminal.** If the terminal has not confirmed the Kitty keyboard protocol
  (`CSI ? u`) five seconds after the query, a status row says it is not supported over SSH. The game
  goes on, and a late reply removes the row. Capture mode does not send the query.
* **tmux and screen.** Only the game process's environment is read. It describes how that shell was
  started, not which client is attached now: in tmux started locally and attached over SSH, expect
  capture mode, so pass `--mode terminal`. The reverse case may pick terminal mode for a local
  player, and an old pane may keep a stale display name. A multiplexer that does not answer
  `CSI ? u` would also cause the unsupported notice. None of this was tried.
* **Fire and use.** During active play left `Alt` fires as well as `Ctrl`, and `E` uses (doors,
  switches) as well as `Space`, so `Alt` no longer strafes with the arrows. `--space-shoots` makes
  `Space` fire instead. In Kitty-protocol terminals the right `Ctrl` and `Shift` work too, and
  `Alt` alone needs such a terminal. Menus and capture mode keep the engine's keys
  (`controls.terminal_play` in the spec).
* **Grab.** `m` or a click grabs; `m` or `Ctrl+G` toggles; `Esc` and focus loss release. The status
  row shows the hint.
* **Alacritty** has no SGR-Pixels mode 1016 (its vte parser lists only modes 1000 to 1007), so its
  motion stays in whole cells.
* **Finer motion.** Terminal mode asks whether the terminal knows SGR-Pixels mouse reports (DECRQM
  `CSI ? 1016 $ p`). Only a reply `CSI ? 1016 ; Ps $ y` with `Ps` 1 (set) or 2 (reset) enables
  them; startup does not wait. The cell pixel size comes from the terminal size ioctl, which SSH
  fills from the client's `pty-req` and `window-change` messages. Without a reply or a pixel size,
  motion stays in cells. Motion is divided by the cell size, keeping fractions, so crossing the
  window turns about as far as in cell mode. Only the reply to the latest grab's query switches to
  pixel reports, so a stale reply after a quick release and regrab cannot mis-scale in-flight cell
  coordinates. The mode is reset on release and on exit.
* **Edge turning.** While grabbed, moving the pointer into the two outermost columns on the left or
  right keeps turning that way until it moves back, the grab ends, focus is lost or the window is
  resized. It also stops while a menu is open or no game is being played (from `GameStats`) and when
  paused with the Pause key (`CSI 57362 u`, as `GameStats` does not report pause), and resumes when
  play resumes if the pointer still rests at the edge. A pointer already resting there does nothing
  until it moves outwards. Terminals stop
  reporting once the pointer leaves the window, so turning continues after it leaves through a side:
  move back in or press `m`. Set `controls.mouse.edge_turn` (`enabled`, `columns`, `rate` in mouse
  units per second) in `spec/doom.yaml` and rebuild.
* **Quit.** Before restoring the shell's input mode, the game turns the keyboard protocol off and
  discards pending reports, up to the reply to `CSI c` or for 500 ms.
* **Limits.** In terminal mode the remote side cannot lock, re-center or hide the player's
  pointer.
* **Possible helper (not built).** Where waypipe cannot be used, for example on macOS, a small
  program on the player's own computer could lock and hide the pointer there and send relative motion, buttons and key-up events to the remote game, for
  example over a forwarded Unix socket (`ssh -R`) feeding the input ring. It would need a
  versioned protocol, access control on the socket, and release of held input on disconnect.

Sources: waypipe's
[README](https://gitlab.freedesktop.org/mstoeckl/waypipe/-/blob/master/README.md), manual
(`waypipe.scd`) and [main.rs](https://gitlab.freedesktop.org/mstoeckl/waypipe/-/blob/master/src/main.rs)
(display name, `get_rand_tag`), read at commit `9a8cb2d`;
[xterm control sequences](https://invisible-island.net/xterm/ctlseqs/ctlseqs.html)
(DECRQM, DECRPM reply values, SGR-Pixels 1016);
[foot-ctlseqs(7)](https://codeberg.org/dnkl/foot/src/branch/master/doc/foot-ctlseqs.7.scd) and
foot's [csi.c](https://codeberg.org/dnkl/foot/src/branch/master/csi.c) (1016 set, reset and query);
[kitty protocol extensions](https://sw.kovidgoyal.net/kitty/misc-protocol/) (leave events) and
kitty's [screen.c](https://github.com/kovidgoyal/kitty/blob/master/kitty/screen.c) and
[mouse.c](https://github.com/kovidgoyal/kitty/blob/master/kitty/mouse.c) (1016 query and
reports); [RFC 4254](https://www.rfc-editor.org/rfc/rfc4254.txt) §6.2 and §6.7 (pixel sizes).

In foot and kitty, 1016 replaces the 1006 report format rather than adding to it, so it is
enabled after 1006, and 1006 is restored after disabling it. Kitty's pointer-leave report (button
bit 256) is ignored. None of this was checked in a live terminal or through tmux.

---

## 6. Capture Mode (`--mode capture`)

For the terminal-versus-grabber binding model and the reasoning behind it, see `docs/TerminalFpsDesign.md`.

`loom-doom --mode capture` replaces the terminal SGR/keyboard translator with an OS input capture
surface (`doom-capture`) that captures raw keyboard and mouse events. It uses SDL3's transparent,
borderless windowed-fullscreen surface positioned and sized to display bounds when `libSDL3.so.0`
is available; otherwise it falls back to a small visible borderless SDL2 window. Untinted SDL3
pixels are transparent black; `LOOM_DOOM_CAPTURE_TINT=1` enables a faint premultiplied magenta tint.

Benefits over terminal mode:

- True `SDL_KEYUP` events in every terminal (terminal mode has them only with the Kitty keyboard protocol: Kitty, Foot, Alacritty)
- Sub-pixel `SDL_MOUSEMOTION` xrel/yrel deltas
- OS cursor hidden at compositor level (Wayland `zwp_pointer_constraints` or X11 `XGrabPointer`)
- No `root` or `/dev/input` group membership required

### Additional Hotkeys in Capture Mode

| Key | Function |
| :--- | :--- |
| SDL2 `Esc` / `M` | Toggle grab — cursor visible while released |
| `F12` | Cycle no HUD → simple HUD → full HUD → no HUD; consumed by grabber |
| `Shift-F12` | Hide HUD immediately; consumed by grabber |
| `F11` | Cycle row update mode (full-incremental, full, incremental); consumed by grabber |
| `Shift-F11` | Cycle render glyph density (`six` → `half` → `quad`), the grabber's equivalent of terminal `r`; consumed by grabber |
| `Ctrl+G` | Release grab; consumed; harmless when already released |
| SDL2 `F10` / `Ctrl-Q` | Quit capture helper → session ends |

In SDL3 capture mode, losing window focus releases the grab and hides the surface; `Ctrl+G` does
the same while consuming both key events (plain `g` still reaches Doom). The grabber consumes
`F12`, `Shift-F12`, `F11`, and `Shift-F11` and sends their actions to the terminal renderer without forwarding
them to Doom. Press `m` in the terminal to request another grab. `Ctrl+Q`
or `F10` in the grabber quits the whole Doom session. The `--debug` info bar reports the selected SDL backend and
lists these controls. Wayland requires the pointer to stay over the surface for relative pointer
lock; its fullscreen state and SDL2 surfaces did not composite alpha correctly. The shared input
header uses byte 20 for the atomic regrab request, bytes 24–59 for the 36-byte last-error field,
and byte 60 for the monotonic input timestamp. Status bits 8–30 count HUD actions. The appended
64-byte UI action ring preserves ordered F12, Shift-F12, F11, and Shift-F11 actions for the Go renderer.

For full architecture, ABI, C helper internals, and Wayland/X11 notes see
**[`docs/InputCapture.md`](InputCapture.md)**.

Pass `--debug` to show the info bar from startup. In capture mode, the bar adds a
diagnostics row with helper process state, grab/focus/relative-mouse state, key and
mouse events written to the input ring, and the most recent helper error. A helper
startup failure remains visible in the bar so the rest of the session can be inspected.

## 7. IWADs and Game-State Limits

### IWAD files (047)
Known IWADs live in `spec/doom.yaml` (`iwads`: name, file, SHA-1, size, URL, gzip). `--wad <name>` searches
`$DOOMWADDIR`, `~/.local/share/games/doom`, `/usr/share/games/doom`, `/usr/share/doom` and passes `-iwad`
explicitly. A value containing `/` or ending in `.wad` is a path.

Without `--wad` (or `-iwad` on the `engine` subcommand), `loom-doom` searches those same directories for
`doom2.wad`, `doom.wad`, `doom1.wad` (lower case then upper case, matching goom), then `freedoom1.wad` and
`freedoom2.wad`, and passes the first hit via `-iwad`. If none is found there, the engine starts without
`-iwad` so its own search (`data`, current directory, Chocolate Doom's own paths) still works; when `goom`
finds none either, it fails with a message naming `loom-doom setup`. Chocolate Doom prints its own error.
`wad list` shows only the known entries from `spec/doom.yaml`.

Pitfalls:
- wad-archive.com "download" links return an HTML ad page, not the file. The real file is the archive.org mirror
  (`.../DATA/<2 hex>.zip/<sha1 path>.wad.gz`, gzip); verify by SHA-1 (doom1 shareware v1.9:
  `5b2e249b9c5133ec987b3ea77596381dc0d6bc1d`, 4196020 bytes).
- Freedoom comes from the Fedora `freedoom` packages and has no fetch metadata; `wad fetch freedoom1` errors.

The container install flow uses `loom-doom wad fetch doom1` to populate its user data
directory during image build; see [ContainerInstall.md](ContainerInstall.md) for the engine
runtime requirements and the tested frame-capture setup.

### Reading game state (041)
The Fedora `chocolate-doom` binary is stripped and exports no data symbols, so the LD_PRELOAD shim cannot read
`gamestate`, `menuactive` or `players[]` by name. Game state and HUD values need either an own Doom build with a
hook or recognition from the 320x200 frame (status bar at y 168-199); 041 compares both.

### Rendering cost (040)
At 194x67 sextant a frame takes ~90 ms to render in Go (037 benchmark), which caps play at ~11-14 FPS on large
terminals regardless of the HUD; 040 tracks the speed-up.

`--fps` sets both the engine clock rate and terminal render target (default 35, maximum 240). Chocolate Doom
normally advances at 35 simulation tics per second; increasing this value scales its SDL clock, so gameplay
simulation also runs faster. The renderer remains limited by terminal write and frame conversion costs.
