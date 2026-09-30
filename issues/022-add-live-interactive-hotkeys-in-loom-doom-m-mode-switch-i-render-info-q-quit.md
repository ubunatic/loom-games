# 022 — Add live interactive hotkeys in loom-doom (m mode switch, i render info, q quit)

**Status**: Closed — Implemented live interactive hotkeys (m for mode cycling, i for render info, q for instant quit) with unit tests
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature
**Related**: 019, 020

---

## 1. Problem & Motivation
When playing or inspecting `loom-doom` in the terminal, players need instant interactive control over the display without restarting the CLI:
- Switching rendering modes dynamically to test visual clarity across half-block, quad, and sextant modes.
- Viewing live performance metrics (measured FPS, active render mode, grid dimensions, buffer latency).
- Quickly and safely quitting the game session instantly with a single keypress.

## 2. Technical Specification / Findings
Capture interactive keypresses from terminal stdin during the render loop (non-blocking / event channel):
- **`m` / `M`**: Cycle through render modes (`half` -> `quad` -> `six` -> `half`) on the fly.
- **`i` / `I`**: Toggle an informative overlay line/panel below the game viewport showing:
  - Measured render FPS (actual vs target).
  - Active render mode name and sub-pixel glyph type.
  - Viewport cell dimensions (e.g. `160x100 cells`) and scaling ratio.
- **`q` / `Q`**: Immediately cancel context, signal child process termination, restore terminal state, and exit cleanly.

Ensure terminal raw mode handles single-character keypresses without requiring Enter, and restore terminal state cleanly on exit.

## 3. Implementation & Verification Plan
/goal Implement live interactive terminal hotkeys (m for mode cycling, i for render info overlay, q for instant quit) in loom-doom with clean terminal teardown, or stop and report when blocked on user input or a denied permission.

- Connect terminal keyboard reader to the active Doom render session.
- Handle `m`, `i`, and `q` key events dynamically during live playback.
- Add render info status line rendered beneath the game grid when toggled.
- Verify hotkey actions and clean signal teardown with unit and integration tests.
