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

## 4. Progress
- Plan approved (host, 2026-10-01) with these milestones and refinements:
- M1 (probe A, own build with hook): Chocolate Doom 3.1.1 source tarball, pinned by URL and SHA-256 in
  `probes/041/README.md`. Commit only the hook patch, build script and Go reader; source tree and binaries go
  to a gitignored `probes/041/probe-a/build/`. Own SHM name (not the frame SHM). Block layout with a version field
  and a tic counter so the reader can tell fresh from stale. Go reader test against a fake block, including a
  wrong version and a short block. Record build time, binary size, needed -devel packages, GPL-2 notes and how it
  would replace `/usr/bin/chocolate-doom` in the embed path (034).
- M2 (probe B, frame recognition):
  1. Real fixtures: a small Go tool in `probes/041/probe-b/` that copies the current 320x200 frame from the
     running loom-doom frame SHM to a file (one shot, no game launch by the tool). The host or user runs it during
     play. Until those exist, use WAD-composed stand-ins (STBAR, STTNUM0-9, STTPRCNT, STKEYS0-5 with PLAYPAL),
     labelled as such in the results.
  2. Cases: health 0, 7, 42, 100, 200; ammo 0 and 3 digits; each key slot empty/present; negative cases that must
     report "no status bar" instead of wrong digits: menu over the game, intermission, title screen.
  3. Measure ns per frame (benchmark) against the 28.6 ms budget at 35 FPS, and the error rate per case.
- M3 (report): comparison table (values covered, accuracy, cost per frame, effort, reuse for other games), the
  states B cannot tell apart, and a recommendation in this section. Leave the ticket open for the user.
- M1 blocked (dev-041, no changes): the Chocolate Doom source build needs SDL2 headers; none are installed
  (`pkg-config` finds no sdl2, SDL2_mixer, SDL2_net). Fedora packages: `sdl2-compat-devel SDL2_mixer-devel
  SDL2_net-devel`. User installed them; pkg-config finds sdl2 2.32.72, SDL2_mixer 2.8.1, SDL2_net 2.4.0.
- M1 delivered (`7cdeb39`, probe A hook build): Chocolate Doom 3.1.1 pinned by SHA-256, hook at the end of
  `G_Ticker` publishes a 64-byte seqlock block (`/dev/shm/loom_doom_state_041`), Go reader with tests. Build 21 s,
  binary 3,001,632 bytes; needs only SDL2 (mixer, net, png, samplerate disabled). Quota run passed.
  Host live check (headless, SDL dummy video, no window): host rebuild from scratch ok; `-warp 1 1` gives tic +35/s,
  game_state 0, health 100, ammo 50; attract-mode demos show health and ammo changing (65-100, 1-50) and the title
  screen as game_state 3. Findings for the report: on the title screen `has_player` stays true with health 0, so
  "in game" must come from game_state, not has_player; the menu flag was not exercised (no key input headless).
- M2 delivered (probe B frame recognition): one-shot `cmd/frame-dump` copies the current frame
  SHM to PNG and never launches the game. WAD-composed stand-ins from local `doom1.wad` and `PLAYPAL` cover 19
  cases (health 0/7/42/100/200, ammo 0/123, all three key slots empty/present with STKEYS0-5, menu-over-game,
  intermission, title); results are labelled stand-ins and live accuracy is not measured. Error rate: 0/19. Three
  benchmark runs on Ryzen 5 PRO 5650U: 206,252 / 207,084 / 209,816 ns/frame (mean 207,717 ns, 0 allocations),
  about 0.73% of the 28.6 ms budget at 35 FPS. Quota run passed. Host/user can capture real frames during play.
- M2 reviewed (`8324dc4`): code ok, but 0/19 on stand-ins is circular (fixtures built from the same patches the
  matcher uses). Host real-frame check: hooked binary + `libloomdoom.so` shim run headless (SDL dummy video,
  no window), 20 paired samples of `frame-dump` and the probe A state block during attract-mode demos. Result:
  **0 of 18 in-game frames recognized** ("no status bar"). The captured frame is 320x200 but the picture is
  squeezed to ~266 px wide with an empty band on the right, so all fixed positions miss. Cause is likely the
  host run not using loom-doom's own chocolate-doom arguments/config (027/032 force a native full-width frame).

### M3 Pre-Work / Required Refinements
1. Ground-truth harness `probes/041/ground-truth.sh` (developer writes it, does not run it; the host runs it):
   starts the hooked binary headless (`SDL_VIDEODRIVER=dummy SDL_AUDIODRIVER=dummy`, DISPLAY/WAYLAND_DISPLAY unset,
   `-nosound -nomusic`) with `LD_PRELOAD=libloomdoom.so` and exactly the arguments and config loom-doom passes
   (reuse `internal/doom` runner code or document each flag), plays the attract demos, samples N frame/state pairs
   (frame-dump PNG + read-state) and writes them to a gitignored dir; a Go command scores recognize() against the
   state (health, ammo, status bar vs game_state) and prints per-field accuracy. Pairs one tic apart may differ;
   report those separately instead of counting them as errors.
2. Matching must survive Doom's palette flashes (damage red, pickup gold, radsuit green change all colors): match
   on palette index or a tolerance, not exact RGBA, and say which in the report.
3. Menu detection only checks the main-menu logo `M_DOOM`; note in the report which menus/screens it misses.
4. Then M3 report as planned, with the real-frame numbers from the host's harness run, not the stand-ins.
- M3 pre-work delivered (`092e2ff`, ground-truth harness and palette-tolerant matching). Host ran
  `probes/041/ground-truth.sh -samples 60`: frames are now native full width (geometry fixed by the runner config).
  Scores: status bar 30/47 same-tic, health 0/17, ammo 0/17. Breakdown of the 18 in-game pairs: 12 are the screen
  melt (wipe) from title into the level (tic stuck at 171, frame still shows the title melting), the rest are
  normal E1M1 frames that the matcher still rejects with "no status bar". Example committed as a fixture:
  `probes/041/probe-b/testdata/real-e1m1-h100-a50.png` (hook: health 100, ammo 50; the picture clearly shows
  the status bar with 50 / 100%), plus `real-title.png`.

### M3 Pre-Work Round 2
1. Unit test first: `real-e1m1-h100-a50.png` must give status bar true, health 100, ammo 50; `real-title.png`
   no status bar. Find why STBAR scores below the threshold on a real frame (overdrawn parts: numbers, face,
   arms panel, ammo table; or a color/offset mismatch) and fix the matcher, not the threshold alone.
2. Harness: run long enough to reach several demo levels (e.g. 3-4 min, sample every ~2 s, default -samples
   accordingly), and mark wipe frames (state tic unchanged across consecutive samples while game_state changed)
   so the scorer reports them separately.
- M3 pre-work round 2 delivered (`8e56d4e`, masks over changing HUD parts, per-channel palette tolerance 8).
  Host quota run passed. Host harness run (120 samples, ~4 min of attract demos, 115 in-game, 5 title):
  status bar 119/120, health 114/115, ammo 114/115. The single miss (frame 78) is a screen melt into the next
  demo (state already in the new level at health 100 / ammo 50); rejecting it is correct, but the wipe detector
  flagged 0 wipes, so it does not work. Not covered by these samples: menus, intermission, finale, key icons,
  palette flashes on purpose (demos had damage but no score per flash).

### M3 Report (developer)

#### Measured comparison

| Measure | A — hooked Chocolate Doom build | B — native-frame recognition |
| --- | --- | --- |
| Values covered | Internal game state (level/intermission/finale/title-demo), menu-active flag, player availability, health, and selected-weapon ammo. The hook can be extended to armor, keys, weapons, and other internal values. | Visible status-bar presence, health, ammo, and key slots; current implementation detects the `M_DOOM` main-menu logo. It reads what is drawn, not hidden game state. |
| Accuracy observed | The hook publishes values in a versioned seqlock block; the Go reader validates its ABI version and size. Host live checks observed level state with health 100/ammo 50 and changing health/ammo in demos. No paired accuracy rate was measured. | Host run: status bar 119/120 (99.2%); health 114/115 (99.1%); ammo 114/115 (99.1%). The single miss was a title-to-level screen melt: the hook already reported the new level while the captured frame still showed the wipe. The matcher correctly rejected that transitional picture, but the scorer counted it as a miss. |
| Cost per frame/tic | Publishes once per 35 Hz game tic. The Go SHM reader's time and the hook's CPU cost were not benchmarked. | Earlier M2 benchmark: mean 207,717 ns/frame, 0 allocations, about 0.73% of the 28.6 ms budget at 35 FPS on an AMD Ryzen 5 PRO 5650U. This is a pre-round-2 baseline; the final palette-tolerant matcher was not rebenchmarked. |
| Build and maintenance effort | Three builds took 21–22 seconds each, excluding the source download. The unstripped binary is 3,001,632 bytes (about 2.86 MiB). It needs a C/Autotools toolchain and SDL2 headers. Maintaining the source patch and rebuilding is required. Chocolate Doom is GPL-2-or-later, so distribution must satisfy its license and source obligations. | No game build or source patch. The matcher is inexpensive to run, but each game/HUD needs suitable templates, positions, and palette handling; changes to artwork or layout need maintenance. |
| Reuse for other games | Low without porting the hook into each game's source or adding a game-specific integration. | Broader where a stable framebuffer and HUD templates are available, including games that cannot be rebuilt; recognition remains specific to each HUD/layout. |
| Fit with the current embed path | The hooked build is a separate executable. It cannot replace `/usr/bin/chocolate-doom` by being embedded as `libloomdoom.so`; adopting it requires packaging the executable/runtime assets and changing the launcher. | Works with the existing frame SHM and shim, so it does not require replacing the game binary. |

#### Limits and gaps

- B's 120 samples covered 115 level frames and five title frames across roughly four minutes of attract demos. The wipe detector flagged zero transitions, including the missed screen melt at sample 78; wipe detection remains a known gap. The one miss makes the aggregate rates conservative for reading settled gameplay frames, but it must not be silently removed from the host result.
- B's menu-over-game, intermission, and key-icon cases were only exercised with WAD-composed stand-ins. The host run did not score key slots or deliberately trigger palette flashes. Main-menu logo matching does not identify arbitrary menus, pause screens, or other overlays. Similar-looking frames cannot reveal whether the game is paused, in a particular hidden state, or has a different internal value behind the HUD.
- A's menu flag was not exercised in a live session, and its host checks were sanity checks rather than a paired accuracy study. The current probe publishes only game state, menu-active, player availability, health, and ammo.
- The M2 timing is not a benchmark of the final round-2 matcher; rerun the benchmark if the final per-frame cost is needed for a decision.

#### Recommendation

Use A as the authoritative source for Doom's internal state and values if the project accepts the GPL-2-or-later distribution terms and the separate executable/launcher work. Its values are exact at the source hook and it exposes state that pixels cannot provide. Keep B as a low-cost fallback for games that cannot be rebuilt, and as a possible visual cross-check. The host results show that B reads settled Doom HUD values well, but its transition handling and untested screens do not support treating it as a complete game-state interface. This is a recommendation for the user to decide; the ticket remains open.
