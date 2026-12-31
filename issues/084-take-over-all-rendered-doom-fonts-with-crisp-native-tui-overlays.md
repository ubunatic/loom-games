# 084 — Take over all rendered Doom fonts with crisp native TUI overlays

**Status**: In Progress — needs 80×24 layout fixes and live review
**Priority**: P2 (Medium)
**Severity**: Major
**Category**: Enhancement
**Related**: 082, 083, 085, 086; commits `goom@88af6aa`, `loom-games@e3657fb`

---

## 1. Problem & Motivation

In-game testing after `e3657fb` showed four font defects (owner screenshots #6–#9):

1. **In-game clarity (#6):** `applyNativeFonts` draws beveled menu letters into `frame.Pixels` *before* `sextant.RenderToGrid` downscales/quantizes them with the noisy 3D scene behind them. Three-color cell clash (red + shadow + bright wall/ceiling) destroys the bevel highlight and clips strokes.
2. **Missing Options text (#7):** `M_OPTTTL` (`OPTIONS` title), `M_MSGON`/`M_MSGOFF` (`ON`/`OFF`), and custom `Fullscreen:` label are not covered by `menuPatchLabels` or the overlay protocol; `Mouse Sensitivity` loses contrast over the bright wall.
3. **Save/Load menu (#8):** `M_LOADG`/`M_SGTTL` titles are still `goom`'s baked patches. `EMPTY SLOT` and save slot text inside `M_LS*` boxes use `goom`'s scaled `STCFN`, bleeding across box borders and looking inconsistent ("fizzly") between rows (slots 2 and 5).
4. **Episode menu (#9):** `M_EPISOD` (`Which Episode?`) and `M_EPI1..3` (`Knee-Deep in the Dead`, `The Shores of Hell`, `Inferno`) are not covered by `menuPatchLabels` and clip on the right edge.

## 2. Technical Specification / Findings

- Check live code first: `goom/internal/doom/{menu.go,menu_save.go,stbar.go,status.go,finale.go}`, `goom/engine/host.go`, `internal/doom/{nativehud_integration.go,shm.go,render.go}`, `internal/doom/nativehud/text.go`, and `spec/doom-native-fonts.yaml`.
- **Root fix for clarity:** Render native text as **cell-aligned sextant overlays** (or composite onto a clean backing/plate) *after* `renderRows`, instead of baking into `frame.Pixels` prior to `sextant.RenderToGrid`.
- **Full coverage required:**
  - All `menuPatchLabels` including titles (`M_OPTTTL`, `M_EPISOD`, `M_NEWG`, `M_SKILL`, `M_SVOL`, `M_LOADG`, `M_SGTTL`, `M_LGTTL`), toggles (`M_MSGON`, `M_MSGOFF`), `M_EPI1..4`, custom `Fullscreen:` / `Detail` labels, and `prompt` / centered confirmation messages.
  - Save/load slot descriptions (`EMPTY SLOT` and user-typed names) rendered natively aligned to slot row boundaries with no cross-row bleed.
  - `stbar.msg`, level titles (`g.levelTitle()`), automap title, and `finale.go` text in RAW `STCFN*`.
  - **No drop shadows** on fonts or skulls rendered over live game content (shadows only on static backgrounds like metal plates or save-menu boxes).
  - Handle clipping/wrapping so long episode/skill labels fit inside the viewport.

## 3. Goal & Verification

**`/goal`:** Replace every remaining `goom`-drawn text string (`STCFN*`, `M_*` word sprites, titles, toggles, save-slot text, prompts) with crisp, cell-aligned native TUI font rendering in `--native-hud` mode. Stop on user input, denied permission, or a hard blocker (clear goal and write failure report).

**How you are graded:**
- `goom` tests pass and `make install && make test-q1` passes in `loom-games`.
- Every menu page (`main`, `episode`, `skill`, `options`, `sound`, `load`, `save`, prompts) exports native text with zero baked fallback word sprites when `FullView` is active.
- Golden/integration tests prove: (a) native text overlays are applied post-`renderRows` without 3-color scene bleed, (b) `ON/OFF`, `Fullscreen:`, titles, save slots, and episode names render inside viewport bounds.
- Owner confirms screenshots match the clarity of `docs/design/loom-doom-native-hud-menu-font-demo.ansi`.

## 4. Status & Resume Point (2026-12-31)

Implemented for 084 and 085 together. Goom `54bfbf6` is published on `ubunatic/goom` and pinned in `go.mod`; no local Go workspace is needed.

- All menu pages, prompts, save slots, HUD messages, automap title and finale text use native overlays after `renderRows`. See `docs/LoomDoom.md` §2 ("Native Menu Overlay").
- At 80×24, hide the main menu logo when it cannot fit legibly, and free space on the skill page so the titles do not crowd out the choices.
- Run `make install && make test-q1` after the layout fixes, then check the menus live with `loom-doom --native-hud` before closing either ticket.
