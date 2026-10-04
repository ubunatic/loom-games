# 055 — Clear loom-doom screen before incremental rendering

**Status**: In Progress — implementation committed; test run blocked by pre-existing untracked probes/053/ under Quota-1 clean-tree rule
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**:

---

## 1. Problem & Motivation
When loom-doom starts, incremental rendering can leave artifacts in offscreen areas because the initial screen contents have not been cleared and painted with the configured background color.

## 2. Technical Specification / Findings
Before incremental rendering begins, clear the terminal and explicitly paint its cells with the configured `hud.info_bar.background` color.

## 3. Implementation & Verification Plan
**Goal**: Paint the terminal with the configured background before incremental rendering and verify that startup leaves no offscreen artifacts, or stop and report if blocked on user input or denied permission.
