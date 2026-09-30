# 031 — Resolve scale hotkey WASD conflict and unify scaling modes toggle chain

**Status**: Closed — Rebound scale hotkey away from s/f to v, unified scaling modes (safe -> scaled -> fullwidth -> safe), updated status bar guide and telemetry, ensured WASD/gameplay keys pass cleanly without UI interception, verified with unit tests and make check
**Priority**: P1 (High)
**Severity**: Normal
**Category**: Bug / Ergonomics
**Related**: 022, 025

---

## 1. Problem & Motivation
Currently:
1. The `s` hotkey toggles scaling mode (`safe` vs `scaled`), directly conflicting with `S` (backward movement) in WASD gameplay controls when typing without separate modifiers.
2. The `f` hotkey toggles fullwidth mode separately, creating fragmented scaling controls across `s` and `f`.

## 2. Technical Specification
- Merge `safe`, `scaled`, and `fullwidth` (and optional `raw`) into a single unified scaling mode cycle (e.g., cycling through `safe` $\rightarrow$ `scaled` $\rightarrow$ `fullwidth` $\rightarrow$ `raw`).
- Rebind the scaling mode toggle to a dedicated non-conflicting key (e.g., `v` for view/scale or `g` for grid or `z`), ensuring WASD (`W`, `A`, `S`, `D`), `Space`, `Ctrl`, `E`, `Tab`, `1`–`7`, and other standard gameplay bindings are strictly reserved for player control.
- Update the bottom status bar guide and interactive key handler to reflect the unified scaling hotkey.

## 3. Definition of Done & Goal
/goal Rebind scaling mode controls away from WASD keys and unify scaling options into a single non-conflicting cycle key, verified by unit tests, or stop and report when blocked on user input or a denied permission.
