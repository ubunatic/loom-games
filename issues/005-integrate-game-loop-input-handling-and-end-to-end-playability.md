# 005 — Integrate Game Loop, Input Handling, and End-to-End Playability

**Status**: Closed — Integrated game loop, input handling, and end-to-end playability
**Priority**: P1 (High)
**Severity**: Major
**Category**: Feature
**Related**: [issues/001-implement-snake-game.md](001-implement-snake-game.md), [issues/003-implement-snake-core-engine-and-unit-tests.md](003-implement-snake-core-engine-and-unit-tests.md), [issues/004-build-snake-tui-views-matching-v0-mockups.md](004-build-snake-tui-views-matching-v0-mockups.md)

---

## 1. Problem & Motivation

With the core engine (Issue 003) and TUI views (Issue 004) in place, we need to wire together keyboard input handling, the `loom` cadence/ticker event loop, state transitions, high score persistence, and terminal lifecycle management into a complete, playable game executable.

## 2. Technical Specification / Findings

- **Input Controller**:
  - Arrow keys (`↑`, `↓`, `←`, `→`), WASD (`w`, `a`, `s`, `d`), Vim keys (`h`, `j`, `k`, `l`) for direction control.
  - Number keys (`1`, `2`, `3`) for difficulty on the Title screen.
  - `Space` / `Enter` for Start and Pause/Resume.
  - `r` / `R` for Restarting from Game Over or during play.
  - `q` / `Q` / `Esc` / `Ctrl+C` for graceful Quit.
- **Cadence & Ticker**:
  - Integrate `loom` cadence timer for regular tick updates at selected difficulty speed (150ms / 100ms / 60ms).
  - Pause stops cadence ticks; Resume restores them.
- **Persistence**:
  - Persist local high score across game sessions (e.g. `~/.config/loom-games/snake.json` or local high score file).
- **Graceful Lifecycle**:
  - Raw terminal mode entry and exit restoring terminal state cleanly on exit or SIGINT.

## 3. Implementation & Verification Plan

### Goal
Deliver an end-to-end playable Snake game executable in `loom-games` satisfying all v0 acceptance criteria.

### Acceptance Criteria
- [ ] `./snake` launches into the Title screen.
- [ ] Starting the game enters active gameplay with responsive controls and smooth cadence ticks.
- [ ] Pausing freezes ticks and updates UI status; unpausing resumes cleanly.
- [ ] Colliding triggers Game Over dialog with Restart (`r`) and Quit (`q`) working properly.
- [ ] High score persists across game restarts and sessions.
- [ ] Passing all unit and integration tests under `make check`.
