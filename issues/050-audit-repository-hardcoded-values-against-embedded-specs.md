# 050 — Audit repository hardcoded values against embedded specs

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Architecture
**Related**: `docs/Spec.md`

---

## 1. Problem & Motivation
The repository's embedded YAML specs are intended to be the source of truth for application behavior. Audit the full repository for behavioral constants and parameters that belong in those specs, along with code that duplicates or shadows existing spec values.

## 2. Technical Specification / Findings
- Scope: all application packages in this repository.
- Include behavioral constants, limits, durations, labels, messages, IDs, keys, action names, and fallback tables.
- Keep implementation mechanics and values used only for local arithmetic or fixtures in code.
- Record uncertainties rather than assuming ownership or creating a new spec structure without review.

### Initial partial scan — starting point for the next pass

This is not a complete inventory and has not been cross-checked against the other open tickets.

- **Spec plumbing:** `spec/snake.yaml` and `spec/doom.yaml` have schemas and are embedded through generated copies under `internal/spec/`. Snake already specifies grid, render geometry/speeds, difficulty choices, score, symbols, much UI text, and some controls. Doom currently specifies HUD background blending and IWAD metadata.
- **Snake candidates:** `internal/snake/engine.go` had a score fallback of 10 shadowing `scores.points_per_food`; removed in `c33bcde`. Revisit initial body length 4; uncovered quit/start/pause/restart/movement keys in `internal/tui/widget.go`; title/tagline and game-over modal strings in `internal/tui/views.go`; pane/layout dimensions; and difficulty-name enum duplication in `internal/snake/types.go` and the Snake schema.
- **Doom candidates:** `cmd/loom-doom/main.go` and `internal/doom/render.go` contain CLI defaults/options/ranges/completions and render/color/scale IDs. Go and the C capture helpers contain action bindings (F11/F12, Shift-F12, Ctrl+G, quit, and render/info/mouse controls) plus HUD/status labels. `internal/doom/input.go` has mouse scaling defaults/bounds (8, 4, 16; target width 1280). Trace these to `spec/doom.yaml` and its schema; no new spec file appears necessary.
- **Likely code-owned:** SHM/SDL ABI sizes and offsets, SDL scancode values, 320x200 capture contract, pixel/color conversion math, algorithm-local geometry, OS/terminal polling and shutdown timing, standard storage paths, and probe fixtures/setup constants. Doom2 advised keeping SDL adapters in C while Go resolves spec-owned actions and passes bindings to the helper.
- **Adjacent release note:** root `version.yaml` is the release source per `docs/GoRelease.md`; `cmd/snake/version.go` currently says 0.1.0 while root `version.yaml` says 0.1.3. Treat that as a release-sync follow-up, not an embedded runtime-spec move.

## 3. Implementation & Verification Plan
- **M1 — Inventory:** Map spec YAML, schemas, embed/load/validation paths; trace each candidate to its spec field and runtime consumer. Classify duplicates, source-of-truth gaps, and values that should stay in code.
- **M2 — Review:** Present a bounded move/stay table before editing. Resolve only ownership or schema questions that affect the proposed changes; get user direction if a new spec file or unclear ownership is involved.
- **M3 — Align:** Move accepted values into YAML and schemas, replace code copies with embedded-spec reads, preserve behavior, and add integrity coverage without copying spec values into tests.
- **M4 — Verify:** Validate specs and run the repository test/build targets and `make install`; report moved and retained values with results.

/goal Complete the repository-wide spec alignment audit, move accepted behavioral values into validated embedded specs with integrity tests, and report the retained code values and verification results; stop and report when blocked on user input or denied permission.
