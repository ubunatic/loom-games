# 056 — Add optional average scene color for offscreen area

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**:

---

## 1. Problem & Motivation
The offscreen area can be visually disconnected from the game scene. An optional average scene color would make it blend with the current scene.

## 2. Technical Specification / Findings
Compute the average scene color and apply it to the offscreen area. Make the behavior optional, enableable through a CLI flag and toggleable with a HUD key.

## 3. Implementation & Verification Plan
**Goal**: Implement and verify the optional average-color offscreen treatment, controllable by both a CLI flag and a HUD key, or stop and report if blocked on user input or denied permission.
