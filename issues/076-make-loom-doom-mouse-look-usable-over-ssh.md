# 076 — Make loom-doom mouse look usable over SSH

**Status**: In Progress — waypipe mouse lock confirmed by the owner; terminal-mode fallback needs checks over SSH
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Feature
**Related**: [066](066-smarter-mouse-grab-and-release-in-loom-doom-terminal-mode.md), [035](035-add-hardware-input-capture-mode-loom-doom-mode-capture-for-fine-grained-mouse-and-raw-key-events.md), [LoomDoom](../docs/LoomDoom.md), `internal/doom/mouse.go`, `internal/doom/input.go`, `cmd/loom-doom/main.go`

---

## 1. Problem & Motivation
Over SSH, goom defaulted to capture mode, whose helper window opens on the game host and never sees
the player's mouse. Terminal mode reports whole cells only, and turning stops at the window edge.

## 2. Technical Specification / Findings
- waypipe is the recommended way: it forwards the capture window, which locks the pointer. Without
  `--mode`, goom over SSH uses capture if `WAYLAND_DISPLAY` has waypipe's random name, otherwise
  terminal mode. Automatic capture falls back to terminal mode if the helper cannot start.
- Warn when capture is asked for explicitly without a forwarded display.
- Over SSH only Kitty keyboard protocol terminals are supported (owner decision); a terminal that
  does not confirm it gets a notice after five seconds.
- waypipe needs a Wayland desktop on the player's computer, so macOS is not covered.
- Alacritty has no mode 1016 and stays with whole cells (accepted by the owner).
- SGR pixel reports (1016) only after the latest grab's DECRQM reply, with cells as the fallback.
- Turning at the side edges, tuned by `controls.mouse.edge_turn` in the spec; stops in menus, when
  not playing (`GameStats`), and when paused with the Kitty Pause key (`CSI 57362 u`).
- Terminal mode cannot lock or hide the pointer from the remote side. A helper on the player's
  computer could; it is sketched in [LoomDoom](../docs/LoomDoom.md) and not built.

## 3. Implementation & Verification Plan
Implemented with unit tests. Owner check of 2026-12-28: mouse lock works with
`waypipe ssh -t user@host` from a Linux Wayland laptop and `loom-doom` without `--mode`; keyboard
works in Alacritty over SSH.

Still to check over SSH:
- With waypipe, the current build still starts capture mode and `Ctrl+G` releases.
- Without waypipe, `loom-doom` starts terminal mode; `--mode capture` shows the warning row.
- Alacritty, Kitty and Foot show no unsupported notice; another terminal shows it.
- `m`, click and `Ctrl+G` grab and regrab; the status hint is readable.
- Kitty and Foot: slow motion turns smoothly; a full sweep turns about as far as with cell reports.
- Edge turning starts, stops and feels right; release and focus loss stop it.
- After quitting, the shell receives no mouse reports.
- Try tmux, including a session started locally and attached over SSH.
