# 015 — Add a Super Easy Snake mode with wall auto-turning

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: Snake difficulty and collision rules

---

## 1. Problem & Motivation

Add a Super Easy mode that helps a player avoid the arena boundaries. When the
snake would hit a game wall, it turns left or right where that turn is possible.
Self-collisions remain collisions: this mode does not make the snake pass
through itself or otherwise alter its body rules.

## 2. Technical Specification / Findings

The auto-turn applies only at the effective game bounds, not to the snake body.
The chosen turn must be safe within those bounds and avoid the body. If both
turns are safe, the selection policy must be deterministic and declared in the
Snake specification; if neither is safe, the normal game-over outcome applies.

## 3. Implementation & Verification Plan

/goal Add a spec-defined Super Easy Snake mode that automatically turns away
from game walls while preserving ordinary self-collision behavior; verify wall,
corner, and blocked-turn cases, or stop and report if turn-selection policy
needs a user decision.

- Define the Super Easy mode and its auto-turn policy in the Snake spec.
- Detect an imminent game-wall collision and select a permitted left or right
  turn before movement.
- Retain normal self-collision and game-over behavior when neither turn works.
- Test each boundary direction, corner choices, and a body-blocked turn.
