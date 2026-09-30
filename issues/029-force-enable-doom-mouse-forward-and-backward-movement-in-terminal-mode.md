# 029 — Force-enable Doom mouse forward and backward movement in terminal mode

**Status**: Closed — Force-enabled vertical mouse movement (novert 0) in terminalConfig without mutating user persistent config, verified with unit tests, make check, and make install
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature
**Related**: 020, 025

---

## 1. Problem & Motivation
In `--terminal` mode, keyboard and mouse events are captured from terminal stdin and injected into Chocolate Doom via SDL events. 

While desktop players frequently disable vertical mouse motion (to prevent accidental walking while aiming), terminal mouse gameplay benefits heavily from having vertical mouse delta mapped to forward and backward movement (`m_forward` in Chocolate Doom engine config).

## 2. Technical Specification
- In `--mode terminal` (and hybrid mode), ensure Chocolate Doom launches with mouse movement enabled (e.g., configuring `novert 0` or setting `m_forward` sensitivity in the auto-generated or temporary doom config, or passing relevant command-line arguments if supported).
- Ensure forward/backward mouse delta events injected via the IPC event queue properly trigger Doom's forward/reverse character motion.

## 3. Definition of Done & Goal
/goal Force-enable vertical mouse motion (forward/backward movement) for Chocolate Doom when running in terminal mode, verified by unit/integration tests, or stop and report when blocked on user input or a denied permission.
