# 011 — Check snake entities against effective gameplay bounds

**Status**: Closed — resolved with renderer-aware effective bounds
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Bug
**Related**: [006 — Snake food spawning can stop at higher scores](006-snake-food-spawning-can-stop-at-higher-scores.md)

---

## 1. Problem & Motivation
Food can be placed outside the visible gameplay area or map to a terminal cell already occupied by the snake. The spec grid is logical game space; Braille and half-block modes render multiple logical positions into terminal cells. Hard-coded clipping limits can therefore disagree with both the selected renderer and a changed pane size.

## 2. Technical Specification / Findings
Derive effective logical bounds from the configured grid, the selected mode's logical-to-cell mapping, and the available pane area. Use these bounds for movement, food placement, and drawing. Food must avoid terminal cells already used by snake segments so it remains visible after rendering.

## 3. Implementation & Verification Plan
### Goal
Keep Snake entities within the effective gameplay area as the spec and pane layout change; stop and report if blocked on missing user input or denied permission.

### Acceptance Criteria
- [x] Effective logical bounds are derived from the configured grid, renderer mapping, and available pane/layout dimensions.
- [x] Food spawning and snake movement stay within effective bounds; food avoids rendered cells occupied by the snake.
- [x] Tests verify the invariants when spec, rendering mode, or pane dimensions differ from current defaults.
