# 043 — Add a game-neutral spec format for replacing game UI parts with TUI elements

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: 042 (hooks and values), 044-046 (first replacements), `docs/Spec.md`, loom 241 (grab library)

---

/goal A YAML spec with JSON schema in `spec/` that configures each UI replacement (value hook, geometry, how to
draw it), loaded and validated like `spec/doom.yaml`, with a renderer path that applies it, tests and an example
entry; or stop and report when blocked on a user decision.

## 1. Problem & Motivation
User roadmap Phase 2 (2026-10-01): replace Doom's UI parts step by step with native TUI elements (strangler
pattern). Each replacement must be configured in the spec, not in code, so other games can be supported later:
the hooks are per game, the rest can move into the loom/grab spec.

## 2. Technical Specification / Findings
Each replacement entry (user list):
- Hook: the game hook/function that provides the value(s) (from 042), e.g. `doom.ammo.table`.
- Geometry: the area of the game frame it replaces (native pixel rect, e.g. in Doom's 320x200), mapped to cells
  by the current viewport and render mode.
- Presentation: how to draw it, e.g. number table, big ASCII-art numbers, box art, unicode/emoji icons, colors,
  alignment; plus when it is active (game states/UI parts from 042).
Keep game-specific parts (hook names, geometry) apart from the game-neutral parts (presentation kinds, schema),
so the neutral part can move to loom/grab later. Spec values are not duplicated in Go (`docs/Spec.md`).

## 3. Implementation & Verification Plan
- Design the YAML and schema with the user (mockup like `docs/design/loom-doom-hud.ansi`) before coding.
- Loader with schema validation, tests for invalid entries; renderer draws the configured element over the area
  and leaves the rest of the frame untouched; tests on fixed frames.
