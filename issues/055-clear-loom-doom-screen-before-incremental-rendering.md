# 055 — Clear loom-doom screen before incremental rendering

**Status**: In Progress — implementation committed; test run blocked by pre-existing untracked probes/053/ under Quota-1 clean-tree rule
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**:

---

## 1. Problem & Motivation
When loom-doom starts, incremental rendering can leave artifacts in offscreen areas because the initial screen contents have not been cleared and painted with the configured background color. The observed clear leaves bars at the top and bottom and paints only the margins beside the game scene.

## 2. Technical Specification / Findings
Before incremental rendering begins, clear the terminal and explicitly paint every visible terminal cell with the configured `hud.info_bar.background` color, including rows above and below the game scene.

## 3. Implementation & Verification Plan
**Goal**: Paint the full terminal with the configured background before incremental rendering and verify there are no bars or offscreen artifacts, or stop and report if blocked on user input or denied permission.
