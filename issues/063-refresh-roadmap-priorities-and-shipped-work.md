# 063 — Refresh roadmap priorities and shipped work

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Documentation
**Related**: [Roadmap](../docs/Roadmap.md), [061](061-verify-and-finish-capture-mode-grab-bindings-live-check-sdl2-parity-key-tests.md), [062](062-live-verify-shift-f11-render-mode-cycle-in-the-grabber.md)

---

## 1. Problem & Motivation
`docs/Roadmap.md` says its immediate focus is Snake modernization and lists issues 016 and 011 under "Now". Both tickets are closed. The current open queue includes Doom capture-mode live verification (061, 062), while the Doom render and capture work has moved substantially since the roadmap's 2026-10-01 hook/takeover update. Readers cannot use the roadmap to tell what is active now.

## 2. Technical Specification / Findings
On 2026-10-04, `harnez find -d . issues -a status:open` listed 061 and 062 as open. `harnez find -d . issues -a status:closed` lists 016 and 011 as closed. Recent commits added transparent clear mode, stale-frame/startup fixes, capture grab controls, and Shift-F11 render-mode cycling; the roadmap does not summarize these milestones or the remaining verification work.

## 3. Implementation & Verification Plan
Refresh Now/Next/Later to agree with the actual open issue queue, move completed Snake work to Shipped where appropriate, and summarize recent Doom capture/render milestones with links to their tickets. Verify every linked ticket exists and the stated status matches `harnez find -d . issues -a status:open` / `status:closed` and `harnez index -d .`.
