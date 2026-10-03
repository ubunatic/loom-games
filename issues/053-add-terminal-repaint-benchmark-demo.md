# 053 — Add terminal repaint benchmark demo

**Status**: Closed — standalone terminal repaint benchmark implemented and probe checks passed
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Performance
**Related**:

---

## 1. Problem & Motivation
Terminal applications need a small, reproducible way to compare how different terminals handle full-screen updates as the painted region and surrounding offscreen area change. Provide a standalone raw-terminal demo that makes these repaint strategies easy to observe and time.

## 2. Technical Specification / Findings
The demo should live under this repository's `probes/` directory, while remaining independent of the game runtime. Detect terminal dimensions and update them on `SIGWINCH`; require a minimum 160×67 terminal. Offer two background strategies: paint row by row with a dark-blue outside and centered light-gray 160×67 rectangle, or set the screen background to dark blue, clear, then paint that rectangle. Draw an on-screen HUD with FPS, hotkeys, and detailed timing information. Include controls for the demo and selectable clear, alternate-screen, and paint modes, with the exact paint-mode choices left open to implementation findings.

## 3. Implementation & Verification Plan
Implement the demo as a small, self-contained probe under `probes/`. Provide controls to vary the offscreen area and repaint strategy, and document how to run it and interpret its timing display.

**Goal**: Deliver a usable standalone raw-terminal benchmark under `probes/` that compares full-screen update behavior across terminal sizes and selectable clear, alternate-screen, and paint modes; verify resizing, minimum dimensions, HUD, and controls. Stop and report if a required terminal behavior or platform constraint needs a user decision or denied permission blocks completion.
