# 017 — Add Snake FPS meter and persistent difficulty settings

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: Snake spec-driven defaults; issue 016 (Snake UI)

---

## 1. Problem & Motivation
Snake should show its current frame rate and provide a settings dialog for
choosing difficulty. Remember the last used difficulty across runs in
`~/.config/loom-snake/config.yaml` so players do not need to select it each
time.

## 2. Technical Specification / Findings
Keep Snake's defaults and settings definitions in the game's `spec/` YAML
folder, with schema validation, following the spec-driven approach. The user
config is a runtime override for the selected difficulty; it must not become a
second source of defaults or introduce hardcoded fallback values in code.
Load the persisted difficulty at startup and save changes from the settings
dialog.

## 3. Implementation & Verification Plan
/goal Add an FPS display and difficulty settings dialog to Snake, persist the
last selected difficulty at `~/.config/loom-snake/config.yaml`, and keep
defaults in validated game-local spec YAML; verify settings load/save behavior
and FPS rendering, or stop and report if a spec or storage decision blocks
completion.

- Add spec YAML and its schema for relevant defaults and settings, and have the
  runtime consume those values without duplicating defaults in code.
- Show a live FPS meter in the Snake UI.
- Let the player choose difficulty in a settings dialog and restore the last
  chosen difficulty on the next launch.
- Verify config creation, load/save, invalid or missing config fallback to
  spec defaults, and FPS display behavior.

### M1 — Spec and persistent difficulty

Define and validate the difficulty defaults in Snake's spec, load the user
override from `~/.config/loom-snake/config.yaml`, and save confirmed changes.
Verify defaults, round trips, malformed config fallback, and write failures.

### M2 — Settings dialog and FPS display

Add the keyboard-driven settings dialog and measured FPS display. Follow the UI
mockup in [`docs/data/snake-settings.ansi`](../docs/data/snake-settings.ansi);
keep the selected difficulty and help text spec-driven. Verify dialog behavior,
FPS updates, and the narrow-screen layout.
