# 082 — Render the native loom-doom HUD with sextant cells from the v21 mockup

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: 041/042 (values), 043 (replacement spec), 044-046 (element tickets, overlap), 040/052 (performance)

---

/goal Replace Doom's scaled status bar in sextant mode with a live native-cell HUD matching the approved five-state sheet, and verify it in the user's terminal; or stop and report when blocked on a user decision.

## 1. Problem & motivation
Doom's status bar is downscaled with the frame and becomes blurry. Replace it with fixed-size terminal art without losing the live face or the moving scene beside the bar. This is separate from Loom's text status row and debug HUD.

## 2. Approved visual contract
- Primary reference: [`loom-doom-native-hud-v21-states.ansi`](../docs/design/loom-doom-native-hud-v21-states.ansi) at `8c15961` (five states introduced in `d9b19e3`). It wins wherever it differs from v21: half-block bevel corners, consistent owned/unowned weapon colours, empty key slots, blank ready-ammo for melee, and backpack maxima.
- Secondary references: checked-in [`v21`](../docs/design/loom-doom-native-hud-v21.ansi) for remaining context and [`v9i digits`](../docs/design/loom-doom-native-hud-v9i-digits.ansi) for digit detail. The silhouette is a fixture placeholder, not the live face; neither it nor the backdrop is a runtime asset. The archived scripts (`hud9.py`, `compose_i.py`, `hud21.py`) document recipes, not the final state sheet or a reproducible build dependency (some paths point into `/tmp/loom-hud-mock/`).
- Bottom of the game viewport, centred, 140 columns × 9 rows at native cell size. Live scenery stays visible on both sides inside the viewport. Panel widths in 2×3 subpixels per cell, left to right: ammo 42, health 54, arms 32, face 32, armor 54, keys 10, ammo table 56.
- Plates use fixed grain, one-subpixel top/side bevels and no outer bottom bevel. Use the actual corner glyphs and colours from the states sheet, not the earlier blanket `🬕` rule. Each cell has at most two colours. Match glyph, foreground, background and bold cell-for-cell in truecolour, apart from the dynamic face and scene.
- Live ready ammo uses `weaponAmmo`; fist and chainsaw leave the number area blank. Arms use ownership (not selected weapon); display ammo as BULL/SHEL/RCKT/CELL, reordering SHM's bullets/shells/cells/rockets. Use live maxima (normal 200/50/50/300; backpack 400/100/100/600 in display order). Show only possessed keys; retain the empty-slot art otherwise.

### Big digits
Fill 10x10 subpixels in a 12x12 box = 6x4 cells, box x even and y a multiple of 3, advance 12, so no digit
shares a cell with another. Rows of the fill (`#` set):

```
T=.########.  S=#########.  F=##########  L=###.......  R=.......###  B=###....###
0  T F B B B B B B F T
1  ..######..  .#######..  .#######..  then 7x ...#####..
2  S F R R .######### S L L F F
3  S F R R ..######## ..######## R R F S
4  4x ###...###.  2x #########.  4x ......###.
5  F F L L S F R R F S
6  .######### F L L S F B B F T
7  ########..  #########.  then 8x ......####
8  T F B B T T B B F T
9  T F B B F .######### R R F S
%  ###....###  ###...###.  ###...###.  .....###..  ....###...  ...###....  ..###.....  .###...###  .###...###  ###....###
```

- Frame: (67,0,0), all 8 neighbours of the fill; a cell with fill holds only fill and frame.
- Shadow: the fill+frame shape offset (1,1) and (2,2). For 3, 6, 9 and % drop subpixels (13,13), (12,13), (13,12)
  of the box. Grain: `clamp(48 + (metal-82)*0.6, 36, 60)`; a mixed cell has one tone per side.
- A shadow cell that also has frame turns its metal subpixels into shadow; other metal there is at least 76.
- Red bevel: body `148-2*row`; top edge +62, else left +34; bottom edge -30, else right -24; noise ±9 seeded per
  glyph; clamp 112..215; a cell with frame flattens its fill to the mean.

### Key column
5x9 cells, 3 rows per card. Card: `🬦⁝≡` (`⁝≡` bold); fg of `🬦` is the card colour on metal.

| Card | Card colour | Ink |
|---|---|---|
| blue | (45,75,205) | (196,210,248) |
| yellow | (212,176,20) | (62,46,8) |
| red | (198,20,20) | (240,200,190) |

Bevel: light top line per key (metal+52), dark = metal-28 for the card shadow (below only), bottom line (not under
the last key) and right side; light left line at x1; lower keys' top lines stop 2 subpixels early. Grain as on the
plates. `⁝` and `≡` are ambiguous-width and may be 2 wide on CJK-width terminals.

## 3. Implementation & verification plan

### M1 — Prove the live source and layout
- Current path: `internal/doom/render.go` fits and converts the SHM frame in `renderState.frameRows` → `renderRows`, then adds Loom's status/info/debug overlays. `GameStats` in `internal/doom/stats.go` provides values, ready weapon, masks and `Known/Playing/Menu/StatusBar`, not a face state or an independent scene feed. In `doom/shim/loomdoom_shim.c`, `StatusBar` is inferred from level/view height or automap; it is not proof of safe pixel bounds.
- **Blocker:** replacing only the centre of an already-composited frame can leave scaled original bar pixels beside the replacement; cropping or stretching the top of the frame cannot recover scenery occluded by Doom's bar. But hiding the original bar may also remove the face source. Canary a supported engine/frame path that provides both live scenery across the required band and a live face for the same frame (e.g. scene before bar composition plus separate face pixels). Verify with motion and damage; report if a hook/engine or scope decision is needed. Do not paper over this with black/static margins or a silhouette. Candidate face crop on a 320×200 bar-bearing frame: x `[142,178)`, y `[168,200)`, trimmed to panel; verify bounds and provenance rather than assuming it works on every capture.
- **Proposed fallback**, pending scope agreement: preserve the unmodified game frame (including its original bar when present) for half/quad, insufficient viewport width/height, unknown stats, menus, automap, non-play or unsupported sources. Check viewport fit after reserving existing Loom rows, not just terminal width. Decide palette/width handling before enabling outside truecolour on a compatible terminal; `⁝` and `≡` may occupy two columns under CJK width rules.

### M2 — Specify and render the approved cells
- Follow `docs/Spec.md`: validated embedded YAML + JSON Schema, with no Go shadow tables for authored HUD data. Encode panel bounds/anchors, labels, grain seed and palette, glyph recipes, corners, owned/unowned and empty/occupied variants, and value bindings (including display order and blanking); keep engine hooks and rendering algorithms in code. Validate geometry, alignment, references and cell widths. Use the existing `spec/doom.yaml` / `spec/schemas/doom.schema.json` → `internal/spec` embedding pattern if starting Doom-specific; coordinate with 043 before creating a competing generic format. Treat 044–046 as overlapping work, not additional render paths.
- Proposed rendering: bake/cache metal and labels; use Cati `sextant.RenderToGrid` for pixel-derived HUD art (big digits and 3×5 small font), with explicit cells for key slots and approved corners. The earlier HUD comparison logged 103/840 cells different with `renderSextantFast`; keep that fast path for scenery, not as the HUD oracle. Only consider a different HUD renderer if measured and exact against goldens.

### M3 — Compose and update by cell span
- Give the live renderer a persistent HUD cache. Reuse static plates; cache digits by field/value (bounded), and rebuild arms, table and key blocks only for changed inputs. Compare converted face cells, not just stats. Invalidate placement/output on resize, viewport/scale, palette/mode, clear/layout or eligibility change; restore old footprints and leave existing status/info/debug rows working. Keep `RenderRows`/`WriteFrame` callers on the existing path unless explicitly in scope.
- Compose HUD over scenery before terminal encoding or carry explicit spans with style/width metadata. `composeRows` currently caches `lastRows`/`lastV` and skips identical strings, but even full-incremental emits the entire game span of a changed row. Reusing art alone does **not** prevent repaint: split dirty scene/face/HUD spans so a changing side or face never writes unchanged HUD cells in incremental modes. Keep explicit full redraw and layout invalidation semantics. Measure frame cost and terminal bytes with moving sides (040/052).

### M4 — Acceptance
- Use independent goldens decoded from `8c15961` for all five named states: **Fresh game** (starting values/ownership and empty slots), **Full backpack** (all four maxima), **Near death** (low-health digits and frame), **Fists** (blank ammo, table still live), **Partial inventory** (mixed ownership and key slots). Compare all 140×9 HUD cells except the live face interior; validate its frame and test its interior separately with controlled frame input. Check exact glyph/fg/bg/bold, two colours, every digit/% and adjacent pairs, key variants, three-digit health/armor/maxima and chainsaw blanking. Where a live value/variant is not pictured, test layout and bindings without claiming a new visual approval.
- Exercise identical frame, scenery-only, face-only and individual value changes: assert both cache rebuilds and actual emitted spans. Cover resize, mode/palette changes, fallback transitions and stale-cell clearing; run repo test gate (`make test-q1`) and capture render timing/bytes at a representative wide size (e.g. 194×67).
- User live check in a truecolour sextant terminal: compare with the five-state sheet; move with visible sides, take damage, switch weapons (including melee), collect ammo/keys/backpack, and resize across the fit threshold; check face, scene, menu/automap/fallback and no duplicate bar, stale cells or flicker. Record actual terminal/engine/mode and results before closing. Ask before publishing any capture.

## Decision / unresolved
- Approved: the states sheet is authoritative; do not reopen earlier mockup differences as design questions.
- Blocking proof: obtain genuine scenery beside the native HUD and a live face concurrently; select the supported engine/source contract and confirm fallbacks if this needs wider hooks or scope.
- Still proposed: fallback/activation matrix (including palettes and ambiguous widths), 043 sequencing, and any unpictured variant whose appearance cannot be derived from the approved art (e.g. skull keys). The issue remains open.
