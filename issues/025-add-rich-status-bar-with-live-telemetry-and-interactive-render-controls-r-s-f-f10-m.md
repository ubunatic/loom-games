# 025 — Add rich status bar with live telemetry and interactive render controls (r, s, f, F10, m)

**Status**: Closed — Implemented rich status bar with live telemetry and render controls (r, s, f, F10, m) with unit tests
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature
**Related**: 019, 022, 023, 024

---

## 1. Problem & Motivation
Players and developers running `loom-doom` in the terminal need rich live telemetry and quick interactive controls to fine-tune visual rendering, scaling behavior, and input modes on the fly. 

We want to replace the simple `i` info line with a styled, comprehensive status bar that displays full engine metrics and hotkey hints, while upgrading the hotkey mapping to support dedicated rendering and mouse toggles.

## 2. Technical Specification / Findings

### A. Telemetry Status Bar
Render a docked status bar (toggled with `i` or visible at bottom) displaying:
- **Render Mode**: `half`, `quad`, or `six`.
- **Framerate**: Measured FPS vs. target FPS (e.g. `35.1/35 FPS`).
- **Resolutions**:
  - Source Resolution: `src: 320x200px`
  - Host Window Resolution: `win: 1600x1200px`
- **Cell Geometry**:
  - Terminal Size: `term: 169x53`
  - Used Viewport: `used: 160x100` (or `169x53`)
- **Scaling Mode**: `safe` (integer snap) vs `scaled` (aspect fit) vs `fullwidth`.
- **Hotkey Guide**: `[r] mode  [s] scale  [f] fullwidth  [m] mouse  [F10/q] quit`

### B. Interactive Controls & Hotkeys
- **`r` / `R`**: Cycle render mode (`half` ➔ `quad` ➔ `six` ➔ `half`).
- **`s` / `S`**: Toggle/cycle scaling mode (`safe` integer multiples vs `scaled` aspect-fit downsampling).
- **`f` / `F`**: Toggle full-width mode (force fill terminal columns vs strict aspect ratio letterboxing).
- **`m` / `M`**: Toggle terminal mouse capture / release (SGR mouse tracking).
- **`F10`** (and `q` / `Q`): Instant quit and clean terminal restoration.
- **`i` / `I`**: Toggle status bar visibility on/off.

## 3. Implementation & Verification Plan
/goal Implement the rich telemetry status bar and interactive render controls (r, s, f, F10, m, i) in loom-doom with unit and PTY tests, or stop and report when blocked on user input or a denied permission.

- Update `internal/doom/render.go` and `internal/doom/input.go` with the new hotkey actions and state toggles.
- Implement styled status bar layout displaying render mode, FPS, src/win resolutions, term/used cell counts, scale mode, and hotkey hints.
- Add unit and PTY integration tests in `internal/doom/render_test.go` and `internal/doom/input_linux_test.go`.
- Verify manual interactive behavior and clean terminal teardown.
