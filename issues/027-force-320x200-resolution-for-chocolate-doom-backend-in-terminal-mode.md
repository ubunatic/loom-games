# 027 — Force 320x200 resolution for Chocolate Doom backend in terminal mode

**Status**: Closed — Enforced 320x200 geometry and nogui in terminal mode with unit tests
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature
**Related**: 019, 020, 024

---

## 1. Problem & Motivation
When running in `--mode terminal` (headless background execution), Chocolate Doom does not need a large desktop window or upscaled render surface (such as 640×480 or 1600×1200). Allocating large offscreen windows wastes memory and CPU cycles when all the terminal needs is the native 320×200 framebuffer.

## 2. Technical Specification / Findings
- In `internal/doom/runner.go`:
  - When `--mode terminal` is active (or by default when running headless with `SDL_VIDEODRIVER=dummy`), automatically append Chocolate Doom arguments:
    `-geometry 320x200` (or `-width 320 -height 200 -nogui`).
  - Ensure the dummy SDL driver creates an exact 320×200 surface.
- In `doom/shim/loomdoom_shim.c`:
  - If `SDL_CreateWindow` is called, constrain/normalize the requested dimensions to 320×200 when running under the terminal dummy driver.

## 3. Implementation & Verification Plan
/goal Ensure Chocolate Doom runs strictly in native 320x200 resolution in terminal mode without allocating large offscreen surfaces, verified by unit and runner tests, or stop and report when blocked on user input or a denied permission.

- Update `internal/doom/runner.go` to inject `-geometry 320x200 -nogui` for `--mode terminal`.
- Verify in `internal/doom/runner_test.go` that runner arguments include the 320x200 geometry flags.
- Verify through the `i` info overlay that `win: 320x200px` is reported in terminal mode.
