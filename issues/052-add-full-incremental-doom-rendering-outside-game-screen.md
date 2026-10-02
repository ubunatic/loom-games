# 052 — Add full-incremental Doom rendering outside game screen

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Performance
**Related**: 040 (Doom rendering performance), 048 (Doom render telemetry)

---

/goal Add a full-incremental render mode that avoids painting terminal cells outside the game screen; verify resized terminals with varying margins, or stop and report if blocked on a user decision or denied permission.

## 1. Problem & Motivation
When the terminal is larger than the Doom game screen, Loom Doom paints the surrounding black margin on every frame. Resizing to show more margin lowers frame rate even though those cells do not need to be redrawn.

## 2. Technical Specification / Findings
Add a full-incremental rendering mode that limits frame painting to the game-screen area and leaves cells outside that area untouched. Determine the mode's interaction with existing full/incremental controls and terminal resize handling during implementation.

## 3. Implementation & Verification Plan
- Implement the mode and expose its selection through the existing Doom render-mode controls.
- Verify that resizing the terminal to increase the surrounding margins does not cause those outside cells to be repainted each frame, while the game screen remains correct.
- Compare frame-rate behavior with small and large margins using existing render telemetry.

Stop and report if the intended boundary or interaction with existing render modes requires a user decision.
