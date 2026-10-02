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

### Snake audit pass — 2026-10-02

Snake's runtime and spec plumbing were audited across `cmd/snake`, `internal/snake`, `internal/spec`, and `internal/tui`. The accepted Snake values now live in the validated embedded spec and are read by their runtime consumers:

- Added `initial_body_length`; the engine initializes from it, bounded by the active grid width.
- Moved global quit, quit, start, pause, restart, movement, and settings actions into `controls`; input handling and generated key legends use those bindings.
- Removed the duplicate Go difficulty enum/name parser and fixed `easy`/`normal`/`hard` schema enums. Difficulty names and labels come from options; speed maps are keyed by those names and validated for missing or unknown entries.
- Moved the CLI short description, title/tagline, game-over dialog copy, difficulty error, UI layout positions and pane dimensions, and view palette into `ui`; Cobra and the TUI consume those fields.
- Wired configured body and directional head symbols into the Snake renderer and TUI.
- Expanded schema/load integrity checks for defaults, option/key uniqueness, and difficulty-speed map coverage. Kept `internal/spec/snake.yaml` and its schema synchronized from `spec/`.

Values retained in code after this pass are implementation details or remain candidates for a later review: terminal-cell glyph choices for partial renderer occupancy, text formatting for key names and difficulty rows, the fixed `Loom Games` product brand, and local border/canvas offsets and responsive spacing. The renderer's geometry conversion and settings-panel fitting also remain code because they perform terminal layout arithmetic. The adjacent version mismatch noted above is unchanged.

Snake verification: `HTO=0 make test-q1` passes `go vet` and all Snake, spec, TUI, CLI, storage, and probe tests. The full repository test command still fails in `internal/doom/TestGrabCaptureTestFlagAndEventForwarding` because the environment reports `Authorization required, but no authorization protocol specified` while starting Doom's capture test. `HTO=0 make install` succeeds and builds/installs both binaries.

This is Snake-only coverage. Doom is tracked separately by issue #051; the remaining Doom and full-repository audit, cross-ticket review, and any remaining ownership questions are open. Keep this issue **Open**.

## 3. Implementation & Verification Plan
- **M1 — Inventory:** Map spec YAML, schemas, embed/load/validation paths; trace each candidate to its spec field and runtime consumer. Classify duplicates, source-of-truth gaps, and values that should stay in code.
- **M2 — Review:** Present a bounded move/stay table before editing. Resolve only ownership or schema questions that affect the proposed changes; get user direction if a new spec file or unclear ownership is involved.
- **M3 — Align:** Move accepted values into YAML and schemas, replace code copies with embedded-spec reads, preserve behavior, and add integrity coverage without copying spec values into tests.
- **M4 — Verify:** Validate specs and run the repository test/build targets and `make install`; report moved and retained values with results.

/goal Complete the repository-wide spec alignment audit, move accepted behavioral values into validated embedded specs with integrity tests, and report the retained code values and verification results; stop and report when blocked on user input or denied permission.
