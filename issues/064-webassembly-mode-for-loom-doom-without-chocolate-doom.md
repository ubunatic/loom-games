# 064 — WebAssembly mode for loom-doom without Chocolate Doom

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [LoomDoom](../docs/LoomDoom.md), [doom/README.md](../doom/README.md), [065](065-verify-and-document-key-up-handling-across-terminals-kitty-keyboard-protocol-and-fallback.md), study `docs/studies/2026-10-05-pi-doom-research.md` (in progress), https://github.com/badlogic/pi-doom

---

## 1. Goal

/goal `loom-doom` gets a mode that runs Doom from an embedded WebAssembly build, so a user needs
only the binary and a legally obtained IWAD: no Chocolate Doom, SDL, compositor or `LD_PRELOAD`
shim. Frames go through the existing half-block, quadrant and sextant renderers, and input through
the existing terminal input translator. Stop and report when blocked on an owner decision (engine,
runtime, licensing) or a denied permission.

## 2. Motivation

Today loom-doom needs a native Chocolate Doom, SDL, a compositor surface and a preload shim
([LoomDoom](../docs/LoomDoom.md)). Pi's Doom plugin (`badlogic/pi-doom`) shows a lighter path:
`doomgeneric` compiled to WebAssembly with Emscripten, a small platform adapter that exposes the
framebuffer and a key queue, ticked at 35 FPS and drawn as `▀` half-block cells. It has no sound.

## 3. Open Questions (record answers here)

- **Engine:** `doomgeneric` (as pi-doom) or another port; its license (GPL) and how it fits this
  repo's licensing and REUSE setup.
- **Runtime:** a pure-Go WASM runtime (e.g. wazero) keeps the single Go binary; measure whether it
  holds 35 FPS with the sextant renderer. Building with WASI instead of Emscripten may avoid JS glue.
- **Build:** commit the `.wasm` (size, LFS) or build it in `make`; reproducibility.
- **IWAD:** no game data is bundled (see [TestedTerminals](../docs/TestedTerminals.md)); keep the
  same IWAD lookup as the native mode; Freedoom as a default to consider.
- **Scope:** sound stays out of scope unless cheap; mouse may stay terminal-only.

## 4. Verification

- `loom-doom --mode wasm` (name to decide) runs on a machine with no Chocolate Doom installed.
- All three renderers work; frame rate is measured against native mode and recorded.
- Key handling matches terminal mode (issue 065).
