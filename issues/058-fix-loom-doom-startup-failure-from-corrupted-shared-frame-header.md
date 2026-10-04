# 058 — Fix loom-doom startup failure from corrupted shared frame header

**Status**: Closed — shim fds kept off stdio; header wiped at startup
**Priority**: P1 (High)
**Severity**: Major
**Category**: Bug
**Related**: [057](057-avoid-stale-shared-memory-frames-across-loom-doom-runs.md)

---

## 1. Problem & Motivation
After changing Doom child output handling, loom-doom can fail to start with `invalid doom frame header: 538976288x538976288 pitch=538976288 format=538976288`.
The values decode to spaces. The shared-memory file was also observed containing Chocolate Doom startup log text, so the source of the corruption needs to be identified.

## 2. Technical Specification / Findings
The error is raised by the SHM frame reader when a nonzero sequence accompanies invalid header fields. Existing startup invalidation clears only the sequence; the shim is expected to initialize the header before publishing frames. Investigate how log text reached `/dev/shm/loom_doom_shm` and whether startup races or stream routing can expose a corrupt header.

## 3. Implementation & Verification Plan
**Goal**: Fix the shared-frame corruption so Loom Doom starts reliably, keeps engine logs out of the rendered game view, and handles invalid startup data safely; verify repeated launches, or stop and report if blocked on user input or denied permission.
