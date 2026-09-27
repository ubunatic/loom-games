# 011 — Check snake entities against effective gameplay bounds

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Bug
**Related**: [006 — Snake food spawning can stop at higher scores](006-snake-food-spawning-can-stop-at-higher-scores.md)

---

## 1. Problem & Motivation
Food can be placed on a grid cell that the gameplay pane cannot display. The recent fix aligned the configured grid height with the current v0 layout, but future spec or layout changes could recreate this mismatch. Similar out-of-bounds entities can make gameplay appear stuck or inconsistent.

## 2. Technical Specification / Findings
Add game invariants that validate entities against the bounds where gameplay can actually render and move. Derive those effective bounds from the active spec and pane/layout dimensions rather than duplicating fixed width or height assumptions in checks. Apply the invariants to food placement and snake movement, and cover changed spec/layout dimensions.

## 3. Implementation & Verification Plan
### Goal
Keep Snake entities within the effective gameplay area as the spec and pane layout change; stop and report if blocked on missing user input or denied permission.

### Acceptance Criteria
- [ ] Effective playable bounds are derived from the configured grid and available pane/layout dimensions.
- [ ] Food spawning and snake movement cannot place entities outside those bounds.
- [ ] Tests verify the invariants when spec or pane dimensions differ from current defaults.
