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

### M2 — Trace midpoint game over through engine geometry
**Pre-Work / Required Refinements**: Current trace calculated a 70×18 spec grid and 70×18 effective grid for a 72×22 canvas; this shows no explicit half-grid wall in that sizing path. The user still reports Game Over at screen midpoint. Identify which engine game-over path occurs there (bounds or self-collision) using logical game coordinates and current game setup. Add a regression through the actual layout-to-engine path. Derive geometry from configured game dimensions and available game area; do not branch on renderer mode/glyph mapping or test renderer cells. If the physical midpoint cannot be related to logical geometry within that scope, report the missing coordinate contract instead of inventing mode-specific rules.

**M2 Findings / Pending Reproduction**: Current engine wall checks use the full logical bounds; with the examined 70×18 grid, wall coordinates are x=0/69 and y=0/17. There is no midpoint boundary check. The other ordinary collision path is self-collision, which can occur at any logical coordinate. The actual run's direction history or logical position is needed to distinguish them; the 72×22 sizing example is not a reproduction of the user's runtime.

## 3. Implementation & Verification Plan
### Goal
Find and fix the cause of unexpected mid-game Game Over transitions, verify that they only occur on valid game-ending conditions, or stop and report if blocked on a user decision or denied permission.

### Acceptance Criteria
- [ ] Identify why actual gameplay bounds place a wall at the displayed panel midpoint.
- [ ] Correct the panel-to-logical-game geometry so the full intended game area is playable.
- [ ] Add a regression through the actual layout-to-engine sizing path showing the midpoint is inside the bounds, and verify actual edges still cause Game Over.
- [ ] Run the project's quota-1 test suite.
