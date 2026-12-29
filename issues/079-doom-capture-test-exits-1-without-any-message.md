# 079 — doom-capture --test exits 1 without any message

**Status**: Open
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Bug
**Related**:

---

## 1. Problem & Motivation
`TestGrabCaptureTestFlagAndEventForwarding` in `internal/doom/capture_test.go` line 433 fails with `doom-capture --test failed: exit status 1` and an empty stderr. Because the helper exits without writing a reason to stderr, the failure is opaque to diagnose.

## 2. Technical Specification / Findings
- Fails with `doom-capture --test failed: exit status 1` and an empty stderr in `TestGrabCaptureTestFlagAndEventForwarding` (`internal/doom/capture_test.go:433`).
- Fails the same way on `main` at `d9fbc7f` with the older loom and at `ba872ce` with loom v0.27.0, so the loom update is not the cause.
- Seen on 2026-12-29 on a desktop session that was not locked.
- Two `StartGrabCapture` tests skip there with the text `capture surface exited before becoming ready`.
- The cause is unknown.

## 3. Implementation & Verification Plan
Acceptance criteria:
- The helper prints a reason on stderr whenever it exits with an error.
- The cause is found.
- The test passes, or skips with a clear reason where no capture surface is possible.
