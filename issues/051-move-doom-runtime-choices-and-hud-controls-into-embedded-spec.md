# 051 — Move Doom runtime choices and HUD controls into embedded spec

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Architecture
**Related**: [050 — Audit repository hardcoded values against embedded specs](050-audit-repository-hardcoded-values-against-embedded-specs.md), `docs/Spec.md`

---

## 1. Problem & Motivation
`spec/doom.yaml` currently owns HUD background blending and IWAD metadata, while Doom's CLI defaults, accepted render choices, FPS limits, runtime action bindings, and HUD presentation values are hardcoded in Go. This duplicates behavior and lets help/completion text drift from runtime behavior. Move the clear application-level values into the validated embedded Doom spec and make runtime consumers use them.

**Goal:** Make Doom's runtime choices, relevant key bindings, and HUD theme/help values spec-driven with schema validation and embedded-spec tests; preserve behavior and stop to report if an ownership question blocks a safe move.

## 2. Technical Specification / Findings
Candidates from the initial scan:

- CLI mode default (`hybrid`), accepted modes (`choco`, `terminal`, `hybrid`, `capture`), and their descriptions.
- FPS default (`35`) and accepted range (`1..240`), currently repeated in CLI, session, and renderer validation.
- Render-mode default/options (`six`; `half`, `quad`, `six`), scale default/options (`scaled`; `scaled`, `safe`, `fullwidth`), and palette default/options (`truecolor`; `truecolor`, `gray256`, `gray16`, `mono`). Derive CLI validation and shell completion choices from the spec.
- Renderer action bindings for mode, palette, info, scale, and mouse/grab toggles; keep SDL scancode translation and private Go/C transport IDs in the adapter/protocol layer.
- HUD help labels and foreground/info-bar colors, alongside existing `hud.background` theme values. Derive displayed key labels from configured controls where practical.

Keep shared-memory/SDL ABI values, framebuffer dimensions, terminal escape sequences, protocol IDs, and rendering algorithms in code. Mouse scaling constants, safe viewport thresholds, HUD layout cutoffs, sparkline dimensions, executable/path defaults, and Chocolate Doom config overrides were classified as uncertain or implementation-coupled by the initial scan; leave them for the broader audit in #050 unless live inspection establishes clear spec ownership.

## 3. Implementation & Verification Plan
- **M1 — Confirm:** Check current code and Doom spec/schema/load paths, verify the listed values are still present, and map each accepted value to a typed spec field.
- **M2 — Align:** Add accepted values to `spec/doom.yaml` and its schema, refresh embedded copies, and replace Go defaults, validation, completions, bindings, and HUD presentation literals with spec reads. Preserve behavior and keep SDL ABI translation in C.
- **M3 — Verify:** Add embedded-spec consumption/validation tests, run repository test and build targets plus `make install`, and report moved and retained values with results.

Do not expand into the uncertain candidates listed above without recording the reason and resolving ownership. If the existing spec structure cannot represent these values clearly, stop and report the specific blocker for user direction.
