# 011 — Check snake entities against effective gameplay bounds

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Bug
**Related**: [006 — Snake food spawning can stop at higher scores](006-snake-food-spawning-can-stop-at-higher-scores.md)

---

## 1. Problem & Motivation
Game entities must obey the effective logical game bounds. Food must stay within the game grid and must not overlap any snake segment. The effective grid is constrained by the configured spec and the game area available to the engine.

## 2. Technical Specification / Findings
Keep the invariants in the game engine and express them only in game coordinates: dimensions are non-negative; each body segment is in bounds and unique; food is either a valid in-bounds position that does not overlap the body or unset only after game over. Rendering modes and glyph-to-cell mappings do not affect these rules.

## 3. Implementation & Verification Plan
### Goal
Keep Snake entities within effective logical gameplay bounds as the spec and available game area change.

### Acceptance Criteria
- [ ] Engine exposes and checks the logical geometry invariants for body segments and food.
- [ ] Bounds are derived from configured grid dimensions and available game area, independent of renderer mode.
- [ ] Tests cover valid state and violations for out-of-bounds/duplicate body segments, invalid or overlapping food, and resizing the effective grid.

## 4. Handoff
The geometry-only bounds changes and an initial engine invariant checker are in the working tree. The checker needs focused unit tests and integration into engine mutation paths where appropriate. Run `make install` and the quota-1 test suite after completing those changes, then review and close this issue.
