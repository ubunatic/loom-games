# 023 — Tune loom-doom scaling grid with safe multiples and mode-dependent downscaling

**Status**: Closed — Implemented safe multiples, mode-dependent downscaling, and centered pillarbox padding with unit tests
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature
**Related**: 018, 019, 022

---

## 1. Problem & Motivation
Arbitrary terminal resizing currently stretches or leaves uneven sub-pixel mappings, artifacts, or unpadded margin bleed. Doom's native 320×200/320×240 framebuffer needs mode-dependent scaling:
- High-resolution terminal windows can achieve 1:1 or integer ratio pixel-to-subpixel mappings ("safe multiples").
- Smaller/arbitrary terminal windows need clean downscaling (e.g. bilinear/area-averaged) that maps cleanly to cell dimensions with proper letterbox padding and transparency handling.

## 2. Technical Specification / Findings
Implement structured scaling profiles for `loom-doom`:

1. **Safe Multiples for High-Res Viewports**:
   - **Half-block mode (1 cell = 1×2 subpixels)**: 320 horizontal source pixels map 1:1 to 160 terminal columns (and 200/240 vertical pixels to 100/120 terminal rows). When 160–200 columns are available, prefer snapping to the "160 safe mode".
   - **Quadrant mode (1 cell = 2×2 subpixels)**: 320 horizontal source pixels map 1:1 to 160 columns (or 80 columns for 4×4 blocks).
   - **Sextant mode (1 cell = 2×3 subpixels)**: 320 horizontal source pixels map 1:1 to 160 columns, 200/240 vertical pixels map to 67/80 rows.

2. **Scaled Mode for Low-Res / Arbitrary Viewports**:
   - Scale down source image with area-averaging/bilinear downscale before glyph mapping (e.g. 320×240 downscaled to 100×75px for 100 columns in half-block -> rendered as 100×38 cells, handling bottom row partial transparency).
   - Define canonical "safe" modes for render targets: `half`, `quad`, and `six`.

3. **Letterbox & Pillarbox Margin Clearing**:
   - Center the scaled grid horizontally and vertically within the available terminal dimensions.
   - Explicitly clear and pad unused margin cells with black background space to eliminate offscreen artifact bleed.

## 3. Implementation & Verification Plan
/goal Implement safe-multiple grid snapping, mode-dependent downscaling, and pillarbox/letterbox margin padding in loom-doom, or stop and report when blocked on user input or a denied permission.

- Implement safe-multiple viewport calculation logic in `internal/doom/render.go`.
- Add bilinear/area-averaging downscale pipeline for non-integer scaling ratios.
- Center render output and pad borders with black cells to eliminate right/bottom margin artifacts.
- Verify scaling profiles across different terminal dimensions (e.g. 80x24, 120x40, 160x100, 200x120) with unit tests.
