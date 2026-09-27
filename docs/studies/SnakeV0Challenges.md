---
title: Snake v0 Implementation Challenges & Retrospective
weight: 10
---

# Snake v0 Implementation Challenges & Retrospective

This study documents the key architectural decisions, technical challenges, and solutions encountered while bootstrapping the `loom-games` repository and building the inaugural **Snake v0** game with the `loom` TUI library.

---

## 1. Local Workspace vs. `GOWORK=off` Isolation

### Challenge
During initial module bootstrap and dependency wiring, we needed to balance two requirements:
1. Active local development against the unreleased sibling module `../loom`.
2. Strict CI / pre-commit verification using `make check` (`GOWORK=off go vet ./...` and `GOWORK=off go test ./...`).

When running with `GOWORK=off`, Go ignores the top-level `go.work` file and strictly adheres to `go.mod`. If `go.mod` only references the module name without a local `replace` directive, `go vet` and `go test` fail immediately due to missing remote package indices.

### Solution
- Configured a local `go.work` linking `.` and `../loom`.
- In `go.mod`, explicitly declared `replace codeberg.org/ubunatic/loom => ../loom` alongside required module declarations.
- Executed `GOWORK=off go mod tidy` to ensure `go.mod` and `go.sum` remain fully synchronized and self-consistent for isolated builds.

```mermaid
flowchart LR
    subgraph Development Mode
        GW["go.work (use . & ../loom)"] --> DevBuild["go build / test"]
    end
    subgraph Isolated Mode
        GMod["go.mod (replace ../loom)"] --> Check["GOWORK=off go test"]
    end
```

---

## 2. Decoupled Core Physics vs. TUI Rendering

### Challenge
Fast-paced interactive games like Snake require predictable collision dynamics, turn buffering, and score accounting. Coupling game logic directly into terminal drawing routines or I/O loops leads to flaky tests, timing bugs (e.g. 180-degree self-reversals caused by rapid multi-key input), and rendering artifacts.

### Solution
- **Pure State Engine (`internal/snake/engine.go`)**: Encapsulates a deterministic state machine driven solely by discrete `Tick()` invocations and `ChangeDirection()` calls.
- **Direction Reversal Guard**: Rejects instant opposite-direction requests (`DirLeft` while travelling `DirRight`).
- **Turn Buffering (`NextDirection`)**: Decouples player input registration from physics step execution, preventing multiple rapid inputs from bypassing reversal checks within a single frame tick.
- **Thread-safe Snapshots**: Renders screens exclusively from immutable `Snapshot` structs taken under mutex locks.

---

## 3. Real-Time Cadence & Event-Driven Ticker Integration

### Challenge
The `loom` TUI framework is built around an inline `Pane` event loop. While standard CLI widgets (like choice lists and text inputs) update reactively upon key or mouse events, an arcade game requires continuous autonomous progression at variable difficulty intervals (150ms, 100ms, 60ms) while remaining responsive to input.

### Solution
- Implemented `loom.Ticker` on `GameWidget` (`internal/tui/widget.go`), exposing `TickInterval() time.Duration` and `Tick(now time.Time)`.
- Dynamic interval scaling: `TickInterval()` returns positive durations (`60ms`–`150ms`) in `StateRunning` and returns `0` when paused or in title/game-over screens to halt unnecessary CPU wakeups.
- Wired `InvalidateAware` (`SetInvalidate`) to inform `loom.Pane` of state changes needing immediate redraw.
- Requested `OwnsQuit: true` via `loom.PaneRequest` to allow custom in-game bindings for `q`, `Esc`, and `Ctrl-C`.

---

## 4. Pixel-Parity TUI Rendering with ANSI Golden Specs

### Challenge
The design mockups (`docs/design/v0/*.ansi`) defined strict 72-column by 22-row layouts with specific 256-color palette indices, sharp box border glyphs, aligned headers/footers, and centered game-over dialog overlays. Small coordinate mismatches or off-by-one errors would distort the terminal layout or cause border leaks.

### Solution
- Extracted exact coordinates and styles directly from ANSI mocks into `internal/tui/views.go`:
  - Header & footer bars: FG 231/250, BG 236.
  - Playing arena: `BoxBorderStyleSharp` border at `(0, 1, 72, 20)`.
  - Snake head directional glyphs (`▲`, `▼`, `◄`, `▶`) and body segments (`█`).
  - Game Over modal dialog: Centered box at `(17, 7, 38, 6)` with background fill and dual-option action legend (`[R] Play Again`, `[Q] Quit`).
- Created visual parity tests in `internal/tui/views_test.go` checking canvas row contents against expected tokens and layouts.

---

## 5. Specification-Driven Architecture

### Challenge
Adhering to project rules requiring specs in `spec/` to act as single sources of truth with companion JSON schemas, avoiding hardcoded constants in Go application code.

### Solution
- Authored `spec/snake.yaml` with companion schema `spec/schemas/snake.schema.json`.
- Embedded specification into Go runtime via `//go:embed` in `internal/spec/spec.go`.
- Added automated schema conformance and loader tests in `internal/spec/spec_test.go`.

---

## Retrospective Summary

| Phase | Milestone | Key Outcome |
|---|---|---|
| **Phase 1** | Foundation & Tooling | Workspace, Makefile, CLI entrypoint, spec schema. |
| **Phase 2** | Core Engine | Deterministic Snake physics with 100% test coverage. |
| **Phase 3** | TUI Views | Pixel-perfect views matching v0 ANSI mockups. |
| **Phase 4** | Loop & Persistence | Loom Ticker integration, key dispatch, persistent high score. |
| **Phase 5** | Verification & Hygiene | Clean `make check`, `make install`, resolved issues. |
