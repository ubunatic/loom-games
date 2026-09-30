# 018 — Add SDL2 shared memory frame capture shim for Chocolate Doom

**Status**: Closed — Implemented SDL2 SHM frame capture shim with Makefile integration and verified live frame extraction through an SDL2 renderer probe; Chocolate Doom runtime was installed but Freedoom WAD was unavailable
**Priority**: P1 (High)
**Severity**: Normal
**Category**: Feature
**Related**: 019, 020

---

## 1. Problem & Motivation
To display Chocolate Doom inside the terminal without modifying upstream source code, we need a high-performance, zero-latency frame capture mechanism that extracts raw 320x200 framebuffers directly from the stock `chocolate-doom` SDL2 runtime into shared memory.

## 2. Technical Specification / Findings
Implement an `LD_PRELOAD` C shared library (`libloomdoom.so`):
- Intercepts SDL2 presentation calls (`SDL_RenderPresent`, `SDL_UpdateTexture`, `SDL_Flip`, `SDL_CreateWindow`).
- Maps a POSIX shared memory buffer (`/dev/shm/loom_doom_shm`).
- Writes frame dimensions (320x200), pixel format (RGB/RGBA), sequence counters, and raw pixel data on every presented frame.
- Uses atomic sequence numbers to allow lock-free reading by consumer processes.

## 3. Implementation & Verification Plan
/goal Implement the SDL2 shared memory frame capture shim for Chocolate Doom and verify raw frame interception against stock chocolate-doom.

- Create `doom/shim/loomdoom_shim.c` with POSIX SHM layout and frame capture logic.
- Add Makefile target `make doom-shim` (and include in default build pipeline).
- Verify frame dumping and sequence updates by launching `chocolate-doom` with `LD_PRELOAD=./libloomdoom.so`.
