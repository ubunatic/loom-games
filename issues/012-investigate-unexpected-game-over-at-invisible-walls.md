# 012 — Investigate unexpected game over at invisible walls

**Status**: Open
**Priority**: P1 (High)
**Severity**: Major
**Category**: Bug
**Related**: [011 — Check snake entities against effective gameplay bounds](011-check-snake-entities-against-effective-gameplay-bounds.md)

---

## 1. Problem & Motivation
Since the recent geometry changes, the game can unexpectedly enter Game Over during a session. The player reports hitting invisible walls, including when not providing input. This disrupts normal play. The exact cause is not yet known.

## 2. Technical Specification / Findings
Investigate the engine's effective bounds and collision transitions against the current game geometry. Keep the investigation in logical game coordinates; rendering modes and glyph mappings are outside this issue. Determine whether bounds are stale, incorrectly derived, or whether another transition is causing Game Over.

## 3. Implementation & Verification Plan
### Goal
Find and fix the cause of unexpected mid-game Game Over transitions, verify that they only occur on valid game-ending conditions, or stop and report if blocked on a user decision or denied permission.

### Acceptance Criteria
- [ ] Reproduce the reported behavior or identify the code path that can trigger it.
- [ ] Correct the underlying geometry/collision/state-transition defect.
- [ ] Add regression coverage showing valid movement within effective game bounds does not cause Game Over, and verify legitimate wall collisions still do.
- [ ] Run the project's quota-1 test suite.
