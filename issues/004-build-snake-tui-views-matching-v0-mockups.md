# 004 — Build Snake TUI Views Matching v0 Mockups

**Status**: Closed — Built snake TUI views matching v0 ANSI mockups
**Priority**: P1 (High)
**Severity**: Major
**Category**: Feature
**Related**: [issues/001-implement-snake-game.md](001-implement-snake-game.md), [docs/design/v0/](file:///home/uwe/projects/loom-games/docs/design/v0/)

---

## 1. Problem & Motivation

To deliver the visual presentation designed in `docs/design/v0/`, we need `loom`-based views and canvas renderers for the three main states: Title Screen, Active Gameplay Arena, and Game Over Dialog Overlay.

## 2. Technical Specification / Findings

- Reference ANSI mockups:
  - Title Screen: `docs/design/v0/snake-title.ansi`
  - Gameplay Screen: `docs/design/v0/snake-gameplay.ansi`
  - Game Over Screen: `docs/design/v0/snake-gameover.ansi`
- **Render Components using `loom`**:
  - `TitleView`: Renders title banner, difficulty options cursor/selection, high score, and key legend.
  - `GameView`:
    - Top header bar with current score, high score, difficulty/speed.
    - Playing arena with single-line Unicode box borders (`┌─┐`, `│ │`, `└─┘`).
    - Snake drawing: Head character (`▶`, `▲`, `▼`, `◄`), Body segments (`█`), Food item (`●`).
    - Bottom keybind legend.
  - `GameOverOverlay`: Modal dialog rendered centered over the playing field displaying final score, high score, and restart/quit options.
- Visual parity test: Compare rendered output with golden ANSI mockups using `loom` ANSI/canvas comparisons.

## 3. Implementation & Verification Plan

### Goal
Implement Loom TUI render views faithfully matching the v0 visual specifications.

### Acceptance Criteria
- [ ] Views implemented for Title, Gameplay, and Game Over states.
- [ ] Colors and box borders match the v0 ANSI mockup specifications.
- [ ] Render tests verify terminal output dimensions and content parity against golden mockups.
