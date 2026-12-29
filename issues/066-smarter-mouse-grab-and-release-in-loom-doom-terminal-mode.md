# 066 — Smarter mouse grab and release in loom-doom terminal mode

**Status**: In Progress — grab and SSH mouse fixes need owner recheck in Kitty, Foot and Alacritty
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
- **Request the normal pointer shape while grabbed** and restore the prior shape on release.
  Terminal mode uses OSC 22 push/pop with the documented `default` shape where supported.
  The documented shape list has no hidden/`none` cursor, so pointer visibility remains
  unresolved; do not send an unsupported shape value. Kitty's
  `mouse_hide_wait`, Foot's `hide-when-typing`, and Alacritty's `mouse.hide_when_typing` are
  terminal settings for typing behavior, not verified mouse-only grab controls.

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
- Owner live checks on 2026-10-06 (terminal versions unavailable): Foot and Kitty both failed
  click-to-grab; `m` successfully grabbed; `Ctrl+G` released but a second press did not regrab;
  the pointer remained visible. Alacritty mouse behavior remains unchecked. See
  [TestedTerminals](../docs/TestedTerminals.md).
- The live findings traced to renderer conditions comparing input mode against the glyph-mode
  field. Keep glyph mode and input mode separate; make `Ctrl+G` toggle while `Esc` and focus loss
  remain release-only.
- Terminal mouse grabs now push the documented OSC 22 `default` shape and pop it on release,
  focus loss, and renderer shutdown. This requests the normal pointer shape but does not hide it; the
  documented shape list has no hidden value. The owner should retest the requested pointer shape
  and visibility in Kitty, Foot, and Alacritty.
- Remaining owner checks after this fix: repeat click-to-grab, `m` on/off, and two-way `Ctrl+G`
  toggling in Foot, Kitty and Alacritty; confirm the initiating click is consumed, focus loss
  releases held input, retest the OSC 22 default pointer shape, and record pointer visibility. No
  pointer-hide escape is sent because the documented shape list has no hidden shape.
- See the [Terminal Input Sprint study](../docs/studies/2026-10-06-terminal-input-sprint.md)
  for the root causes, architecture changes, and workflow learnings.

## 6. SSH follow-up (2026-12-28, [076](076-make-loom-doom-mouse-look-usable-over-ssh.md))

- The owner's `m` / click / second `Ctrl+G` findings: end-to-end tests that feed terminal bytes
  through the input reader and renderer state pass for legacy and Kitty encodings on the code
  before this change (the earlier renderer fix). Live recheck in Foot and Kitty is still open.
- From section 3: SGR pixel reports (1016, after a DECRQM reply) and turning at the side edges are
  implemented; see [LoomDoom](../docs/LoomDoom.md), "Playing over SSH". The released status row now
  shows how to grab.
- Pointer hiding and lock remain impossible from the terminal side.
