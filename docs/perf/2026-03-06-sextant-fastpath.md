# Sextant Renderer Fast-Path Optimization

## Overview
Loom-doom's sextant ("six") rendering at large terminal resolutions (e.g. 194x67 cells, 320x200 Doom input) previously incurred ~95.8 ms per frame due to iterating all 64 candidate masks and performing heavy allocations in `ubunatic.com/cati/v1/sextant`.

This optimization introduces a direct heuristic fast-path (`renderSextantFast`) in `internal/doom/render.go` that:
1. Samples 6 subpixels directly from the contiguous `image.RGBA` pixel buffer.
2. Evaluates candidate masks using direct luma heuristic selection (8 candidate masks instead of 64).
3. Inlines RGB distance scoring and avoids cell object allocations.
4. Distributes row rendering across a bounded worker pool (`min(runtime.NumCPU(), 10)`).

## Dual-Path Strategy
The fast path is enabled by default and can be gated via the environment variable:
- `LOOM_DOOM_FASTPATH=1` (Default): Uses `renderSextantFast`.
- `LOOM_DOOM_FASTPATH=0`: Falls back to the reference simple path (`sextant.RenderToGrid`).

## Hardware Target & Topology
- **Target OS**: Linux (Ubuntu LTS, Fedora, CachyOS).
- **Target Hardware**: 4 to 10 physical cores / vCPUs, Zen 4+ AVX-512 auto-vectorization friendly inner loops, 32GB RAM baseline.

### Data Flow Topology
```
[320x200 RGBA Frame] ---> [scaleFrame (Viewport)]
                                   |
                  +----------------+----------------+
                  |                                 |
     [LOOM_DOOM_FASTPATH != "0"]           [LOOM_DOOM_FASTPATH == "0"]
                  |                                 |
        (Default Fast Path)                     (Fallback Simple Path)
    renderSextantFast (Worker Pool <= 10)    sextant.RenderToGrid (Reference)
                  |                                 |
                  +----------------+----------------+
                                   |
                          [Grid -> Terminal Output]
```

## Benchmark Evidence
Raw `go test -bench=BenchmarkRenderHUD194x67Sextant -benchmem` metrics (Intel Xeon / 4 workers):

| Metric | Reference Simple Path (`FASTPATH=0`) | Fast Path (`FASTPATH=1`) | Improvement |
| :--- | :--- | :--- | :--- |
| **Latency (ns/op)** | 95,829,228 ns | 15,638,465 ns | **~6.1x faster** (15.6 ms/frame -> **64 FPS**) |
| **Memory (B/op)** | 3,603,298 B | 3,287,046 B | **~9% memory reduction** |
| **Allocations (allocs/op)**| 62,586 allocs | 1,753 allocs | **~35.7x fewer allocations** |

This brings frame rendering time well under the 35 FPS target (28.5 ms budget per frame).
