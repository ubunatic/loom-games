# 081 — loom-doom terminal mode: comfortable fire and use keys

**Status**: In Progress — implemented; needs an owner play check
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**: [080](080-loom-doom-terminal-mode-leaks-kitty-key-releases-into-the-shell-on-quit.md), `internal/doom/input.go`, `spec/doom.yaml`

---

## 1. Problem & Motivation
Owner report of 2026-12-30: with WASD, firing with Ctrl needs the pinky of the moving hand.

## 2. Technical Specification / Findings
- First owner decision: `Space` fires and `E` uses, in terminal mode during active play.
- Ctrl still fires. Menus and capture mode are unchanged. Keys are in `controls.terminal_play`.
- Added on owner request: left Alt fires too, right Ctrl and Shift are mapped, and
  `--space-shoots` makes Space fire.
- Owner decision, replacing the first one: Space keeps using by default, so that Doom players are
  not surprised (`space_shoots: false`).

## 3. Implementation & Verification Plan
Keys are remapped in the input translator; covered by `TestTerminalPlayKeys`.
Owner check: in Alacritty, fire while walking, open a door with `E`, use the menus.
