# 001 — Implement Snake Game

**Status**: Closed — Completed snake v0 implementation
**Priority**: P1 (High)
**Severity**: Major
**Category**: Feature
**Related**: [loom](../loom)

---

## 1. Problem & Motivation

This repository serves as a showcase and collection of terminal games built using the `loom` TUI library (`../loom`). As our inaugural game, we want to implement classic Snake to validate `loom`'s real-time rendering, event loops/cadence, input handling, and canvas drawing capabilities in interactive game scenarios.

## 2. Technical Specification / Findings

- **Engine & Framework**: Go with `loom` TUI library (`../loom`).
- **Core Game Mechanics**:
  - Grid-based game area with configurable or responsive dimensions.
  - Snake represented by a body queue/slice moving in cardinal directions (Up, Down, Left, Right).
  - Food spawning randomly on unoccupied cells.
  - Score tracking and display (current score, high score).
  - Collision detection with walls and self-collision causing Game Over.
  - Game loop driven by a cadence/ticker timer with speed adjustments.
  - Controls: Arrow keys / WASD / Vim navigation (`hjkl`), Pause (`p` / Space), Restart (`r`), Quit (`q` / Esc / Ctrl+C).
  - Clean UI presentation leveraging `loom` views, styled canvas, and border styling.

## 3. Implementation & Verification Plan

### Goal
Implement a playable, robust Snake game in Go using `loom` with responsive controls, collision detection, score tracking, and clean terminal rendering.

### Acceptance Criteria
- [ ] Working executable / command to launch the Snake game.
- [ ] Smooth real-time movement and responsive direction controls (Arrow keys, WASD, HJKL).
- [ ] Food generation, score incrementing, and snake elongation upon eating food.
- [ ] Proper Game Over handling on wall or self-collision with option to restart or quit.
- [ ] Pause and resume functionality.
- [ ] Unit tests covering core game logic (movement, collision detection, food placement, score).
- [ ] Clean integration with `loom` TUI and passing `make check`.
