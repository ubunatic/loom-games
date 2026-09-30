# 033 — Set sextant renderer and scaled viewport as default in loom-doom

**Status**: Closed — Set sextant renderer ('six') and scaled viewport ('scaled') as default in CLI and renderer, added --scale flag with shell completions, verified with unit tests, make check, and make install
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Ergonomics / Feature
**Related**: 019, 023, 028, 031

---

## 1. Problem & Motivation
Currently, `loom-doom` defaults to `--render-mode half` and `safe` scaling mode.
Sextant mode (`six`) provides higher subpixel density ($2\times 3$ per character cell $\rightarrow 320\times 150\text{px}$ in standard terminal grids), and `scaled` mode automatically fills the available terminal window maintaining proportional aspect ratio.

## 2. Technical Specification
- In `cmd/loom-doom/main.go`:
  - Change `--render-mode` default value from `"half"` to `"six"`.
  - Add `--scale` flag (defaulting to `"scaled"`, choices `scaled`, `safe`, `fullwidth`) with shell completions.
  - Pass the default `ScaleMode` to `doom.Renderer`.
- In `internal/doom/`:
  - Ensure default `RenderMode` in interactive sessions and renderers defaults to `RenderSix` and default `ScaleMode` defaults to `ScaleScaled` when unspecified.
  - Update unit tests in `cmd/loom-doom/` and `internal/doom/` to assert new defaults.

## 3. Definition of Done & Goal
/goal Set 'six' (sextant) and 'scaled' as the default render mode and scaling mode in loom-doom CLI and renderer, verified by tests, or stop and report when blocked on user input or a denied permission.
