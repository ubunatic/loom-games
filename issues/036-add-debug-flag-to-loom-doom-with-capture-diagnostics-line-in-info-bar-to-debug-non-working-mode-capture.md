# 036 — Add --debug flag to loom-doom with capture diagnostics line in info bar to debug non-working --mode capture

**Status**: Draft
**Priority**: P1 (High)
**Severity**: Major
**Category**: Bug
**Related**: 035, 024, 025

---

## 1. Problem & Motivation
`loom-doom --mode capture` (shipped in 035) does not work yet in live use. The cause is not known.
There is no way to see what the capture path is doing at runtime, so it cannot be diagnosed.

## 2. Technical Specification / Findings
- Add a `--debug` flag to `loom-doom` (`cmd/loom-doom/main.go`).
- Add an extra line to the `i` info bar showing capture-mode state, e.g. whether the SDL grab
  surface/helper is running, grab active, focus, relative mouse mode, and input-ring event
  counters (key/mouse events written). Exact fields are up to the implementer; pick what
  actually helps find the failure.
- With `--debug`, the info bar is shown from start (no need to press `i`).
- Uncertain: the root cause of the capture failure. Fixing it is in scope only if the debug
  output makes it obvious; otherwise record findings here and file a follow-up.

## 3. Implementation & Verification Plan
/goal Add `--debug` and the capture diagnostics info-bar line, verify them live with `loom-doom --mode capture --debug`, and record what the line shows about the capture failure, or stop and report when blocked on display access, a user decision, or a denied permission.

- Check current code and recent commits first (035 and `docs/InputCapture.md` describe the capture design).
- Add tests for flag parsing and the info-line rendering.
- Run `make install` and verify live.
