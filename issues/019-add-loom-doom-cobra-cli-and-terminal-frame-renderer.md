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

## 4. Implementation & Verification

Completed in `4ac7f64`, following the initial CLI/Makefile milestone `5db9789`.

- Launch the producer before opening SHM, retry initialization, and stop rendering
  when the child exits. Cancellation sends SIGTERM to the child process group,
  escalates to SIGKILL after two seconds, and waits to reap the process.
- Resolve the preload shim to an absolute path and validate explicit IWAD paths.
- Copy only stable, initialized seqlock frames; reject malformed dimensions,
  pitch, and format without reading outside the mapping.
- Use cati half-block, quadrant, and sextant renderers with Loom's raw screen;
  scale the complete framebuffer to fit current terminal dimensions.
- All modes launch and capture Doom; `terminal` uses SDL dummy/software drivers.
  Terminal keyboard/mouse translation remains scoped to Issue 020.
- Adapt Snake's event handlers to the current local Loom interface. Make its
  color-composition test independent of the environment's terminal color profile.

Verification on 2026-09-30:

- `go vet ./...` passed.
- `harnez exec --quota-1 -- go test ./internal/doom/... ./...` passed, including
  deterministic changed-sequence checks, malformed headers, renderer bounds and
  colors, and forced cleanup of a child ignoring SIGTERM.
- `make build`, `make install`, and `loom-doom --help` passed.
- An SDL producer probe launched by the CLI through the real preload shim
  streamed 34 ANSI frames in 1.04 seconds with `--fps=35`.
- Live SIGINT and SIGTERM checks stopped the renderer and reaped the child.
- A nonexistent explicit IWAD returns an immediate readable error.
- A playable Chocolate Doom session was not verified because no IWAD was
  available; the live probe verifies SDL capture through SHM to terminal output.
