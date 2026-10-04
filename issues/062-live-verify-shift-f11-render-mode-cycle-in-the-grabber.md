# 062 — Live-verify Shift-F11 render mode cycle in the grabber

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Test
**Related**: 061

---

## 1. Problem & Motivation
Terminal `r` never reaches the capture surface, so commit 74f93c3 binds `Shift-F11` in the grabber to cycle the glyph render mode (`six` -> `half` -> `quad`). Unit tests and source checks pass, but no one has pressed the key on a real display yet.

## 2. Technical Specification / Findings
- C helper sends UI action 4 (`UI_ACTION_RENDER_MODE_CYCLE`) for Shift+F11, in both the SDL3 and SDL2 paths; plain F11 still cycles row update mode.
- Go side handles it in `handleUIAction` when spec action `capture_render_mode_cycle` is bound to `Shift-F11`.
- Terminal `r`/`R` is unchanged.

## 3. Implementation & Verification Plan
Run `loom-doom --mode capture` on X11 and Wayland. Press Shift-F11 three times and confirm the mode changes and wraps, that F11 alone still changes only the row update mode, and that the key never reaches Doom. Then close this ticket.
