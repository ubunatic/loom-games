# 049 — Investigate Doom framebuffer texture leakage across surfaces

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Major
**Category**: Bug
**Related**: 048 (render telemetry and render-mode controls), 018 (Doom shared-memory frame capture)

---

## 1. Problem & Motivation
A gameplay capture showed the poison-water texture appearing over a neighboring wall surface. The corruption persisted while the player stood still and the game continued running; the leaked texture itself animated in sync with the scene. Switching render modes with F11 had no visible effect on the artifact.

This may originate in Doom's captured framebuffer or pixel/buffer reading, before terminal rendering. The responsible layer is unknown and needs investigation.

## 2. Technical Specification / Findings
- User report and screenshot: poison-water texture colors/pattern leak into the adjacent wall.
- The artifact remained stable in location while the scene and leaked texture animated normally.
- F11 render-mode switching did not clear or change the artifact.
- No independent reproduction or root cause is known yet. Check capture dimensions, pixel format/stride, shared-buffer synchronization, and downstream pixel-to-cell conversion as evidence suggests.

## 3. Implementation & Verification Plan
- Reproduce the artifact and identify the first pipeline stage where captured pixels diverge from the game image.
- Fix the responsible layer and add a regression check using a representative frame or buffer fixture.
- Verify the artifact is gone during live gameplay in the affected scene and that render-mode switching still behaves as expected.

/goal Find and fix the source of the Doom texture leakage, with a regression check and live verification that the wall renders correctly; stop and report if blocked on a user decision or denied permission.
