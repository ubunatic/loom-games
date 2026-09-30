# 021 — Add shell completion and flag completion functions to loom-doom

**Status**: Closed — Implemented loom-doom shell completion and flag completion functions with unit tests
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature
**Related**: 019

---

## 1. Problem & Motivation
Players and developers using `loom-doom` in the terminal should be able to press `<tab>` to auto-complete commands, flag names, flag values (`--mode`, `--render-mode`), and file paths (`--wad`).

## 2. Technical Specification / Findings
- Enable Cobra shell completion command `loom-doom completion [bash|zsh|fish|powershell]`.
- Register shell completions for flags:
  - `--mode`: complete `choco`, `terminal`, `hybrid` with descriptions.
  - `--render-mode`: complete `half`, `quad`, `six` with descriptions.
  - `--wad`: register filename completion filtering for `.wad`, `.WAD` (or generic files).
- Add unit tests verifying `loom-doom completion` output and flag completion functions.

## 3. Implementation & Verification Plan
/goal Add shell completion subcommand and flag completion functions to loom-doom, verified by automated completion tests.

- Update `cmd/loom-doom/main.go` to register completion handlers and flag completion functions.
- Add tests in `cmd/loom-doom/main_test.go` verifying completion command and flag completion candidates.
- Verify `loom-doom completion bash` and `loom-doom __complete --mode ""` behavior.
