# 041 — Probe two ways to read Doom game state: own build with a hook vs reading the frame

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Research
**Related**: 042-046 (game hook roadmap), 018 (SHM shim), loom 241 (grab library)

---

/goal A measured recommendation, recorded in this ticket, for how loom-doom reads game state and HUD values:
(A) our own Doom build with a hook that publishes state, (B) recognition from the 320x200 frame, or both; with
throwaway probes for each and a user decision on the result; or stop and report when blocked on a user decision.

## 1. Problem & Motivation
User roadmap (2026-10-01), Phase 1 "hook into the game": know the game state, the active UI parts and the values
they show, efficiently, for an extended HUD (042) and later for replacing UI parts with TUI elements (043-046).
The approach decides the design of all of these, so it is probed first (`docs/Canary.md`).

## 2. Technical Specification / Findings
- The installed `/usr/bin/chocolate-doom` (Fedora `chocolate-doom-3.1.1-1.fc44`) is stripped and exports no data
  symbols, so the LD_PRELOAD shim cannot look up `gamestate`, `menuactive`, `players[]` etc. by name.
- A. Own build (chocolate-doom or doomgeneric from source, embedded like `libloomdoom.so` in 034): a small hook
  writes a state block into SHM once per tic (35/s): game state (title/demo, level, intermission, finale), menu
  and current item, automap, pause, player health/armor/ammo/max ammo/weapons owned/current weapon/keys, messages.
  Exact values; cost is a build pipeline and a binary to ship. Fits "each game provides its hooks".
- B. Frame recognition: status bar (y 168-199), its digit fonts, key icons and menu patches sit at fixed positions,
  so exact template matching on the native frame can read values with the stock binary and could work for games we
  cannot rebuild. Game state is only inferred (e.g. status bar visible -> in game).
- Possible hybrid: A for Doom, B as the generic fallback for other games.

## 3. Implementation & Verification Plan
- Probe A: build the chosen source with a hook, publish 3-4 values (game state, menu active, health, ammo) to SHM,
  read them in Go; note build effort, binary size, license (GPL-2) and how it fits the embed/install path.
- Probe B: read health, ammo and one key icon from captured frames (fixtures from real play) by template match;
  measure cost per frame at 35 FPS and the error rate on the fixtures; list which states it cannot tell apart.
- Report a comparison table (values covered, accuracy, cost per frame, effort, reuse for other games) and a
  recommendation; the user decides. Probes are throwaway unless the user says to keep them.
