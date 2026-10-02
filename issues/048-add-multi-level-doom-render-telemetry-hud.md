# 048 — Add multi-level Doom render telemetry HUD

**Status**: Closed — Implemented and verified
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Feature
**Related**: 037 (Doom HUD), 040 (Doom rendering performance), `docs/perf/2026-03-07-incremental-rendering.md`

---

/goal Add a three-state F12 HUD cycle with detailed render telemetry and an immediate Shift-F12 hide shortcut; verify the displayed metrics and state transitions, or stop and report when blocked on a user decision or denied permission.

## 1. Problem & Motivation

The Doom TUI HUD should make rendering performance and end-to-end input latency easier to understand while playing. The current HUD does not show how much of each frame changed, whether rows are rendered incrementally or fully, or where time is spent from input through terminal output.

## 2. Technical Specification / Findings

F12 cycles **no HUD → simple HUD → full HUD → no HUD**. The simple HUD retains the current at-a-glance information. The full HUD adds frame diff percentage, rendering mode (`full` or `incremental`), and pipeline timing from input through framebuffer capture, Go processing, rendering, and terminal output. Add a keybind to switch between incremental and full rendering, and show it in the HUD controls. Shift-F12 hides the HUD immediately from either visible state.

Frame diff is measured as the percentage of terminal rows whose emitted content differs from the preceding frame. Input-to-framebuffer timing latches the first framebuffer timestamp at or after a new input timestamp, so idle frames do not inflate the sample. Pipeline output timing ends when the terminal write returns; physical display presentation is not observable through this interface. Framebuffer-to-Go timing uses the shared monotonic timestamp and the Go sample time.

## 3. Implementation & Verification Plan

- Define and display useful frame-diff and pipeline timing measurements using available timestamps; identify any stage that cannot be measured accurately.
- Verify F12 cycles through all three states and Shift-F12 hides the HUD immediately.
- Verify full and incremental rendering are labeled correctly and timing values update during play.
