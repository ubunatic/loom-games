# 019 — Add loom-doom Cobra CLI and terminal frame renderer

**Status**: Closed — Implemented loom-doom Cobra CLI and terminal SHM frame renderer with Makefile integration
**Priority**: P1 (High)
**Severity**: Normal
**Category**: Feature
**Related**: 018, 020

---

## 1. Problem & Motivation
We need a unified Cobra CLI binary `loom-doom` in `cmd/loom-doom` that manages game assets, launches Chocolate Doom with the capture shim, and streams live framebuffers to the terminal using `cati` / Loom ANSI half-block and sextant renderers.

## 2. Technical Specification / Findings
- Implement `cmd/loom-doom/main.go` with Cobra CLI structure.
- Add `internal/doom/` packages:
  - `runner.go`: Process lifecycle management for `chocolate-doom` with `LD_PRELOAD`.
  - `shm.go`: Shared memory reader mapped to `/dev/shm/loom_doom_shm`.
  - `render.go`: Terminal rendering pipeline consuming SHM frames and rendering via `cati` / Loom terminal renderer at target frame rate (default 35 FPS).
- Support flags: `--mode` (`choco`, `terminal`, `hybrid`), `--render-mode` (`half`, `quad`, `six`), `--fps`, `--wad`.

## 3. Implementation & Verification Plan
/goal Create the loom-doom Cobra command and terminal renderer, verifying end-to-end frame streaming and rendering in the terminal.

- Implement `cmd/loom-doom/main.go` and `internal/doom` runner & SHM reader.
- Integrate terminal frame display with Loom / cati rendering.
- Verify 35 FPS rendering in test harness.
