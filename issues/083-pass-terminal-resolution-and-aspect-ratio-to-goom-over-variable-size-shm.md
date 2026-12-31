# 083 — Pass terminal resolution and aspect ratio to goom over variable-size SHM

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: #082

---

## 1. Problem & Motivation
When running `loom-doom` with the built-in `goom` engine, the terminal's available rendering area (columns, rows, and sextant/half-block pixel aspect ratio) is never passed down to the engine. `goom` always publishes a fixed `320×200` framebuffer over SHM, so wide or tall terminals either pillarbox/letterbox or scale down from a fixed 4:3/16:10 image instead of rendering natively at the terminal's resolution and aspect ratio.

## 2. Technical Specification / Findings
- **Goom already supports dynamic width/height internally**:
  - `/home/uwej/projects/goom/internal/doom/game.go` (lines 21, 119–121): `Scale` sets height to `200 * Scale`; `Aspect` computes `w = fitWidth(a[0], a[1]) * Scale`.
- **Current bottlenecks (both hardcoded to `320×200`)**:
  - `goom/engine/host.go:21`: `width, height = 320, 200` for `/dev/shm/loom_doom_shm`.
  - `goom/engine/engine.go`: `Run` takes no resolution/aspect options and reads `LOOM_DOOM_NATIVE_HUD` from the environment instead of a typed option struct (which also caused `--native-hud` alone to leave `FullView=false` until `cmd/loom-doom/main.go` mirrored the env var).
  - `internal/doom/shm.go` in `loom-games`: expects a fixed `320×200` frame buffer.
- **Proposed design**:
  1. **Goom (`goom/engine`)**: add typed options (e.g., `Width`, `Height`, `Scale`, `Aspect`, `FullView`) to `engine.Run` (or a new `RunWithOptions`), keeping existing `Run` defaults backward-compatible.
  2. **SHM header protocol**: extend/version the `/dev/shm/loom_doom_shm` header to carry frame `width`, `height`, and stride/pixel format, with a fixed maximum cap or dynamic allocation; preserve backward compatibility with the `libloomdoom.so` Chocolate Doom shim (`320×200`).
  3. **Loom-doom (`internal/doom`)**: compute target pixel dimensions from the terminal viewport (accounting for cell grid size, render mode subpixels e.g. `2×3` for sextants, and status bar/info bar rows) and pass them to `goom`. Read dynamic `(width, height)` from SHM frames.
  4. **Resize behavior**: decide whether to clamp to a startup resolution or support live SHM reallocation / engine resize on `SIGWINCH`.
  5. **Native HUD compatibility**: ensure `--native-hud` works seamlessly at non-`320×200` resolutions (the native HUD stays `140×9` cells centered/docked over the full-view bottom band).

## 3. Implementation & Verification Plan
- **Phase 1 (goom)**: add options struct (`FullView`, `Scale`/`Aspect`) and variable-size SHM frame writing in `goom/engine/host.go` + unit test in `goom/engine/host_test.go`.
- **Phase 2 (loom-games)**: update `internal/doom/shm.go` to read frame dimensions from the header while keeping Chocolate Doom `320×200` shim compatibility; wire terminal viewport dimensions and `NativeHUD` directly from `cmd/loom-doom/main.go` into `goom` (removing the `os.Setenv("LOOM_DOOM_NATIVE_HUD", "1")` workaround).
- **Phase 3 (verify)**:
  - Unit tests for SHM header parsing (both fixed `320×200` legacy and widescreen/scaled frames).
  - Live terminal check with `loom-doom --native-hud` on a wide terminal (≥140 cols) confirming no letterboxing/pillarboxing distortion and crisp native HUD overlay.
