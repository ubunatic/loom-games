# 053 — Add terminal repaint benchmark demo

**Status**: Closed — standalone repaint benchmark supports full and incremental painting, tunable modes, animations, resizing, and HUD metrics
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Performance
**Related**:

---

## 1. Problem & Motivation
Terminal applications need a small, reproducible way to compare how different terminals handle full-screen updates as the painted region and surrounding offscreen area change. Provide a standalone raw-terminal demo that makes these repaint strategies easy to observe and time.

## 2. Technical Specification / Findings
The demo lives under this repository's `probes/` directory and is independent of the game runtime. It detects terminal dimensions and updates on `SIGWINCH`, shrinking its preferred 160×67 area to fit. It offers row-fill or background-plus-clear painting, full-frame and incremental row output, and tunable paint, background, clear, incremental, and alternate-screen modes. The HUD reports cumulative FPS and averages, one-second compose/write and incremental-row averages, maximum write time, and frame size. Animations are selected from a shared registry and held fixed during tuning.

## 3. Implementation & Verification Plan
Implement the demo as a small, self-contained probe under `probes/`. Provide controls and CLI options to vary the offscreen area and repaint strategy, and document how to run it and interpret its timing display. Clear once on resize even when per-frame clear is disabled; support small terminals by clamping the preferred demo area. Keep animation option handling registry-based.

**Goal**: Deliver a usable standalone raw-terminal benchmark under `probes/` that compares full-screen update behavior across terminal sizes and selectable clear, alternate-screen, paint, and incremental modes; verify resizing, size clamping, HUD, and controls. Stop and report if a required terminal behavior or platform constraint needs a user decision or denied permission blocks completion.
