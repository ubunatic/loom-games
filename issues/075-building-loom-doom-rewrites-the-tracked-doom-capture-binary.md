# 075 — Building loom-doom rewrites the tracked doom-capture binary

**Status**: Closed — normal builds leave committed embedded helpers untouched; make refresh-doom-helpers updates them and internal/doom/helpers.sha256, checked by make check-doom-helpers
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Infrastructure
**Related**: [Makefile](../Makefile), [071](071-make-the-release-attach-the-archive-push-the-mirror-and-verify-the-published-install.md)

---

## 1. Problem & Motivation
`make build-doom` on a clean checkout without the ignored root `doom-capture` leaves the tree
dirty, and the built binary is stamped `+dirty` (`vcs.modified=true`).

## 2. Technical Specification / Findings
`internal/doom/doom-capture` is a committed build output, and the `$(INTERNAL_CAPTURE)` rule
overwrites it with a local compile. Reproduced at 68ca0cd: `git status` shows
`M internal/doom/doom-capture` (34888 to 34304 bytes). `internal/doom/libloomdoom.so` is tracked
and overwritten the same way; it happened to stay identical.

The files are committed because `go install` needs them for `go:embed`.

## 3. Implementation & Verification Plan
Decide how the embedded helpers are refreshed, for example a separate target that updates the
committed copies, while normal builds leave them alone. Verify that `git status` is clean after
`make build-doom` in a fresh clone.
