# 034 — Embed libloomdoom.so and required assets in binary for standalone execution outside repo

**Status**: Closed — Embedded libloomdoom.so into loom-doom binary with automatic cache extraction and fallback order
**Priority**: P1 (High)
**Severity**: Normal
**Category**: Feature / Portability
**Related**: 018, 019, 027

---

## 1. Problem & Motivation
Currently, `loom-doom` defaults to looking for the capture shim at `./libloomdoom.so` in the current working directory. 

When `loom-doom` is installed globally or to `$PATH` (e.g. `~/.local/bin/loom-doom`) and executed from outside the repository directory, launching fails unless the user is inside `loom-games/` or manually builds and passes `--shim ./libloomdoom.so`.

To provide a true standalone single-binary CLI experience, `libloomdoom.so` (and any required helper assets) should be bundled or embedded directly into `loom-doom` so it can be executed from any directory seamlessly.

## 2. Technical Specification
- **Embedded Capture Shim**:
  - Embed compiled `libloomdoom.so` (or provide automated build extraction via `//go:embed`) into the Go binary.
  - On launch, if an explicit `--shim` or `LOOM_DOOM_SHIM` is not provided:
    1. Check for a matching cached shim in `$XDG_CACHE_HOME/loom-doom/` (or `~/.cache/loom-doom/libloomdoom.so` or `/tmp/`).
    2. If missing or checksum/timestamp differs, extract the embedded `libloomdoom.so` automatically.
    3. Use the extracted library for `LD_PRELOAD`.
- **Lookup Fallback Order**:
  1. `--shim <path>` flag.
  2. `LOOM_DOOM_SHIM` environment variable.
  3. Local `./libloomdoom.so` if running in development workspace.
  4. Embedded extraction in user cache directory (`$XDG_CACHE_HOME/loom-doom/libloomdoom.so`).

## 3. Definition of Done & Goal
/goal Embed libloomdoom.so into loom-doom so the binary executes standalone from any directory outside the repo without manual shim flags, verified by automated unit and out-of-tree execution tests, or stop and report when blocked on user input or a denied permission.
