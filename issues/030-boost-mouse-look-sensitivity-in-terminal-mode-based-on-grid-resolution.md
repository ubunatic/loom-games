# 030 — Boost mouse look sensitivity in terminal mode based on grid resolution

**Status**: Closed — scaled mouse motion deltas based on grid resolution with jitter-free fine tuning and fast sweeps
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Bug / Ergonomics
**Related**: 020, 029

---

## 1. Problem & Motivation
When mouse capture mode (`m`) is active in `loom-doom --mode terminal`, horizontal mouse tracking emits cell-based deltas. However, terminal cell dimensions (e.g. 160 columns) provide far fewer discrete units than high-DPI desktop window pixels (e.g. 1920px). 

As a result, player view rotation sensitivity is extremely low: the player character barely turns before the cursor hits the edge of the terminal window.

## 2. Technical Specification
- Scale mouse $X$ (and $Y$) delta motions by a sensitivity multiplier before pushing `SDL_MouseMotionEvent` into the IPC queue.
- Multiplier should account for terminal cell width relative to standard desktop resolution (e.g. mapping cell deltas to simulated pixel deltas), or provide a sensible default factor (e.g. $4\times$–$8\times$) that allows standard turns within terminal bounds.
- Ensure small movements remain jitter-free while full mouse sweeps allow rapid 90°–180° turns.

## 3. Definition of Done & Goal
/goal Scale terminal mouse movement deltas so player rotation and motion feel responsive and natural within terminal boundaries, verified by unit tests, or stop and report when blocked on user input or a denied permission.
