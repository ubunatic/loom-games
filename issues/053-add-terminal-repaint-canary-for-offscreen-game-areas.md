# 053 — Add terminal repaint canary for offscreen game areas

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Performance
**Related**:

---

## 1. Problem & Motivation
The game renderer needs a measurable way to compare terminal handling of full-screen updates when the offscreen game area ranges from small to large. In normal rendering, set the offscreen color to black once, then paint only the non-offscreen game area. Build a separate raw-terminal canary to characterize repaint behavior before applying or evaluating that strategy in the game.

## 2. Technical Specification / Findings
The canary should detect terminal dimensions, update them on `SIGWINCH`, and require a minimum 160×67 terminal. It should offer two background strategies: paint row by row with a dark-blue outside and centered light-gray 160×67 rectangle, or set the screen background to dark blue, clear, then paint that rectangle. Draw an on-screen HUD with FPS, hotkeys, and detailed timing information. Include controls for the demo and selectable clear, alternate-screen, and paint modes, with the exact paint-mode choices left open to implementation findings.

## 3. Implementation & Verification Plan
Implement the canary as a small, separate executable or demo. Provide controls to vary the offscreen area and repaint strategy, and document how to run it and interpret its timing display.

**Goal**: Deliver a usable raw-terminal canary that compares full-screen update behavior across terminal sizes and selectable clear, alternate-screen, and paint modes; verify resizing, minimum dimensions, HUD, and controls. Stop and report if a required terminal behavior or platform constraint needs a user decision or denied permission blocks completion.
