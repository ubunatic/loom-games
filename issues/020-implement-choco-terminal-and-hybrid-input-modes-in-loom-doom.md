# 020 — Implement choco, terminal, and hybrid input modes in loom-doom

**Status**: Closed — Implemented SDL_PollEvent injection and terminal keyboard/mouse event translation for choco, terminal, and hybrid modes
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature
**Related**: 018, 019

---

## 1. Problem & Motivation
Doom requires responsive keyboard and mouse controls. While native desktop windows provide hardware keyup/keydown events, running desktop-free in a terminal or over SSH requires terminal-based input translation. A multi-mode architecture gives players the choice between native precision, pure terminal execution, and hybrid setups.

## 2. Technical Specification / Findings
Implement three operational input modes:
- **`choco` mode**: Stock Chocolate Doom window handles all keyboard and mouse inputs natively. Terminal acts as live output display.
- **`terminal` mode**: Headless execution (`SDL_VIDEODRIVER=dummy`). Reads terminal stdin (supporting Kitty keyboard protocol for keyup/keydown when available, or timer-based press-release simulation) and SGR mouse tracking, relaying events to the SDL2 event queue via the shim's IPC.
- **`hybrid` mode**: Keyboard inputs captured by Choco window; mouse tracking handled via terminal.

## 3. Implementation & Verification Plan
/goal Implement and verify choco, terminal, and hybrid input modes in loom-doom and the SDL2 shim.

- Add input queue IPC to `libloomdoom.so` intercepting `SDL_PollEvent` / `SDL_PeepEvents`.
- Implement terminal input reader in `internal/doom/input.go`.
- Connect Cobra CLI `--mode` flag to configure process environment and input routing.
- Verify controls across all three modes.
