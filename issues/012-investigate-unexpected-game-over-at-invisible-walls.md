# 012 — Investigate unexpected game over at invisible walls

**Status**: Closed — Aligned arena bounds with active game geometry; geometry regression and quota suite pass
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

### M2 — Align arena with active game geometry
**M2 Findings / Resolution**: Engine collision bounds covered the configured logical grid, but the arena layout enforced a fixed 70×18 minimum even when the active game grid occupied less space. The snake therefore reached its actual game edge while still visually halfway across the oversized arena. Removed the fixed minimums so the arena follows active game dimensions, limited only by available pane space. Added a regression through the layout geometry and retained engine collision behavior.

## 3. Implementation & Verification Plan
### Goal
Find and fix the cause of unexpected mid-game Game Over transitions, verify that they only occur on valid game-ending conditions, or stop and report if blocked on a user decision or denied permission.

### Acceptance Criteria
- [x] Identify why the arena extended beyond the active game bounds.
- [x] Align the arena dimensions with the active game geometry and available pane.
- [x] Add a regression covering dynamic game-grid dimensions and pane limits.
- [x] Run the project's quota-1 test suite.
