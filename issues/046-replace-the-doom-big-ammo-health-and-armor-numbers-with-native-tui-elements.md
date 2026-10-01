# 046 — Replace the Doom big ammo, health and armor numbers with native TUI elements

**Status**: Open
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Feature
**Related**: 042 (values), 043 (replacement spec, blocks this), 045

---

/goal The Doom big numbers on the outer left of the status bar: current ammo first, then health and armor is drawn as a native TUI element configured by an entry in the 043 replacement spec, with
tests and a user live check; or stop and report when blocked on a user decision.

## 1. Problem & Motivation
User roadmap Phase 2 (2026-10-01), strangler pattern: replace the Doom status bar step by step, third replacement (user order).

## 2. Technical Specification / Findings
- Values come from the 042 hook; area and presentation come from a spec entry (043), nothing hardcoded in Go.
- Presentation is decided with the user from a mockup (e.g. unicode/box art, colors) before coding.
- Must stay readable in all render modes (half, quad, six) and color modes, and fit small terminals.

## 3. Implementation & Verification Plan
- Mockup, then spec entry and renderer support for its presentation kind; tests on fixed values and frames.
- User live check: values match the game during play (pickups, firing, damage).
