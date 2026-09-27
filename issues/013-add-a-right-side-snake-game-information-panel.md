# 013 — Add a right-side Snake game information panel

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: Snake TUI layout and rendering-mode work

---

## 1. Problem & Motivation

The Snake screen has unused space to the right of the game arena. Use it for a
compact information panel so gameplay state can be shown without reducing the
arena.

## 2. Technical Specification / Findings

The panel belongs to the in-game view beside the arena. It must preserve the
existing responsive layout when the terminal cannot accommodate a side panel.

## 3. Implementation & Verification Plan

/goal Add a responsive right-side Snake information panel, beginning with a
visible placeholder and then showing the captured movement direction and useful
game state; verify it fits beside the arena without shrinking it, or stop and
report if terminal-layout constraints require a user decision.

### M1 — Placeholder panel

Add a small dummy panel in the available right-side space during gameplay.

### M2 — Captured direction

Show the current direction captured from the most recent direction key press.

### M3 — Additional game information

Add other relevant game information to the panel, chosen from the state already
available to the game.
