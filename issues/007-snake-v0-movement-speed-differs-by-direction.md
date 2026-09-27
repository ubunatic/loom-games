# 007 — Snake v0 movement speed differs by direction

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Bug
**Related**:

---

## 1. Problem & Motivation
Snake v0 appears to move vertically about twice as fast as it moves horizontally. Terminal character cells are roughly twice as tall as they are wide, so equal grid-step timing produces unequal apparent speed on screen.

## 2. Technical Specification / Findings
`GameWidget.TickInterval()` now adjusts tick interval dynamically based on the current movement direction:
- Horizontal movement (`DirLeft`, `DirRight`): uses the configured difficulty base interval.
- Vertical movement (`DirUp`, `DirDown`): scales the interval by 2× to account for the typical ~2:1 terminal character cell aspect ratio.

## 3. Implementation & Verification Plan
### Goal
Make Snake v0 movement appear equally fast horizontally and vertically across typical terminal cell proportions, and verify the adjusted cadence; stop and report if blocked on missing user information or denied permission.

### Acceptance Criteria
- [x] Correct for the terminal character cell aspect ratio when choosing movement cadence.
- [x] Verify horizontal and vertical movement have comparable apparent speed.
- [x] Preserve responsive controls and stable gameplay timing.

