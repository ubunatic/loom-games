# 028 — Tune safe mode grid geometry: 160 horizontal cells maps to 50 vertical cells for visual aspect ratio

**Status**: Closed — Implemented safe 80x25, 160x50 and 320x100 cell grids; full checks pass
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature
**Related**: 023, 025

---

## 1. Problem & Motivation
Terminal character cells have a ~1:2 (width:height) visual aspect ratio. 

Previously, Safe Mode erroneously required 100 vertical cells for 160 horizontal cells, confusing pixel count with cell count. When reducing horizontal resolution from 320px to 160px (in half-block mode), vertical resolution scales proportionally to 100px. Because half-block cells contain 2 vertical sub-pixels, 100px requires only **50 vertical cells** ($H_c = 100 / 2 = 50$).

The available width determines if we aim for Safe Mode ($W_c = 160$), and the required cell height follows naturally to preserve the visual screen aspect ratio: **50 vertical cells** ($H_c = 50$).

## 2. Technical Specification / Findings

### A. Safe Mode Cell Geometry ($W_c = 160, H_c = 50$)
When terminal width $\ge 160$ and height $\ge 50$ (+ status bar rows):
- **Half-block mode (`1x2` subpixels/cell)**:
  - Resolution: $160\text{px} \times 100\text{px}$
  - Cell Grid: **$160\text{ cols} \times 50\text{ rows}$**
- **Quadrant mode (`2x2` subpixels/cell)**:
  - Resolution: $320\text{px} \times 100\text{px}$
  - Cell Grid: **$160\text{ cols} \times 50\text{ rows}$**
- **Sextant mode (`2x3` subpixels/cell)**:
  - Resolution: $320\text{px} \times 150\text{px}$
  - Cell Grid: **$160\text{ cols} \times 50\text{ rows}$**

### B. Proportional Scaling
- The width determines whether Safe Mode is chosen ($160$ columns).
- When safe mode is active, the height in cells is fixed at **50 rows**, preserving the visual 16:10 / 4:3 display aspect ratio across all render modes.
- On terminals such as $169\times 53$ or $169\times 67$, Safe Mode activates immediately and selects **$160\times 50\text{ cells}$** with clean centered letterbox/pillarbox margins.

## 3. Implementation & Verification Plan
/goal Update fitViewport and scaleFrame in internal/doom/render.go to map 160 horizontal cells to 50 vertical cells in safe mode, verified by unit tests across half, quad, and six modes, or stop and report when blocked on user input or a denied permission.

- Update `fitViewport` in `internal/doom/render.go` so 160 safe columns maps to 50 rows ($160\times 100\text{px}$ in half, $320\times 100\text{px}$ in quad, $320\times 150\text{px}$ in six).
- Update unit tests in `internal/doom/render_test.go` to assert $160\times 50\text{ cells}$ selection on $169\times 53$, $169\times 67$, and $160\times 52$ viewports.
- Run full test suite: `go test ./...` and `make check`.
