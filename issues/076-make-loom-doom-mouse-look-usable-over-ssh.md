# 076 — Make loom-doom mouse look usable over SSH

**Status**: In Progress — implemented and unit tested; needs owner checks in real terminals over SSH
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Feature
**Related**: [066](066-smarter-mouse-grab-and-release-in-loom-doom-terminal-mode.md), [035](035-add-hardware-input-capture-mode-loom-doom-mode-capture-for-fine-grained-mouse-and-raw-key-events.md), [LoomDoom](../docs/LoomDoom.md), `internal/doom/mouse.go`, `internal/doom/input.go`, `cmd/loom-doom/main.go`

---

## 1. Problem & Motivation
Over SSH, goom defaulted to capture mode, whose helper window opens on the game host and never sees
the player's mouse. Terminal mode reports whole cells only, and turning stops at the window edge.

## 2. Technical Specification / Findings
- Default to terminal mode in an SSH session; warn when capture is asked for explicitly.
- SGR pixel reports (1016) only after a DECRQM reply, with cells as the fallback.
- Turning at the side edges, tuned by `controls.mouse.edge_turn` in the spec.
- Pointer lock and hiding are not possible from the remote side. A helper on the player's computer
  could provide them; it is sketched in [LoomDoom](../docs/LoomDoom.md) and not built.

## 3. Implementation & Verification Plan
Implemented with unit tests. Owner checks over SSH, in Foot and Kitty:
- `loom-doom` without `--mode` starts terminal mode; `--mode capture` shows the warning row.
- `m`, click and `Ctrl+G` grab and regrab; the status hint is readable.
- Slow motion turns smoothly; a full sweep turns about as far as with cell reports.
- Edge turning starts, stops and feels right; release and focus loss stop it.
- After quitting, the shell receives no mouse reports.
- Try tmux, including a session started locally and attached over SSH.
