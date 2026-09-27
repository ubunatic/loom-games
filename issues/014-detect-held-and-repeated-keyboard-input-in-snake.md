# 014 — Detect held and repeated keyboard input in Snake

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: Snake input handling; future special-action controls

---

## 1. Problem & Motivation

Snake needs a best-effort way to recognize that the player is holding a key.
This will later be used to trigger four special Snake actions, but this ticket
only establishes the reusable detection capability.

## 2. Technical Specification / Findings

Terminals normally provide a stream of key events, not physical key-down and
key-up events. Repeated events for the same key can therefore suggest a held
key, but cannot prove it: quick intentional presses may look identical. The
result must be documented and exposed as an estimate, not as an authoritative
key state. Any timing or repeat-policy values belong in the Snake specification.

## 3. Implementation & Verification Plan

/goal Provide a spec-configured, best-effort repeated-key detector for Snake
input, with clear semantics and timestamped-event tests; stop and report if the
terminal input layer cannot expose enough event timing for a meaningful estimate.

- Track repeated input for the same logical key within the configured policy.
- Keep normal single presses and distinct keys from being misreported as repeats.
- Add focused tests for repeated, distinct, and widely spaced input events.
- Leave the four special actions to a follow-up that consumes this capability.
