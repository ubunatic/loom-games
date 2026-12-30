# 080 — loom-doom terminal mode leaks Kitty key releases into the shell on quit

**Status**: In Progress — fixed; needs an owner check in Alacritty
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**: [076](076-make-loom-doom-mouse-look-usable-over-ssh.md), `internal/doom/session.go`, `internal/doom/input.go`

---

## 1. Problem & Motivation
Owner report of 2026-12-30, plain Alacritty, terminal mode: playing with WASD, Space and Ctrl ended
the game, and `^[[99;5:3u^[[100;5:3u` (releases of Ctrl+C and Ctrl+D) reached the shell.

## 2. Technical Specification / Findings
- `99;5` is Ctrl+C, a quit binding. Ctrl is also fire, so pressing `c` while shooting quits.
- Cooked input was restored before the Kitty keyboard protocol was popped, so late release
  reports were echoed and read by the shell.

## 3. Implementation & Verification Plan
- While stdin is still raw: pop the protocol, send a device attributes query (`CSI c`) and discard
  input until its reply, or for at most 500 ms.
- Covered by `TestSessionQuitDrainsLateKeyReleases`.
- Owner check: quit while holding keys in Alacritty; the shell stays clean.
- Owner decision of 2026-12-30: quit keys work in menus, not in play. In terminal mode during
  active play only F10 quits (`controls.actions.quit_in_game`). Covered by
  `TestQuitKeysHeldBackInPlay`.
- Owner check: in play `q` and Ctrl+C do nothing; Esc then `q` quits.
