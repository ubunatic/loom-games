# 024 — Expose window and source render metrics in info overlay and ensure clean native 320x200 capture path

**Status**: Closed — Implemented window and source render metrics in info overlay and verified 320x200 capture path
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature
**Related**: 018, 019, 022, 023

---

## 1. Problem & Motivation
Chocolate Doom running on a desktop often scales its native 320×200 framebuffer up to larger window sizes (such as 640×480, 1600×1200, etc.) using aspect ratio correction (e.g. 1×1 -> 5×6 pixel scaling to convert 320×200 into 4:3 DOS aspect ratio).

We need:
1. Full visibility in the `i` hotkey overlay into the exact source pixel dimensions, host desktop window dimensions, and active scaling path.
2. Verification and enforcement that the capture shim extracts the native 320×200 texture directly (via `SDL_UpdateTexture`), or applies an exact 5×6 backpath downscale if window readback is used, avoiding blurry or wasteful 1600×1200 window captures.

## 2. Technical Specification / Findings

### A. Extended `frame_header` Metadata
In `doom/shim/loomdoom_shim.c` and `internal/doom/shm.go`:
- Record native source framebuffer dimensions (`src_w`, `src_h`, e.g. `320x200`).
- Record host desktop window / renderer dimensions (`win_w`, `win_h`, e.g. `1600x1200`).
- Record capture source type (e.g. `0=native texture`, `1=window backpath`, `2=surface`).

### B. Capture Path Optimization
- Prioritize native `SDL_UpdateTexture` capture so 320×200 8bpp/32bpp game frames are copied directly into SHM with zero intermediate scaling.
- If window readback is ever required from `SDL_RenderPresent`, detect integer aspect scaling (e.g. 5× horizontal, 6× vertical) and apply an exact integer reverse kernel (1×1 <- 5×6) back to 320×200.

### C. Enhanced `i` Info Overlay
Render a formatted status line below the game viewport showing:
```
[half] FPS: 34.8/35 | src: 320x200px | win: 1600x1200px (native texture) | term: 160x100 cells
```

## 3. Implementation & Verification Plan
/goal Expose source pixel size and host window parameters in the i info overlay, and verify clean native 320x200 capture without wasteful window upscaling artifacts, or stop and report when blocked on user input or a denied permission.

- Update `frame_header` layout in `doom/shim/loomdoom_shim.c` and `internal/doom/shm.go`.
- Populate host window and source dimensions during SDL2 interception.
- Update `internal/doom/render.go` to format the extended metrics in the `i` info overlay.
- Add unit and PTY tests verifying header metadata extraction and info line display formatting.
