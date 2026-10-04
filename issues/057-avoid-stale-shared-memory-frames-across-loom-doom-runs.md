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
The first displayed frame must be produced by the current loom-doom session, not residual shared-memory contents from an earlier run.

## 3. Implementation & Verification Plan
**Goal**: Prevent previous-run framebuffer data from appearing in a new session and verify startup displays only current-session frames, or stop and report if blocked on user input or denied permission.
