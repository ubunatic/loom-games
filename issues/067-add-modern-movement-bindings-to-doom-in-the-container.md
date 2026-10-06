# 067 — Add modern movement bindings to Doom in the container

**Status**: Closed — Superseded by container scope; interactive movement bindings are not a container goal
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [LoomDoom.md](../docs/LoomDoom.md), [035](035-add-hardware-input-capture-mode-loom-doom-mode-capture-for-fine-grained-mouse-and-raw-key-events.md), [065](065-verify-and-document-key-up-handling-across-terminals-kitty-keyboard-protocol-and-fallback.md)

---

## 1. Problem & Motivation
The container game starts, but Doom's default movement keys are arrow keys. The documented
WASD controls are not bound in the packaged game configuration, so keyboard movement is
not usable out of the box.

## 2. Technical Specification / Findings
The container launches Chocolate Doom through Loom Doom. Loom Doom translates terminal
keypresses to SDL events, but the game still applies its own configured key bindings.
The container currently fetches the `doom1` IWAD into `/root/.local/share/games/doom`.

## 3. Implementation & Verification Plan
/goal Configure and verify modern movement bindings for Doom in the container so WASD
works in terminal mode, or stop and report if Chocolate Doom cannot be configured from
the container setup.

Verify movement, use, and fire controls in the running game and update the container and
control documentation to match the tested bindings.
