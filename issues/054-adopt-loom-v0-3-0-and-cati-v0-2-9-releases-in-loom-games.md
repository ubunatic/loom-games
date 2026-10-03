# 054 — Adopt Loom v0.3.0 and Cati v0.2.9 releases in loom-games

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Performance
**Related**: 040

---

## 1. Problem & Motivation
Loom and Cati have released new versions (`ubunatic.com/loom v0.3.0` and `ubunatic.com/cati v0.2.9`).
`loom-games` is currently pinned to `ubunatic.com/loom v0.2.18` and `ubunatic.com/cati v0.2.6`, and has legacy imports referencing `codeberg.org/ubunatic/loom`.
Cati v0.2.9 includes zero-allocation fastpaths for sextant and pixel-matched rendering modes (`s2`, `h2`), pure geometry planning, and critical performance and rendering fixes that benefit `loom-doom`.

## 2. Technical Specification / Findings
1. Upgrade `go.mod` dependencies:
   - `ubunatic.com/loom` -> `v0.3.0`
   - `ubunatic.com/cati` -> `v0.2.9`
2. Replace legacy import paths `codeberg.org/ubunatic/loom` with `ubunatic.com/loom` throughout `loom-games`.
3. Update renderers and callers in `internal/doom/render.go` to leverage Cati v0.2.9 optimizations and API improvements.
4. Fix any broken tests (such as `TestDrawSnakeUsesSpecHeadSymbolAndTheme` in `internal/tui/views_food_test.go`).

## 3. Implementation & Verification Plan
- Run `go get ubunatic.com/loom@v0.3.0 ubunatic.com/cati@v0.2.9` and `go mod tidy`.
- Update code and verify with `go build ./...` and `go test ./...`.
- Benchmark `loom-doom` rendering performance.
