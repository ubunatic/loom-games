# 009 — Add half-block snake rendering mode

**Status**: Closed — Implemented selectable half-block mode; S-shape and renderer geometry tests pass
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [008 — Use connected two-dot Braille snake rendering](008-use-connected-two-dot-braille-snake-rendering.md)

---

## 1. Problem & Motivation
Add a half-block drawing mode alongside the connected Braille rendering proposed in [issue 008](008-use-connected-two-dot-braille-snake-rendering.md). Half-height blocks make each snake pixel approximately square in a typical terminal, so the snake can use a simple, uniform one-pixel stroke horizontally and vertically.

## 2. Technical Specification / Findings
Use only `▀`, `▄`, and `█` to draw the snake. Treat each terminal cell as two vertically stacked half-block pixels: use `▀` or `▄` when one half is occupied, and `█` when both halves are occupied. Do not use quadrant blocks. Each half-block pixel is one snake unit thick in either direction.

Implementation findings: half-block rendering maps each logical point to its same column and half-height row, combining upper/lower occupancy into `▀`, `▄`, or `█`. The rendering mode is selectable through the Snake spec; the engine's logical dimensions remain independent. Tests verify the connected S shape and distinct Braille/half-block output geometries.

Example S-shaped snake:

```text
▀▀▀▀▀▀█
      █
      █
  █▀▀▀▀▀▀
  █
  █
  ▀▀▀▀▀▀▀
```

## 3. Implementation & Verification Plan
### Goal
Add a selectable half-block rendering mode with a connected one-half-block-thick snake, using only the specified glyphs; stop and report if blocked on missing user input or denied permission.

### Acceptance Criteria
- [x] Provide half-block rendering as an additional mode, preserving the Braille mode.
- [x] Draw occupied upper and lower halves with `▀`, `▄`, and `█` only; use `█` when both halves of a terminal cell are occupied.
- [x] Keep the snake one half-block pixel thick in both directions and avoid gaps at joins.
- [x] Verify the S-shaped example renders as one connected snake.
