# 037 — Add grabber HUD overlay to loom-doom, toggled with F12, release moves to Ctrl+G

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: 036 (capture mode), 025 (status bar telemetry), 033 (sextant default), loom 241 (grab library, parked)

---

/goal loom-doom shows a MangoHud-style HUD in the top-left of the rendered frame, toggled with F12, with a
see-through background, and the grab release key is Ctrl+G; with tests and a user live check; or stop and report
when blocked on a user decision.

## 1. Problem & Motivation
Capture diagnostics live in the `i` info bar and only with `--debug`. The user wants a compact, always-available
overlay on the game picture, like MangoHud, to see grab state, frame rate, input rates and input latency while
playing.

## 2. Design (mockup approved by the user)
Mockup: `docs/design/loom-doom-hud.ansi` (`cat` it in a 24-bit terminal). Top-left, one cell margin, 40 cells wide:

```
 GRAB  ● on  SDL3 wayland  focus
 FPS   35 / 35   9.1 ms
 FRAME ▂▂▂▁▂▄▂▂▁▂▂▂█▂▂▁  max 22 ms
 INPUT keys 6/s  mouse 238/s
 LAT   4.2 ms  p95 7.8  max 12.6
 TERM  100x30  half-block  24-bit
 F12 hud  ^G release  m grab  ^Q quit
```

- Colored labels, light values, dim units. FRAME is a sparkline of recent frame times.
- See-through background (user idea): each HUD cell's background is the average color of the frame pixels that
  cell covers in the current render mode (2 for half-block, 4 for quad, 6 for sextant), dimmed (mockup: x0.35).
  Monochrome/grayscale/dithered color modes (026) need a sensible equivalent (e.g. dimmed gray average).
- LAT = input event to frame written and flushed to the terminal (as far as the process can measure; see loom 241
  §4 for the stage model). Without capture mode, GRAB shows `off` / terminal input and LAT what is measurable.
- Must fit small terminals: shrink or drop rows (keep GRAB and FPS) when the frame is too small; never overflow.

## 3. Keys
- F12 toggles the HUD, both from the terminal and while grabbed (the grabber must not forward F12 to Doom).
- Ctrl+G releases the grab (was F12 in 036). Focus loss still releases. `m` regrabs, Ctrl+Q / F10 quit.
- Update help text, `i` bar hints, `docs/LoomDoom.md`, `docs/InputCapture.md`.
- Check for conflicts with existing hotkeys (022, 025, 031: m, i, q, r, s, f, c, F10) and Doom's own F-keys.

## 4. Implementation & Verification Plan
- M1: HUD rendering in the Go renderer (state, layout, see-through background per render mode, small-terminal
  fallback), F12 toggle in the TUI, render tests (cell average and dimming on fixed frames, row layout, no
  overflow at small sizes).
- M2: grabber keys (F12 to HUD, Ctrl+G release), metrics wiring (FPS, frame times, input rates, latency), docs.
- Live acceptance (user): HUD toggles with F12 in and out of grab, background shows the scene dimmed behind the
  text, values move plausibly, Ctrl+G releases.

## 5. Progress
- M1 delivered (`af4fbc1`, HUD overlay and terminal F12 toggle): renderer draws the HUD over the fresh frame with
  per-cell averaged, x0.35 dimmed background (gray for non-truecolor modes), clips to the viewport, keeps the top
  rows (GRAB, FPS first) on short terminals; F12 (CSI 24~, with modifiers) is parsed and not sent to Doom.
  Host review: the host quota run failed in `go vet` (`render_test.go:119`: unknown field `Width` in `viewport`),
  so no M1 test has passed yet.

### M2 Pre-Work / Required Refinements
1. Fix the `render_test.go` compile error (`viewport` field is `width`); the M2 quota run must cover the M1 tests.
2. F12 is routed as private key byte 12, which is also the raw byte for Ctrl+L (form feed). A Ctrl+L from the
   terminal would toggle the HUD. Use a non-colliding route (a dedicated method or a key value outside the byte
   range the terminal can send) and add a test that raw 0x0C does not toggle the HUD.
3. Match the mockup's colors: per-label colors (GRAB blue, FPS/FRAME amber, INPUT green, LAT pink, TERM violet),
   light values, dim units/hint row. Currently only the first 5 columns get one label color.
