# 085 — Panelize all renderable Doom GUI menu assets on native metal plates

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Enhancement
**Related**: 082, 084, 086

---

## 1. Problem & Motivation

Drawing red beveled menu text, toggles, sliders, and save-slot boxes directly over bright, noisy 3D Doom scenery destroys legibility even with crisp native fonts (owner screenshots #6–#9). The native bottom status bar (`082`) looks clean because it sits on dedicated brushed-metal plates with consistent `2×3` sextant geometry.

## 2. Technical Specification / Findings

- Check live code first: `internal/doom/nativehud/{renderer.go,compose.go,text.go}`, `spec/doom-native-hud.yaml`, and `goom/internal/doom/{menu.go,menu_save.go}`.
- Reuse the `doom-native-hud.yaml` brushed-metal plate primitives (grain, bevel border, cell-aligned `2×3` subpixel grid) to build a native menu panel renderer in `internal/doom/nativehud/`.
- Assets to panelize:
  - Menu container plate (centered over the live game frame, with optional dimmed backdrop).
  - Menu title header bar (`Options`, `Load Game`, `Save Game`, `Which Episode?`, `New Game`, `Sound Volume`).
  - Selectable row highlight + native cursor indicator (replacing blurry `M_SKULL1/2` or rendering crisp native skull sprite).
  - Native `ON`/`OFF` toggle badges and native slider bars (`M_THERM*` replacement for Mouse Sensitivity, SFX Volume, Music Volume).
  - Native save/load slot input boxes (replacing `M_LSLEFT`/`M_LSCNTR`/`M_LSRGHT`) with crisp row-aligned text and cursor.
  - Native confirmation/prompt dialog box (`Quit?`, `End Game?`, error messages).
- Keep all geometry and colors in `spec/` (single source of truth, no duplicated constants in Go).

## 3. Goal & Verification

**`/goal`:** Render all interactive Doom menus (main, episode, skill, options, sound, load/save, prompt dialogs) on crisp native brushed-metal TUI panels matching the `082` HUD aesthetic, with zero `goom`-drawn `M_THERM*`/`M_LS*`/`M_MSGON`/`M_MSGOFF` bleeding onto the scene. Stop on user input, denied permission, or hard blocker (clear goal and write failure report).

**How you are graded:**
- Design preview ANSI plates for main, options (with toggles + slider), load/save, and episode panels checked into `docs/design/`.
- `internal/doom/nativehud/` unit + golden tests verify panel borders, toggles, sliders, and slot rows align cleanly to `2×3` sextant cells with no cross-row bleed.
- `make install && make test-q1` passes.
- Owner visually approves panelized menus live in `loom-doom --native-hud`.
