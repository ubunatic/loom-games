# 037 — Add grabber HUD overlay to loom-doom, toggled with F12, release moves to Ctrl+G

**Status**: Closed — HUD overlay works live: F12 toggles it in the terminal and while grabbed (not forwarded to Doom), Ctrl+G releases the grab, rows show grab state, FPS, frame-time sparkline (0-200 ms), key/mouse rates, LAT and terminal info; small-terminal fallback; user-verified. See-through background deferred to 038.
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
- M2 delivered (`bccd539`, grabber keys and metrics): helper F12 increments a HUD toggle counter in the status
  word's high 24 bits (consumed, not forwarded), Ctrl+G (L/R Ctrl, mask 0x00c0) releases in SDL3 and SDL2 paths;
  last-input CLOCK_MONOTONIC ms stamp at SHM offset 60 (error text 40 -> 36 bytes); HUD shows keys/s, mouse/s,
  LAT last/p95/max over 64 samples; help, info bar and docs updated; Ctrl+L no longer toggles (`hudToggleKey`).
  Host quota run still fails: `TestHUDTogglePaintsAndRestoresFrameCells` "HUD not drawn" (render_test.go:80).
- User live check of M2 (SDL3, 194x67, sextant, truecolor): HUD toggles with F12 in and out of grab, Ctrl+G
  releases, plain keys work. "Looks good as MVP". Screenshot showed: FRAME sparkline all full-height blocks with
  max 200 ms; INPUT 0/s keys and 0/s mouse while LAT had values; FPS 14 / 35 at 59.3 ms. The see-through
  background is deferred by the user to a follow-up ticket.

### M3 Pre-Work / Required Refinements (fix round)
1. Make `TestHUDTogglePaintsAndRestoresFrameCells` pass: derive the fixture from the renderer's real viewport
   computation (sizes that satisfy drawHUD's guards) instead of guessing a size.
2. LAT = input stamped -> frame written and flushed: take the sample right after the frame write/flush returns.
   Document the limit in docs/LoomDoom.md (one sample per frame, last input event, Doom tic delay included).
3. FRAME sparkline: scale so typical frames are not all full blocks (e.g. relative to the target frame time, or
   clamp outliers, p95-based); test with a fixed series containing one 200 ms spike.
4. INPUT rates: verify keys/s and mouse/s count in capture mode (helper counters at offsets 12/16) and in terminal
   mode; test the rate computation on fixed counter samples across frames.
5. FPS cost: add a benchmark for frame rendering at 194x67 sextant with the HUD off and on and report both numbers.
   If the HUD costs more than a few percent, cut per-cell `fmt.Fprintf` and repeated escape codes (emit color only
   when it changes) and the per-cell pixel loops.
6. One quota run per change: `go vet ./...` and re-read each changed test against its code path before the run.

- M3 implementation committed separately: viewport-aligned HUD repaint coverage, one LAT sample per flushed frame
  using the latest event timestamp, a target-budget sparkline with a 200 ms spike test, fixed terminal/capture input
  rate coverage, and a 194x67 sextant render benchmark. `go vet ./...` passed. The single `make test-q1` run failed
  on the initial fixture/rate assertions; those were corrected afterward, so final test status remains unverified.
  Benchmark medians: HUD off 91.94 ms/frame; HUD on 89.55 ms/frame (within run noise, no optimization indicated).
- M3 delivered (`4ac9627`, metric fixes): sparkline scaled to 2x the target frame budget with clamped spikes,
  rate tests, LAT documented. Benchmark at 194x67 sextant: HUD off 91.9 ms, on 89.6 ms per frame (no HUD cost;
  the ~90 ms base render explains the user's 14 FPS and is outside 037).
  Host review: quota run fails again, `TestHUDTogglePaintsAndRestoresFrameCells` "HUD not drawn"
  (render_test.go:87).

### M4 Pre-Work / Required Refinements (exact fixes)
1. Test bug, not a HUD bug: drawHUD emits an SGR escape before every character, so the string "GRAB" never occurs
   contiguously in the row. Strip ANSI escapes (CSI `\x1b[` ... final byte) from the rows before the text
   assertions, in this test and any other HUD test that searches for HUD text.
2. LAT regression from M3: `refreshInputMetrics` now appends a sample on every frame even without new input, so
   during idle LAT becomes "time since last input". Restore the new-stamp check (`stamp != s.lastInputTimestamp`)
   and keep the sample at the flush point; add a test: two refreshes with the same stamp add one sample.
- M4 delivered (`793ca3f`, test and LAT fixes): HUD test strips ANSI before text checks; LAT samples only on a new
  input stamp. Quota run passed (developer's run, no later changes).
- User live check of M4: keys/s and mouse/s ok; LAT moves between ~10 and ~80 ms during play and stops changing
  when idle (ok; frames take ~100 ms here, see 040). FRAME bars still mostly at the top.

### M5 Pre-Work / Required Refinements
1. FRAME sparkline: fixed range 0 ms to 200 ms (user decision), values above 200 ms clamp to the top block,
   independent of the target FPS. Update the sparkline test (fixed series incl. 100 ms and a 250 ms spike).
- M5 delivered (`4f4ecee`, sparkline range): fixed 0-200 ms range, clamped above. Quota run passed.
- User final live check: ok. Follow-ups: 038 (see-through background), 039 (Ctrl+P .ansi screenshot), 040 (sextant
  render speed).
