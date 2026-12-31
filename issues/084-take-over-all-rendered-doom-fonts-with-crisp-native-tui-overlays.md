# 084 — Take over all rendered Doom fonts with crisp native TUI overlays

**Status**: In Progress — implemented locally; needs goom push, go.mod bump and an owner check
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

Implemented for 084 and 085 together, but **not finished**: nothing is pushed, `go.mod` still pins the old `goom`, and the owner has not checked it live.

**Done**
- All menu pages, prompts, save slots, HUD messages, automap title and finale text are native overlays drawn after `renderRows`. The protocol is described in `docs/LoomDoom.md` §2 ("Native Menu Overlay").
- The host installed with the local Goom workspace and `make test-q1` passed with `GOWORK=off`, including the menu goldens. That suite does not verify the unpublished Goom revision. The local Goom M3 patch is still uncommitted on `master` at `7ca1468`; preserve and review it before publishing. The Loom Games snapshot is a local handoff, not a finished integration.

**Remaining**
1. Improve two pages at 80×24: the main menu logo is squashed until it is unreadable (hide it when it does not fit), and the skill page shows only the selected skill because its two titles take three lines.
2. Verify and commit the pending `goom` changes, push its `master`, then bump `github.com/ubunatic/goom` in `go.mod`.
3. Run plain `make install && make test-q1` against the published `goom`.
4. Owner checks the menus live in `loom-doom --native-hud`, then 084 and 085 can close.

**Until step 2**, plain `make install` builds with the old `goom` and brings back the baked menus. To build with the local one, create a `go.work` outside the repos and run `GOWORK=<file> make install`:

```
go 1.27.5

use (
	/home/uwej/projects/goom
	/home/uwej/projects/loom-games
)
```

The implementing child session `menu-implement` is stopped and can be resumed.
