# 038 — Make the loom-doom HUD background see-through

**Status**: Open
**Priority**: P3 (Low)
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

## 3. Implementation & Verification Plan
- Reproduce on a fixed frame and compare the HUD cell background to the mockup's values; adjust the dim factor
  if needed (the user decides the brightness).
- Tests on fixed frames per render and color mode; user live check.
