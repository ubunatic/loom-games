# 066 — Smarter mouse grab and release in loom-doom terminal mode

**Status**: In Progress — awaiting owner live checks in Kitty, Foot and Alacritty
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [065](065-verify-and-document-key-up-handling-across-terminals-kitty-keyboard-protocol-and-fallback.md) (key-up in Kitty, Foot, Alacritty), [035](035-add-hardware-input-capture-mode-loom-doom-mode-capture-for-fine-grained-mouse-and-raw-key-events.md), [060](060-improve-grab-bindings-for-loom-doom-mode-capture.md) (capture-mode grab), [LoomDoom](../docs/LoomDoom.md), `internal/doom/render.go` (mouse tracking), `internal/doom/input.go`

---

## 1. Goal

/goal In `--mode terminal` on Kitty, Foot and Alacritty (the terminals with real key-up, issue
065), mouse steering is grabbed and released as smoothly as in capture mode: the mouse is taken when
the player starts playing and given back when they leave, the pointer is hidden while grabbed, without stray clicks, stuck turning or a
lost terminal; or stop and report when blocked on a terminal limit or an owner decision on bindings.

## 2. Problem

Owner, 2026-10-05: with real key-up working in Kitty, Foot and Alacritty, terminal mode is close to
playable without the SDL capture helper, but it "still needs smarter mouse grab/release".

Today terminal mode only toggles SGR mouse tracking with `m` (`render.go`: `?1000h ?1003h ?1006h`).
The terminal reports absolute cell positions; the desktop pointer stays visible and can leave the
window. Capture mode (035, 060) solves grab and release with an SDL surface, which terminal mode
does not have.

## 3. Open Questions / Ideas (verify before building)

- Grab and release triggers: click to grab, a release key (as `Ctrl+G` in capture mode), release on
  focus loss via focus events (`?1004h`), release when the pointer leaves the window.
- Finer motion: SGR pixel mode (`?1016h`) where supported; which of the three terminals support it
  is unverified.
- Turning at the window edge: the terminal pointer cannot be re-centred, so edge behaviour needs a
  rule (e.g. keep turning while at the edge).
- Held keys and buttons are released when the grab ends, as capture mode does on focus loss.
- **Hide the mouse pointer while grabbed** (owner, 2026-10-05) and show it again on release.
  Options to probe, all unverified: OSC 22 pointer shape (Kitty and Foot support it; whether a
  hidden/`none` shape is accepted is unknown), and the terminals' own hide-while-typing settings
  (Kitty `mouse_hide_wait`, Foot `hide-when-typing`, Alacritty `mouse.hide_when_typing`) as a
  documented fallback.

## 4. Verification

- Unit tests for the grab state machine (grab, release on key, focus loss and leave; held input
  cleared on release).
- Live check by the owner in Kitty, Foot and Alacritty; record results in
  [TestedTerminals](../docs/TestedTerminals.md).

## 5. Implementation Progress (2026-10-06)

- Terminal mode now requests focus reports. Focus loss and the configured `Ctrl+G` / `Esc`
  release keys clear held key and mouse-button events and disable mouse motion tracking; focus
  return does not recapture automatically. A unit test covers cleanup on focus loss.
- While motion is released, terminal mode retains button-only SGR tracking. An eligible
  left/right click enables motion tracking and consumes its initiating press; wheel, motion,
  and unsupported buttons do not initiate a grab.
- Pointer hiding and automatic release on leave remain unsupported: the terminal input protocol
  has no pointer-hide/confinement control or reliable pointer-leave event. Live owner checks in
  Kitty, Foot and Alacritty remain open.
