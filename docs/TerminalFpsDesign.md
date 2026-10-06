# Terminal FPS Design

How to build a first-person shooter that is rendered in a terminal but plays like a native game. The design is what `loom-doom --mode capture` does today. See `docs/LoomDoom.md` for the framebuffer protocol and `docs/InputCapture.md` for the grab helper internals.

## 1. The Problem

A terminal is a good display (text, color, any size, runs over SSH-less local sessions) and a poor input device for an FPS:

- No key-up events: a held key is one press followed by autorepeat, so movement stutters.
- No relative mouse motion: a terminal reports cell positions, and the pointer leaves the window.
- No pointer lock, no cursor hiding, and the terminal swallows chords such as `Ctrl+W`.

Rendering and input therefore have to be split across two surfaces that share one game.

## 2. Architecture: Two Surfaces, One Game

- **Terminal (display and home base):** shows the frame, HUD and info line. It owns the keyboard whenever the player is not grabbed.
- **Grabber (input):** a borderless, transparent, screen-sized window opened by a small helper. It owns the keyboard and mouse while the player is grabbed, so it sees true key-up events and relative mouse motion, and can lock the pointer.
- **Game engine:** runs headless (dummy video driver) and writes each frame into shared memory. It never sees the terminal.
- **Rings in shared memory:** the grabber, and the terminal key translator, push SDL-style events into one input ring that the engine's shim reads.

```mermaid
flowchart LR
    Engine[Game engine, headless] -->|frames| SHM[(Shared memory)]
    SHM --> Renderer[Terminal renderer]
    Renderer --> Terminal[Terminal]
    Terminal -->|keys, clicks| Translator[Terminal key translator]
    Grabber[Grab helper window] -->|keys, mouse| Ring[(Input ring)]
    Translator -->|events, grab request| Ring
    Ring --> Engine
```

The player is always in one of two states: **released** (the terminal has focus) or **grabbed** (the helper has focus). Everything below is about moving between them with no friction.

## 3. Input Principles

These are the rules that make the experience feel native. A new terminal FPS should keep them.

- **One input, one action.** Do not make the player press a "switch mode" key before playing. Any key they would press anyway to play should start playing.
- **Never lose the key that grabs.** The key that triggers a grab is delivered to the game first, then the grab follows. `W` both walks and grabs.
- **Leaving is also a game action.** `Esc` reaches the game first, so its menu opens, then the grab is released. A pure release key exists too.
- **Bind what people already press.** Click means "interact here", `Enter` means "start", movement keys mean "move".
- **Keep the old binding as an alias** when adding new ones, so existing muscle memory still works.

## 4. Binding Table

Released (focus in the terminal):

| Input | Effect |
| :--- | :--- |
| `W` `A` `S` `D`, arrow keys | Sent to the game, then grab |
| `Esc` | Sent to the game, then grab |
| `Enter`, `Ctrl+G`, `m`, mouse click | Grab |
| `q`, `Ctrl+Q`, `F10` | Quit |

Grabbed (focus in the helper):

| Input | Effect |
| :--- | :--- |
| `Esc` | Sent to the game, then release |
| `Ctrl+G` | Release only; not sent to the game |
| `Ctrl+Q`, `F10` | Quit |
| `F11`, `F12`, `Shift-F12` | UI actions (row update mode, HUD); never sent to the game |
| Focus lost | Release |

Bindings live in the YAML spec (`controls.actions`), not in code; see `docs/Spec.md`.

## 5. Mechanisms

- **Grab request:** the terminal side sets one request word in the shared input header; the helper clears it and shows, sizes and raises its window, then enables relative mouse mode. See `docs/InputCapture.md` for the header layout.
- **Pass-through before the state change:** the terminal emits a key-down to the input ring, then sets the grab request. The helper's release path emits key-ups for every held key, so the game sees a complete press and release even though focus changes in the same moment.
- **Terminal keys are taps unless the terminal speaks the Kitty keyboard protocol:** loom-doom requests press/repeat/release reports (`CSI >11u`, `session.go`); Kitty, Foot and Alacritty deliver real key-up. Other tested terminals (Tilix, Ptyxis, xfce4-terminal, CRT) report presses only. Each legacy press becomes a bounded 75 ms tap; repeat reports are forwarded without extending that deadline because legacy input cannot safely distinguish autorepeat from a separate press. This cannot provide continuous movement; use `--mode capture` for real key-up (issue 065).
- **Lone `Esc` detection:** a lone `Esc` byte is told apart from an escape sequence by a short wait (about 100 ms), so the grab after `Esc` comes that much later.
- **Click detection:** while released, the renderer enables terminal click reporting (no motion tracking). Only a button press counts; release, motion and wheel reports are ignored. Reporting is turned off again on exit.
- **Escape sequences:** arrows arrive as `CSI A..D` or `SS3 A..D`, with optional modifier parameters, and map to the arrow scancodes.
- **Release-time key hygiene:** every release flushes held keys, so the game never keeps a key stuck down.

## 6. Pitfalls

- **Silent drops.** The terminal key translator originally ignored every mode except `terminal`, so capture mode dropped terminal keys without an error. Cover each input path with a test that checks the emitted scancode.
- **Wayland pointer lock** only engages while the pointer is over the grab surface, so the window must cover the display while grabbed.
- **Transparency:** composite correctly only with premultiplied color, and not in fullscreen state on GNOME. See `docs/InputCapture.md`.
- **Stale terminal content:** with a transparent clear mode, clear the screen on terminal resize without painting a background.
- **Engine output must not reach the frame buffer.** A closed standard stream let the shim's shared-memory descriptor take fd 1 and engine logs overwrote the frame header. Keep shim descriptors at fd 3 or higher, discard engine output, and wipe the header at startup.

## 7. Checklist for a New Terminal FPS

- Run the engine headless and publish frames through shared memory with a sequence counter and a fixed header.
- Provide a grab helper with a transparent screen-sized window, relative mouse mode, and true key events.
- Implement the two states and the binding table above; every grabbing key also acts.
- Make leave and enter symmetrical: both deliver the key to the game, then change state.
- Treat terminal input as taps and say so in the docs.
- Put bindings in the spec, show them in the HUD, and test every path.
- Verify live on both Wayland and X11 before calling it done; unit tests do not cover focus and pointer lock.

## 8. Open Points

- The first grabbing key is a short tap, not a held key; there is no handoff of a held key from terminal to helper.
- The grab after `Esc` is delayed by the lone-`Esc` wait.
- The SDL2 fallback keeps its older bindings (`Esc` and `M` toggle).
- Live verification of the bindings on a real display is still outstanding.
