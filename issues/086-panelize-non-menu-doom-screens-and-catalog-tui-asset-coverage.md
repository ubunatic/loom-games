# 086 — Panelize non-menu Doom screens and catalog TUI asset coverage

**Status**: Open
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Enhancement
**Related**: 082, 084, 085

---

## 1. Problem & Motivation

Beyond the HUD bar (`082`), text fonts (`084`), and menus (`085`), Doom displays several non-menu screens outside the 3D game world: intermission/level-end screens, finale/victory screens, help/read-this pages, pause overlay, title/credits screens, and automap headers. We currently have no single catalog tracking which WAD/GUI assets are rendered natively by the TUI versus passed through as scaled `goom` pixels.

## 2. Technical Specification / Findings

- Check live code first: `goom/internal/doom/{intermission.go,finale.go,game.go,automap.go,menu.go}` and `doom1.wad` lumps (`WI*`, `HELP*`, `TITLEPIC`, `CREDIT`, `M_PAUSE`, `M_DOOM`, `ST*`, `STCFN*`, `M_*`).
- **M1 — Asset coverage catalog:** Create an evergreen doc (e.g. `docs/DoomAssetCatalog.md`) listing every non-world Doom graphic/UI asset grouped by category (HUD bar, fonts/messages, main & sub-menus, intermission/level-end, finale/text crawl, help/title/credits, automap) with columns:
  - Asset / Lump pattern
  - Screen / Context
  - Current renderer (`goom` scaled / native HUD / native font / panelized)
  - Target state & linked issue (`082`, `084`, `085`, `086`)
- **M2 — Non-menu panel specs & prototypes:** Design ANSI preview plates and native panel specs for:
  - Level-end / intermission stats screen (`KILLS`, `ITEMS`, `SECRET`, `TIME`, `PAR`, `FINISHED`, `ENTERING` on a metal plate using native HUD numbers/labels).
  - Pause banner (`M_PAUSE`).
  - Finale / story text crawl plate (RAW `STCFN*` on a clean dark/metal backdrop).
  - Automap top/bottom status bar integration.
- **M3 — Wire into `goom` SHM & `loom-doom`:** Export intermission/pause/finale state over SHM and render the native panels cleanly when `--native-hud` is active.

## 3. Goal & Verification

**`/goal`:** Maintain a complete catalog of all non-world Doom assets and their TUI coverage status, and panelize the level-end/intermission screen, pause banner, and finale text screen using the native HUD metal-plate system. Stop on user input, denied permission, or hard blocker (clear goal and write failure report).

**How you are graded:**
- `docs/DoomAssetCatalog.md` lists all non-world asset groups from `doom1.wad` / `goom` with verified status and issue links.
- Intermission panel, pause banner, and finale screen render natively in `loom-doom --native-hud` with golden tests in `internal/doom/nativehud/`.
- `make install && make test-q1` passes.
