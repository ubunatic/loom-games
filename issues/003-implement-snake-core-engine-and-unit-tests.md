# 003 — Implement Snake Core Engine and Unit Tests

**Status**: Closed — Implemented snake core engine with full test coverage
**Priority**: P1 (High)
**Severity**: Major
**Category**: Feature
**Related**: [issues/001-implement-snake-game.md](001-implement-snake-game.md), [issues/002-setup-go-module-and-loom-tui-foundation.md](002-setup-go-module-and-loom-tui-foundation.md)

---

## 1. Problem & Motivation

The Snake game requires a robust, deterministic game engine decoupled from rendering/I/O. Having a pure state machine and physics model makes the game logic fully testable without needing a terminal or real-time loop.

## 2. Technical Specification / Findings

- **Data Models**:
  - `Point{X, Y int}` for positions in grid coordinates.
  - `Direction` enum: `Up`, `Down`, `Left`, `Right` with opposite-direction rejection to prevent immediate 180-degree self-reversals.
  - `GameState` enum: `StateTitle`, `StateRunning`, `StatePaused`, `StateGameOver`.
  - `Difficulty` enum: `Easy` (150ms), `Normal` (100ms), `Hard` (60ms).
- **Core Engine Operations**:
  - `Game` struct encapsulating snake body slice/deque, food position, score, high score, grid dimensions (e.g. 70x18), RNG for food placement.
  - `Tick()`: Advances snake 1 step in current direction. Detects food consumption (growth + score update), wall collisions, and self-collisions.
  - `ChangeDirection(dir)`: Buffers valid next direction.
  - `SpawnFood()`: Places food on a random unoccupied cell.
  - `Reset()` / `Start(difficulty)`: Initializes game state.

## 3. Implementation & Verification Plan

### Goal
Implement pure Snake game engine logic with 100% deterministic unit test coverage.

### Acceptance Criteria
- [ ] Comprehensive unit tests for:
  - Initial state and grid setup.
  - Step advancement and snake body tracking.
  - Wall collision detection.
  - Self-collision detection.
  - Food consumption, score calculation, and growth.
  - Rejection of reverse direction inputs (e.g. Right while moving Left).
  - Food spawning on unoccupied cells only.
- [ ] `go test -v ./internal/snake/...` passes with high test coverage.
