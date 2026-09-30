# 026 — Add monochrome dithered and grayscale color modes with c cycle hotkey

**Status**: Closed — Implemented grayscale and dithered monochrome color modes with c hotkey and CLI flag support
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Feature
**Related**: 019, 022, 025

---

## 1. Problem & Motivation
Terminal aesthetics and retro hardware nostalgia make monochrome and grayscale filters an enjoyable way to experience Doom in the terminal. Adding stylized color palettes allows players to experience:
- High-contrast 1-bit Black & White with spatial dithering (classic Macintosh / GameBoy / 1-bit CRT look).
- Smooth 256-step grayscale true-color rendering.
- 16-shade quantized retro grayscale (classic monochrome monitors).

## 2. Technical Specification / Findings

### A. Color Palette Modes
Implement a color post-processing step in `internal/doom/render.go`:
1. **`truecolor` (Default)**: Full 24-bit RGB true-color ANSI.
2. **`gray256`**: 256-level linear luminance conversion ($Y = 0.299R + 0.587G + 0.114B$).
3. **`gray16`**: 16-step quantized luminance ramp.
4. **`mono` (1-bit Dithered)**: 1-bit black & white using Floyd-Steinberg or ordered Bayer matrix error-diffusion dithering.

### B. Interactive Controls & CLI Flags
- **`c` / `C`**: Interactive hotkey to cycle color modes on the fly:
  `truecolor` ➔ `gray256` ➔ `gray16` ➔ `mono` ➔ `truecolor`.
- **Cobra Flag `--color` / `--palette`**: Default `truecolor` (with tab completion for `truecolor`, `gray256`, `gray16`, `mono`).
- Display active color mode in the status bar (e.g. `[half | mono]`).

## 3. Implementation & Verification Plan
/goal Implement grayscale (16/256 steps) and dithered monochrome color modes with interactive c cycle hotkey and CLI flag support, verified by automated unit tests, or stop and report when blocked on user input or a denied permission.

- Add palette transformation routines (luminance conversion, quantization, Floyd-Steinberg/ordered dithering) in `internal/doom/render.go`.
- Connect `c` / `C` hotkey in `internal/doom/input.go` and `internal/doom/render.go`.
- Add `--color` CLI flag in `cmd/loom-doom/main.go` with tab completion.
- Verify color filters and dithering algorithms with unit tests in `internal/doom/render_test.go`.
