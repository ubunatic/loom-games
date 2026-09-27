# 002 — Setup Go Module and Loom TUI Foundation

**Status**: Closed — Setup Go module, go.work, and loom TUI foundation
**Priority**: P1 (High)
**Severity**: Major
**Category**: Infrastructure
**Related**: [issues/001-implement-snake-game.md](001-implement-snake-game.md), [../loom](../loom)

---

## 1. Problem & Motivation

Before developing game components, the repository requires a properly configured Go module, local `go.work` workspace setup linking to the sibling `../loom` library, build targets in the `Makefile`, and a clean CLI entrypoint for launching games.

## 2. Technical Specification / Findings

- Initialize `go.mod` for `github.com/uwe/loom-games` (or local module name `loom-games`).
- Setup `go.work` linking `.` and `../loom` for local development.
- Configure `Makefile` build/run/test targets to support the game binary (`BINARY := snake` or multi-game launcher).
- Implement Cobra-based CLI structure in `cmd/` with help, version, and default run command.

## 3. Implementation & Verification Plan

### Goal
Establish the Go build infrastructure, workspace links to `../loom`, and runnable CLI skeleton.

### Acceptance Criteria
- [ ] Valid `go.mod` and `go.work` configured with local `../loom` module.
- [ ] `make build` compiles without errors.
- [ ] `make check` (`go vet` and `go test`) passes cleanly under `GOWORK=off` and workspace modes.
- [ ] CLI runs `./snake --help` showing usage and available flags.
