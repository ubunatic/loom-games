# 065 — Verify and document key-up handling across terminals (Kitty keyboard protocol and fallback)

**Status**: Closed — verified in b5b152c
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Investigation
**Related**: [020](020-implement-choco-terminal-and-hybrid-input-modes-in-loom-doom.md), [035](035-add-hardware-input-capture-mode-loom-doom-mode-capture-for-fine-grained-mouse-and-raw-key-events.md), [064](064-webassembly-mode-for-loom-doom-without-chocolate-doom.md), [InputCapture](../docs/InputCapture.md), [TerminalFpsDesign](../docs/TerminalFpsDesign.md), [TestedTerminals](../docs/TestedTerminals.md), `internal/doom/input.go`, `internal/doom/session.go`

---

## 1. Goal

/goal Holding a key in terminal mode moves continuously wherever the terminal can report key
releases; for every tested terminal we know whether real key-up events arrive, and the docs say so;
or stop and report when blocked on a terminal that needs a live owner test.

## 2. Findings so far (2026-10-05)

- The code already uses the Kitty keyboard protocol: `session.go:96` pushes flags `11`
  (disambiguate, report event types, all keys as escape codes) and queries them; `input.go` sets
  `kittyReports` from the reply (flag 2) and handles press/repeat/release. Without it, a key becomes
  a press plus a synthetic release after about 75–80 ms.
- The docs disagree with this: [TerminalFpsDesign](../docs/TerminalFpsDesign.md) says "a terminal
  reports no key-up", [InputCapture](../docs/InputCapture.md) lists terminal key-up as "synthetic
  (80 ms timer)" without the Kitty case.
- Pi's Doom plugin gets key releases from Pi's TUI (opts into key-release events); whether that is
  the Kitty protocol underneath is not verified (see the study `docs/studies/2026-10-05-pi-doom-research.md`).
- Owner, 2026-10-05: real key-up works only in **Kitty, Foot and Alacritty**; the other tested
  terminals (Tilix, Ptyxis, xfce4-terminal, CRT) use the bounded 75 ms tap fallback. Legacy
  keydown reports cannot safely distinguish autorepeat from a separate press or reveal physical
  release. Mouse steering in terminal mode still needs a smarter grab and release (issue 066).

## 3. Approach & Verification

- Per terminal in [TestedTerminals](../docs/TestedTerminals.md): does the `CSI ? u` query get an
  answer with flag 2, and do release events arrive? Record a yes/no column there.
- Where releases are missing, use bounded taps and point users to `--mode capture` (real SDL
  key-up); legacy press-only input does not contain enough information to infer physical holds.
- Cover the bounded fallback and Kitty negotiation, including unsupported flags, ambiguous repeat
  timing, and invalid event sequences.
- Fix the two docs above.

## 4. Progress (2026-10-06)

- Done: per-terminal key-up column in [TestedTerminals](../docs/TestedTerminals.md) (owner report);
  the stale "terminals report no key-up" statements in TerminalFpsDesign, InputCapture and LoomDoom
  are corrected; tests already cover both paths (`TestInputTranslationTimingKittyAndModes` in
  `internal/doom/input_linux_test.go`).
- Done: legacy keydown repeats are forwarded without extending the initial bounded tap deadline.
  The first press is released after 75 ms; tests cover the timing boundary, repeat
  ambiguity, and Kitty negotiation replies without flag 2 or with near-miss flags. Documentation
  states that this fallback cannot provide continuous movement and points users to `--mode capture`.
  Terminal-specific key-up facts remain the owner's 2026-10-05 report. Mouse grab in terminal mode
  moved to issue 066.
