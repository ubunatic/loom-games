# 057 — Avoid stale shared-memory frames across loom-doom runs

**Status**: In Progress — implementation committed; test run blocked by pre-existing untracked probes/053/ under Quota-1 clean-tree rule
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Bug
**Related**:

---

## 1. Problem & Motivation
On startup, loom-doom appears to render stale framebuffer data left in shared memory by a previous run before showing the current run's frame.

## 2. Technical Specification / Findings
The POSIX shared-memory object persists after the shim closes its mapping. Previously, shim initialization reused its old nonzero sequence, so the reader could accept old pixels before the current run published a frame. The host now invalidates the sequence before launching the producer; sequence zero means uninitialized until the current producer publishes a stable frame.

## 3. Implementation & Verification Plan
**Goal**: Prevent previous-run framebuffer data from appearing in a new session and verify startup displays only current-session frames, or stop and report if blocked on user input or denied permission.
