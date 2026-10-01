# Issue 041 probe B: native-frame HUD recognition

This probe reads the existing frame SHM without launching or controlling the
game. `cmd/frame-dump` copies one stable 320×200 RGBA frame to PNG:

```sh
go run ./probes/041/probe-b/cmd/frame-dump /tmp/loom-doom-frame.png
go run ./probes/041/probe-b/cmd/recognize /tmp/loom-doom-frame.png
```

The host/user runs that command during live play to create real captures. No live
capture was available during this probe, so the reported fixtures are explicitly
labelled WAD-composed stand-ins and stay in the ignored `build/` directory. The
second command applies the IWAD patch templates to a captured or stand-in PNG and
prints the recognized state as JSON.

## Stand-ins and cases

Generate the fixtures from the installed shareware IWAD and its first `PLAYPAL`
palette:

```sh
go run ./probes/041/probe-b/cmd/measure \
  -wad "$HOME/.local/share/games/doom/doom1.wad" \
  -out probes/041/probe-b/build/stand-ins
```

The generator decodes `STBAR`, `STTNUM0`–`STTNUM9`, `STTPRCNT`, and `STKEYS0`–`STKEYS5`.
It composes 19 frames: health 0, 7, 42, 100, and 200; ammo 0 and 123; each of the
three key slots empty and present with both card/skull patch variants; plus menu
over gameplay, intermission (`WIMAP0`), and title (`TITLEPIC`) negatives. The menu
stand-in overlays `M_DOOM` and `M_NGAME`; the matcher treats the observed `M_DOOM`
menu logo as a reason to return “no status bar,” even though the underlying game
status bar remains visible.

The template matcher reads the fixed vanilla Doom HUD positions and compares
opaque WAD patch pixels against the RGBA frame. It requires at least 82% of the
`STBAR` pixels and 92% of digit/key patch pixels to match. It checks the main menu
logo at its vanilla screen position first. The per-case classification and
aggregate error rate are written to `build/stand-ins/RESULTS.txt`.

Observed stand-in result: **0 errors / 19 cases (0.00%)**. These are composed
fixtures, not captured play; accuracy on live frames remains unmeasured.

## Cost

Benchmark the production WAD patches when the local IWAD is present:

```sh
go test -run='^$' -bench=BenchmarkRecognizeFrame -benchmem -count=3 ./probes/041/probe-b
```

On the current AMD Ryzen 5 PRO 5650U environment, three runs measured 206,252,
207,084, and 209,816 ns/frame (mean 207,717 ns, 0 allocations). That is about
0.73% of the 28.6 ms budget at 35 FPS. The benchmark includes menu, status-bar,
digit, and key template comparisons on a WAD-composed 320×200 frame.

Frame recognition can infer a title/intermission/menu overlay only from visible
art. A menu logo can distinguish the vanilla main menu, while custom menus,
altered patches, palette effects outside the WAD's PLAYPAL palettes, partial
overlays, and other WADs need different templates. The displayed health/ammo
can also be stale in a paused or obscured scene; the frame cannot expose exact
internal game state or distinguish all hidden states. Real frame fixtures
should be captured before drawing conclusions about those cases.

## Host real-frame ground truth

From the repository root, run `probes/041/ground-truth.sh`. This starts the
hooked probe-A executable through `internal/doom.Runner` in terminal mode, so
the game receives loom-doom's `-geometry 320x200 -nogui` arguments and private
config with `aspect_ratio_correct 0` and `novert 0`. It adds `-nosound` and
`-nomusic`, uses dummy SDL video/audio, unsets both display variables, and
preloads the loom-doom shim. No player input is sent, so Chocolate Doom's
attract demos run. Logs, paired samples, and frames go under ignored
`probes/041/results/ground-truth/`.

Defaults use the M1 build, `libloomdoom.so`, and
`~/.local/share/games/doom/doom1.wad`. Optional arguments pass to the Go
command, for example `-samples 60`, `-interval 1s`,
`-binary /path/to/chocolate-doom-hooked`, `-shim /path/to/libloomdoom.so`, or
`-wad /path/to/doom1.wad`. By default it samples 120 frames two seconds apart
(about four minutes). `pairs.jsonl`
stores both state snapshots around each copied PNG. Same-tic pairs are scored
separately. Pairs whose state advances one tic during copying are reported as
asynchronous and count as correct if recognition agrees with either boundary
snapshot. Other racing samples are listed as skipped. The summary prints
status-bar/game-state, health, and ammo accuracy for both groups. This command
launches the game and is for the host to run. Wipe frames are tagged when
consecutive samples retain the same tic but change game state; they are listed
separately and excluded from accuracy scores.

The real E1M1 fixture tests a visible health 100/ammo 50 HUD and the title
fixture tests status-bar rejection. STBAR scoring masks the variable regions
Doom redraws over it (numbers, face, arms, armor, keys, and ammo table) and
checks the remaining static bar against the WAD palettes.

Matcher templates retain their PLAYPAL indices and compare against each
palette in the WAD's PLAYPAL lump with an 8-level per-channel RGB tolerance.
This handles the captured fixture's small gamma shift as well as Doom damage,
bonus, and radiation palettes without weakening the match to a broad color
range.
