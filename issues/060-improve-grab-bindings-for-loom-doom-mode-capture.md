# 060 — Improve grab bindings for loom-doom --mode capture

**Status**: Closed — bindings implemented and unit-tested; live grab not verified
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [037](037-add-grabber-hud-overlay-to-loom-doom-toggled-with-f12-release-moves-to-ctrl-g.md), [036](036-add-debug-flag-to-loom-doom-with-capture-diagnostics-line-in-info-bar-to-debug-non-working-mode-capture.md)

---

## 1. Problem & Motivation
Entering and leaving the mouse/keyboard grab in `--mode capture` is awkward: the terminal can only regrab with `m`, and the SDL3 grabber releases only on Ctrl+G. The requested bindings:

- Grabber: keep Ctrl+G to exit grab; Esc also exits grab.
- Terminal: Ctrl+G toggles grab; a mouse click enters grab; Enter enters grab.

## 2. Technical Specification / Findings
Current behavior is in `docs/InputCapture.md` (key table, ~lines 150-180): SDL3 Ctrl+G or focus loss releases, terminal `m` sets the SHM regrab request, SDL2 uses Esc/M as a toggle. Open points to settle while implementing: whether `m` stays as an alias, whether Esc in the grabber is forwarded to Doom (it should not be, as with Ctrl+G), and how a terminal click is told apart from mouse events already forwarded in other modes. Update `docs/InputCapture.md` with the final bindings.

## 3. Implementation & Verification Plan
**Goal**: Implement the bindings above for SDL3 (and SDL2 where feasible) with tests and doc updates, then verify; or stop and report when blocked on a user decision or denied permission.
