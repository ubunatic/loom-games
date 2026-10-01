# 042 — Detect Doom game state, active UI parts and their values and show them on an extended HUD page

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: 041 (approach, blocks this), 037/038 (grab HUD), 043 (replacement spec)

---

/goal loom-doom knows at every frame which game state it is in, which UI parts are active and what they show,
and reports it on an extended page of the grab HUD, with tests and a user live check; or stop and report when
blocked on a user decision.

## 1. Problem & Motivation
User roadmap Phase 1 (2026-10-01): hook into the game so loom-doom can later replace UI parts with native TUI
elements (Phase 2, 043-046). The data must be cheap enough to read every frame.

## 2. Technical Specification / Findings
Uses the approach chosen in 041. What to detect (user list):
- Game state: splash, title, menu, in game, level end (intermission), cinematic (finale/text screens), game over
  (player dead), demo playback.
- Active UI parts: status bar (game HUD), 3D view, automap, menu (which one), overlays (messages, pause).
- Content: menu labels and selected item, ammo/health/armor, ammo table (current and max per type), owned
  weapons, current weapon, keycard icons, face state, messages.
Shape: one Go struct (snapshot per frame) behind a small game-hook interface, so other games can provide their
own hooks later (043).

## 3. Implementation & Verification Plan
- Hook interface and Doom implementation; tests on fixed inputs (state blocks or frame fixtures, per 041).
- Extended HUD page (e.g. F12 cycles HUD pages) showing state, active parts and values; tests for layout and
  small terminals like 037.
- User live check: values follow play (title, menu, in game, pickup, damage, death, level end).
