# 006 — Snake food spawning can stop at higher scores

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Bug
**Related**:

---

## 1. Problem & Motivation
In one Snake v0 session, food stopped appearing after the score reached 90. In another session, play continued past 100, so the stopping point appears inconsistent. Without new food, the game cannot continue scoring normally.

## 2. Technical Specification / Findings
When the snake consumed food, `e.spawnFoodLocked()` was previously invoked *before* updating `e.Body = newBody`. Because `occupied` was constructed from the old `e.Body`, the newly entered head cell (where the food just was) was considered "free" and could immediately be chosen as the new food location. When this occurred, the snake's new head occupied the food cell on the same tick, rendering the food effectively hidden under the snake's head without triggering another consumption event until moving away, or creating perceived spawning stall when the snake covered it. Additionally, if all board cells were occupied, the game did not transition to `StateGameOver` or return `gameOver=true`.

Fix:
1. Update `e.Body = newBody` before calling `e.spawnFoodLocked()`.
2. Explicitly transition to `StateGameOver`, reset `Food` to `(-1, -1)`, and return `gameOver=true` when no free cells remain.

## 3. Implementation & Verification Plan
### Goal
Find and fix the condition that can prevent Snake v0 from adding food during a game, and verify food continues to spawn after repeated consumption; stop and report if reproduction or diagnosis is blocked on missing user information or denied permission.

### Acceptance Criteria
- [x] Determine why food spawning can stop during play, including the reported behavior around scores 90–100+.
- [x] Fix the cause or handle the no-free-cell case clearly so the game does not silently stall.
- [x] Verify food continues to spawn across repeated consumption and that any full-board condition is handled.

