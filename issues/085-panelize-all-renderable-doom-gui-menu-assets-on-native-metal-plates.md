# 085 — Panelize all renderable Doom GUI menu assets on native metal plates

**Status**: In Progress — implemented locally; needs goom push, go.mod bump and an owner check
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Enhancement
**Related**: 082, 084, 086

---

## 1. Problem & Motivation

Drawing red beveled menu text, toggles, sliders, and save-slot boxes directly over bright, noisy 3D Doom scenery destroys legibility even with crisp native fonts (owner screenshots #6–#9). The native bottom status bar (`082`) looks clean because it sits on dedicated brushed-metal plates with consistent `2×3` sextant geometry.

## 2. Revised Owner Direction (Dec 2026)

Supersedes the metal-plate approach below after reviewing the first ANSI preview plates:

- **Main menu (`M_DOOM`):** Keep the original `DOOM` logo sprite — do not replace it. Later finetune crispness/pixel restoration and scale it to match available screen space alongside the font/menu items.
- **Menus (general):** Keep the original skull selector (`M_SKULL1`/`M_SKULL2`) and do **not** render menus on metal plates. Render directly over the underlying live scene as in original Doom.
- **Crispness mechanism:** Reduce the resolution of the underlying scene **below UI elements** to a single background color per cell (with only the scene BG color peeking through), so the full `2×3` sextant FG+BG budget goes into the font/selector/widgets with zero 3-color clash.
- **No drop shadows on live scene:** Do **not** draw drop shadows or darkened halos on skulls or fonts that sit over live game content. Shadows only work well on static backgrounds (e.g., metal plates, dark save-menu boxes).
- **Save/Load menu:** Reproduce the original look (no invented metal plates). Keep the classic dark-interior framed slot rows with crisp row-aligned native text.

## 3. Original Technical Notes (for reference)

- Check live code first: `internal/doom/nativehud/{renderer.go,compose.go,text.go}`, `spec/doom-native-hud.yaml`, and `goom/internal/doom/{menu.go,menu_save.go}`.
- Assets to render cleanly over scene-BG cells:
  - Kept `M_DOOM` logo (scaled cleanly with available space) and `M_SKULL1`/`M_SKULL2` cursor.
  - Menu titles (`Options`, `Load Game`, `Save Game`, `Which Episode?`, `New Game`, `Sound Volume`) and items in crisp beveled native font.
  - Native `ON`/`OFF` toggle badges and thermometer slider bars (`M_THERM*` replacement for Mouse Sensitivity, SFX Volume, Music Volume).
  - Original-style save/load slot input boxes (`M_LSLEFT`/`M_LSCNTR`/`M_LSRGHT` look) with crisp row-aligned text and cursor.
  - Confirmation/prompt dialogs (`Quit?`, `End Game?`, error messages).
- Keep all geometry and colors in `spec/` (single source of truth, no duplicated constants in Go).

## 4. Goal & Verification

**`/goal`:** Render all interactive Doom menus (main, episode, skill, options, sound, load/save, prompt dialogs) directly over the live scene with **per-cell BG-only scene reduction beneath UI elements**, keeping the original `M_DOOM` logo, `M_SKULL1/2` selector, and original save-slot look. Stop on user input, denied permission, or hard blocker (clear goal and write failure report).

**How you are graded:**
- Design preview ANSI plates for main, options (with toggles + slider), load/save, and episode menus checked into `docs/design/` (no metal plates).
- `internal/doom/nativehud/` unit + golden tests verify scene BG-reduction under UI cells, crisp beveled text, toggles, sliders, and slot rows aligned cleanly to `2×3` sextant cells with no cross-row bleed.
- `make install && make test-q1` passes.
- Owner visually approves menus live in `loom-doom --native-hud`.

## 5. Status & Resume Point (2026-12-31)

Implemented together with 084 but not finished. Remaining steps and the resume point are in [084 §4](084-take-over-all-rendered-doom-fonts-with-crisp-native-tui-overlays.md).
