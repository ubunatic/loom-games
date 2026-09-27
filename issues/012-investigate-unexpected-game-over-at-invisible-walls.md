# 012 — Investigate unexpected game over at invisible walls

**Status**: Open
**Priority**: P1 (High)
**Severity**: Major
**Category**: Bug
**Related**: [011 — Check snake entities against effective gameplay bounds](011-check-snake-entities-against-effective-gameplay-bounds.md)

---

## 1. Problem & Motivation
Since the recent geometry changes, the game can unexpectedly enter Game Over during a session. On a fresh rerun, the player hit Game Over at the middle of the screen, as if the playable boundary were at 50% of the game panel. Earlier reports described hitting invisible walls while playing. This disrupts normal play; the exact cause is not yet known.

## 2. Technical Specification / Findings
Investigate the engine's effective bounds and collision transitions against the current game geometry, with particular attention to the apparent half-panel boundary. The first fix prevented bounds changes during an active run, but the player reports the same midpoint Game Over after rerunning the game. That fix did not address the root cause. Trace the actual logical grid dimensions and movement to the physical panel midpoint. Keep invariants and correction in game geometry, independent of renderer modes and glyph mappings.

### M1 — Reproduce and correct the geometry failure
**Pre-Work / Required Refinements**: A read-only inspection found a plausible but unconfirmed cause: drawing recalculates logical bounds from the canvas, and `SetBounds` ends the game if any body segment no longer fits. A transiently smaller draw area could therefore cause a Game Over transition. Verify this against live layout flow and reproduce the midpoint failure before treating it as the cause. Ensure presentation sizing cannot silently shrink active logical game bounds, and retain legitimate wall-collision behavior.

**M1 Findings / Limitation**: The fix in `66ad151` prevents canvas-driven bounds changes from ending an active run, and its unit regression passes. The player has now rerun the game and still gets Game Over at the physical middle of the screen. This proves the unit reproduction did not model the actual panel-to-logical-grid mapping; do not treat M1 as a resolution.

### M2 — Trace physical midpoint to logical wall
**Pre-Work / Required Refinements**: Reproduce using the current spec, actual TUI panel dimensions, and game engine movement. Measure the game area's usable width/height against engine logical bounds and identify why its effective logical wall corresponds to the displayed midpoint. Add a regression through the same layout-to-engine sizing path. Derive the grid from configured game geometry and available game area; do not branch on renderer mode or glyph mapping, and do not test renderer cells.

## 3. Implementation & Verification Plan
### Goal
Find and fix the cause of unexpected mid-game Game Over transitions, verify that they only occur on valid game-ending conditions, or stop and report if blocked on a user decision or denied permission.

### Acceptance Criteria
- [ ] Identify why actual gameplay bounds place a wall at the displayed panel midpoint.
- [ ] Correct the panel-to-logical-game geometry so the full intended game area is playable.
- [ ] Add a regression through the actual layout-to-engine sizing path showing the midpoint is inside the bounds, and verify actual edges still cause Game Over.
- [ ] Run the project's quota-1 test suite.
