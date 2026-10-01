# 040 — Speed up loom-doom sextant rendering on large terminals

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Major
**Category**: Performance
**Related**: 033 (sextant default), 037 (HUD, where the cost was measured), cati (`ubunatic.com/cati`, renderer)

---

/goal loom-doom reaches its 35 FPS target in sextant ("six") mode at 194x67 cells on the user's machine, measured
by a benchmark and the HUD's FPS row in a user live check; or stop and report when blocked on a user decision.

## 1. Problem & Motivation
Benchmark from 037 M3 (Ryzen 5 PRO 5650U, 194x67, sextant, truecolor): about 90 ms per frame with or without the
HUD. Live the HUD shows 11-14 FPS of 35 and 60-100 ms frame times. The HUD itself costs nothing measurable; the
sextant conversion is the cost. The user deferred this ("later").

## 2. Technical Specification / Findings
Approaches named by the user, to compare by profile before choosing:
1. Tune the sextant mode in cati (`ubunatic.com/cati`, separate repo; loom-games uses v0.2.6).
2. Preprocess the pixel data before the cell conversion (e.g. downscale or quantize once per frame).
3. A dedicated fast "six" path that decides each cell's 6-pixel mask and its two colors with less work.
4. Incremental updates: redraw only cells that changed, either at all or "significantly" (a color threshold).

First step: profile one frame (`go test -bench` with `-cpuprofile`) to see where the 90 ms go (pixel scaling,
mask/color choice, escape-code building, terminal write) before changing anything.

## 3. Implementation & Verification Plan
- Benchmark at 194x67 sextant as the acceptance number (before and after), plus tests that output stays equal
  (or within the chosen threshold for incremental updates) on fixed frames.
- Changes inside cati go through a cati ticket; loom-games then bumps the cati version.
- User live check: HUD FPS row at the user's terminal size.
