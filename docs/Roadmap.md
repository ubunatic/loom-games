# Roadmap

## Product Value Axis

**Loom Games** is a showcase collection of playable terminal arcade games built using the `loom` TUI library. Our inaugural release focuses on delivering a flawless **Snake v0** ([issues/001-implement-snake-game.md](../issues/001-implement-snake-game.md)), demonstrating real-time rendering, robust input handling, and clean terminal lifecycle management.

## Now

Focus on establishing the technical foundation and deterministic game logic.

- **Setup Go Module and Loom TUI Foundation** ([issues/002-setup-go-module-and-loom-tui-foundation.md](../issues/002-setup-go-module-and-loom-tui-foundation.md))
  - *Dependencies*: None
  - *Value*: Unblocks development by configuring the Go workspace, Cobra CLI skeleton, and build infrastructure.
- **Implement Snake Core Engine and Unit Tests** ([issues/003-implement-snake-core-engine-and-unit-tests.md](../issues/003-implement-snake-core-engine-and-unit-tests.md))
  - *Dependencies*: 002
  - *Value*: Delivers a rock-solid, fully testable game state machine decoupled from rendering complexities.

## Next

Focus on visual presentation and end-to-end integration.

- **Build Snake TUI Views Matching v0 Mockups** ([issues/004-build-snake-tui-views-matching-v0-mockups.md](../issues/004-build-snake-tui-views-matching-v0-mockups.md))
  - *Dependencies*: 002
  - *Value*: Brings the game to life visually with 1:1 parity to design mockups using the `loom` library.
- **Integrate Game Loop, Input Handling, and End-to-End Playability** ([issues/005-integrate-game-loop-input-handling-and-end-to-end-playability.md](../issues/005-integrate-game-loop-input-handling-and-end-to-end-playability.md))
  - *Dependencies*: 003, 004
  - *Value*: Wires the logic and views together, completing the Snake v0 Epic (001) with responsive controls and high score persistence.

## Later

Future expansions for the Loom Games showcase.

- **New Arcade Titles**: Expand the collection with classics like Tetris or Pong to further stress-test `loom`.
- **Global Leaderboards**: Network-backed high score tracking across user sessions.
- **Advanced TUI Capabilities**: Explore animations and broader terminal emulator compatibility.
