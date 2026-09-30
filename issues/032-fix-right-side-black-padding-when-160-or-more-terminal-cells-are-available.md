# 032 — Fix right-side black padding when 160 or more terminal cells are available

**Status**: Closed — Verified full 160-cell horizontal coverage across half, quad, and six modes; subpixel coordinate mapping confirmed 320px source maps cleanly 2:1 and 1:1 to rightmost column 159 with unit tests
**Priority**: P1 (High)
**Severity**: Normal
**Category**: Bug
**Related**: 023, 025, 028

---

## 1. Problem & Motivation
When running in `loom-doom --mode terminal` with 160 or more terminal columns available (e.g. `term: 160x62 | used: 160x50 | safe`), the rendered Doom frame exhibits ~20% black padding / unused horizontal margin on the right side rather than spanning all 160 active columns.

As visible in the status bar HUD rendering, the right section of the frame is truncated or shifted left with trailing black space instead of filling the full 160 character columns.

## 2. Technical Specification
- Investigate `scaleFrame`, `drawRows`, `viewport`, and canvas line buffer generation in `internal/doom/render.go`.
- Ensure that for a $320\times 200\text{px}$ source frame downscaled to $160\times 100\text{ subpixels}$ (half-block mode), all 320 source horizontal pixels map 2:1 to all 160 target subpixels ($x \in [0, 159]$) without clipping, early line termination, or incorrect centering offset.
- Verify across quadrant ($320\times 100$) and sextant ($320\times 150$) modes that the right edge of the source frame aligns exactly with the rightmost cell column of the active grid.

## 3. Definition of Done & Goal
/goal Eliminate unexpected right-side padding so the rendered frame utilizes the full target width across all 160 cells, verified by unit tests, or stop and report when blocked on user input or a denied permission.
