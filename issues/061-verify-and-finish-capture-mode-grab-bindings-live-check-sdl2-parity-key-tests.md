# 061 — Verify and finish capture-mode grab bindings (live check, SDL2 parity, key tests)

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [060](060-improve-grab-bindings-for-loom-doom-mode-capture.md), [TerminalFpsDesign](../docs/TerminalFpsDesign.md)

---

## 1. Problem & Motivation
The grab bindings from 060 and the follow-ups (Esc pass-through, arrows, WASD) were unit-tested only. Open points are listed in `docs/TerminalFpsDesign.md` §8.

## 2. Technical Specification / Findings
- Not verified live on a real display (Wayland and X11): focus change, pointer lock, Esc pass-through.
- The first grabbing key is a 75 ms tap; no held-key handoff from terminal to helper.
- Grab after Esc waits for the 100 ms lone-Esc timeout.
- The SDL2 fallback keeps Esc/M toggle and none of the new terminal bindings.
- No test covers the readKeys paths for Enter, Ctrl+G, raw WASD bytes, and the lone-Esc timeout.

## 3. Implementation & Verification Plan
**Goal**: Verify the bindings live, add the missing readKeys tests, and decide on SDL2 parity and held-key handoff; stop and report when blocked on a user decision or denied permission.
