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
- Reproduced at the same location in Chocolate Doom today (2026-10-02), independent of Loom's rendering pipeline.
- This points to an issue in Doom's core engine/game behavior rather than Loom's framebuffer capture or terminal renderer. The precise core cause remains unknown.
- Keep this investigation open; consider filing an upstream Doom/Chocolate Doom issue once the affected map/location and reproduction steps are documented.

## 3. Implementation & Verification Plan
- Document the exact map/location and steps needed to reproduce the artifact in Chocolate Doom.
- Compare against another Doom-compatible engine or inspect the core renderer to determine whether this is a known map/engine artifact.
- If confirmed as a core engine issue, prepare an upstream report; retain Loom's capture evidence for reference.
- Revisit Loom-side capture or rendering only if further evidence identifies a separate pipeline defect.

/goal Find and fix the source of the Doom texture leakage, with a regression check and live verification that the wall renders correctly; stop and report if blocked on a user decision or denied permission.
