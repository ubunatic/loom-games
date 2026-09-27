# 007 — Snake v0 movement speed differs by direction

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Bug
**Related**:

---

## 1. Problem & Motivation
Snake v0 appears to move vertically about twice as fast as it moves horizontally. Terminal character cells are roughly twice as tall as they are wide, so equal grid-step timing produces unequal apparent speed on screen.

## 2. Technical Specification / Findings
Account for terminal cell aspect ratio when determining movement cadence so horizontal and vertical movement appear comparable. Exact terminal dimensions can vary; implementation details are open.

## 3. Implementation & Verification Plan
### Goal
Make Snake v0 movement appear equally fast horizontally and vertically across typical terminal cell proportions, and verify the adjusted cadence; stop and report if blocked on missing user information or denied permission.

### Acceptance Criteria
- [ ] Correct for the terminal character cell aspect ratio when choosing movement cadence.
- [ ] Verify horizontal and vertical movement have comparable apparent speed.
- [ ] Preserve responsive controls and stable gameplay timing.
