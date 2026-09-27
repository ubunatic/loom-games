# 006 — Snake food spawning can stop at higher scores

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Bug
**Related**:

---

## 1. Problem & Motivation
In one Snake v0 session, food stopped appearing after the score reached 90. In another session, play continued past 100, so the stopping point appears inconsistent. Without new food, the game cannot continue scoring normally.

## 2. Technical Specification / Findings
The failure has been reported during play, but its cause and exact reproduction steps are unknown. Investigate food spawning and game state at higher scores, including whether the board can be filled or spawning can fail without recovery.

## 3. Implementation & Verification Plan
### Goal
Find and fix the condition that can prevent Snake v0 from adding food during a game, and verify food continues to spawn after repeated consumption; stop and report if reproduction or diagnosis is blocked on missing user information or denied permission.

### Acceptance Criteria
- [ ] Determine why food spawning can stop during play, including the reported behavior around scores 90–100+.
- [ ] Fix the cause or handle the no-free-cell case clearly so the game does not silently stall.
- [ ] Verify food continues to spawn across repeated consumption and that any full-board condition is handled.
