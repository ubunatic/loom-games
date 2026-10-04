# 059 — Re-clear screen on terminal resize in transparent clear mode

**Status**: Closed — resize clears screen without background in transparent mode
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**: [058](058-fix-loom-doom-startup-failure-from-corrupted-shared-frame-header.md)

---

## 1. Problem & Motivation
`--clear-mode transparent` clears the screen once at session start (`RunSession`) and skips the clear in `drawRowsModeWithClearMode`. After a terminal resize the old viewport content outside the new game area is never erased, so stale rows remain visible.

## 2. Technical Specification / Findings
There is no SIGWINCH handler; resize is detected per frame via `sizeChanged` (row count or viewport change) in `internal/doom/render.go`. In the default clear mode that triggers `\x1b[2J` plus a background fill; in transparent mode it triggers nothing. Open question: transparent mode must clear without painting the opaque background fill, so a bare `\x1b[0m\x1b[2J` on size change is the likely fix.

## 3. Implementation & Verification Plan
**Goal**: On terminal resize in transparent clear mode, erase stale content without painting a background, with a render test covering it; verify, or stop and report when blocked on a user decision or denied permission.
