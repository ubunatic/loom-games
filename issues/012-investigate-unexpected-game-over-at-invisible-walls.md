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
Investigate the engine's effective bounds and collision transitions against the current game geometry, with particular attention to the apparent half-panel boundary. Keep the investigation in logical game coordinates; rendering modes and glyph mappings are outside this issue. Determine whether bounds are stale, incorrectly derived, or whether another transition is causing Game Over.

### M1 — Reproduce and correct the geometry failure
**Pre-Work / Required Refinements**: A read-only inspection found a plausible but unconfirmed cause: drawing recalculates logical bounds from the canvas, and `SetBounds` ends the game if any body segment no longer fits. A transiently smaller draw area could therefore cause a Game Over transition. Verify this against live layout flow and reproduce the midpoint failure before treating it as the cause. Ensure presentation sizing cannot silently shrink active logical game bounds, and retain legitimate wall-collision behavior.

## 3. Implementation & Verification Plan
### Goal
Find and fix the cause of unexpected mid-game Game Over transitions, verify that they only occur on valid game-ending conditions, or stop and report if blocked on a user decision or denied permission.

### Acceptance Criteria
- [ ] Reproduce the reported midpoint failure or identify the code path that can trigger it.
- [ ] Correct the underlying geometry/collision/state-transition defect.
- [ ] Add regression coverage showing movement across the panel midpoint remains valid when within effective game bounds, and verify legitimate wall collisions still cause Game Over.
- [ ] Run the project's quota-1 test suite.
