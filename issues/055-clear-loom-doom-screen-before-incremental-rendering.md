# 055 — Clear loom-doom screen before incremental rendering

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**:

---

## 1. Problem & Motivation
When loom-doom starts, incremental rendering can leave artifacts in offscreen areas because the initial screen contents have not been cleared.

## 2. Technical Specification / Findings
Clear the screen once at startup before incremental rendering begins.

## 3. Implementation & Verification Plan
**Goal**: Implement the one-time startup clear before incremental rendering and verify that startup leaves no offscreen artifacts, or stop and report if blocked on user input or denied permission.
