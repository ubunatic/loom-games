# Incremental Terminal Row Rendering

## Overview
High frame-rate terminal rendering in `loom-doom` previously re-sent all terminal rows across stdout on every tick, regardless of whether the content changed. At 194x67 resolution, writing full frames emits ~200KB of ANSI strings per frame, creating CPU overhead from string formatting and TTY write syscalls.

By implementing incremental row diffing (`drawRows`), `loom-doom` caches the rendered row strings from the prior frame and only emits absolute ANSI cursor repositioning (`\x1b[%d;1H\x1b[K%s`) and writes for rows that have actually changed.

## Hardware Target
- Topology: Multi-core x86_64, Wayland/GNOME / Modern Linux Terminal (194x67 viewport).
- Bound: Single-threaded stdout I/O and string allocations in TUI render loop.

## Topology / Data Flow
```
[Raw Frame / SHM] ---> [Resampler & Sextant Grid] ---> [Rendered Rows ([]string)]
                                                              |
                                                              v
                                                [Diff against lastRows]
                                                              |
                                           +------------------+------------------+
                                           |                                     |
                                   (Rows Unchanged)                      (Rows Changed)
                                           |                                     |
                                           v                                     v
                                   [Skip I/O / Zero Write]           [Buffer ANSI Escapes & Write]
```

## Benchmark Evidence
Measured via `go test -bench=BenchmarkDrawRows -benchmem ./internal/doom/...` (194x67 canvas):

| Benchmark Scenario | Latency (ns/op) | Memory (B/op) | Allocs (allocs/op) | Delta vs Full Redraw |
| :--- | :--- | :--- | :--- | :--- |
| **full-redraw** | 1,791,709 ns/op | 216,205 B/op | 13,480 allocs/op | Baseline (100%) |
| **incremental-10pct-diff** | 186,723 ns/op | 20,454 B/op | 1,413 allocs/op | **~89.6% speedup** |
| **incremental-zero-diff** | 1,329 ns/op | 32 B/op | 1 allocs/op | **~99.9% speedup** |
