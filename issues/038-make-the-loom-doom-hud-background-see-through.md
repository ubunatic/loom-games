# 038 — Make the loom-doom HUD background see-through

**Status**: Closed — HUD background is see-through live: each cell blends the averaged, dimmed frame pixels with the panel color; dim, opacity and panel live in spec/doom.yaml (user-tuned to dim 0.8, opacity 0.2), schema-validated and embedded; tests independent of tuned values; user-verified.
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: 037 (HUD overlay MVP)

---

/goal The loom-doom HUD (037) shows the game picture dimmed behind its text, as in the approved mockup
`docs/design/loom-doom-hud.ansi`, in every render and color mode, verified by the user live; or stop and report
when blocked on a user decision.

## 1. Problem & Motivation
The 037 MVP draws the HUD on a background that looks nearly black in the user's live check (SDL3, 194x67,
sextant, truecolor). The user accepted it as MVP and deferred the see-through background ("we can add BG later").

## 2. Technical Specification / Findings
- Design (user idea, 037 §2): each HUD cell's background is the average color of the frame pixels it covers
  (2 half-block, 4 quad, 6 sextant), dimmed (mockup x0.35); a gray equivalent in the mono/gray/dithered modes (026).
- 037 already has `hudBackground` in `internal/doom/render.go` with this math. Check first why it looks black
  live: the dim factor may be too strong for Doom's dark palette, the average may sample the wrong pixels
  (viewport scaling), or the color may be lost when composing the row.

User decisions (2026-10-01, after the 037 MVP):
- Dim 50% (was x0.35) and opacity 50%. Definitions: `dim` scales the averaged frame color behind a HUD cell;
  `opacity` is the share of the HUD panel color (mockup (18,18,24)) laid over it:
  `bg = opacity * panel + (1 - opacity) * (average * dim)`. Gray modes convert the result as today.
- Both values (and the panel color) live in the app's embedded YAML spec so the user can tune them in `./spec/`
  (spec-driven approach, `docs/Spec.md`): new `spec/doom.yaml` with schema `spec/schemas/doom.schema.json`,
  copied into `internal/spec/` by Makefile rules like `snake.yaml`, embedded and loaded in Go; no hardcoded copy
  of these values in Go code. Schema bounds: dim and opacity 0..1, panel color three 0..255 ints.

## 3. Implementation & Verification Plan
- One milestone: doom spec file, schema, Makefile copy rules, loader with schema validation and spec tests
  (like snake), HUD background from spec values; tests on fixed frames for the formula (e.g. average (100,80,60),
  dim .5, opacity .5, panel (18,18,24) -> (34,29,27)), per render and color mode; existing HUD tests updated.
- User live check: scene visible through the HUD, text readable; user tunes values in `spec/doom.yaml`.

## 4. Progress
- Delivered (`71078cd`): `spec/doom.yaml` (hud.background dim 0.5, opacity 0.5, panel [18,18,24]) with schema,
  Makefile copy rules into `internal/spec/` (`make install` picks up edits), validated loader, HUD formula from
  the spec, tests incl. invalid values and the (34,29,27) example. Host quota run passed. Awaiting user live check.
- User tuned the spec live to dim 0.8, opacity 0.2 (`f796a3d`). This breaks two tests that pin the old values:
  `TestLoadDoomSpec` (spec_test.go:82) and `TestHUDBackgroundBlendAcrossRenderAndColorModes` (render_test.go:172).

### M2 Pre-Work / Required Refinements
1. Tests must not depend on the tunable values in `spec/doom.yaml` (`docs/Spec.md`: no duplicated spec values).
   `TestLoadDoomSpec` checks only that values load and lie in the schema bounds. The blend test passes its own
   fixed dim/opacity/panel into the blend (e.g. `hudBackground` takes the background config as a parameter) and
   keeps the (34,29,27) example for dim .5, opacity .5.
- M2 delivered (`09a5d50`, tests decoupled from spec values): `hudBackground` takes a `spec.HUDBackgroundSpec`;
  production passes the loaded spec, tests a fixed config; the loader test checks schema bounds only. Quota run
  passed (developer's run; the host rerun was blocked by quota because no code changed since). Installed.
