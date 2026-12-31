# Go-rendered native main menu

The Go preview uses the same 120×52-cell canvas and main-menu layout as
`../loom-doom-native-hud-panel-main.ansi`. Its background is live E1M1 rather
than the Python preview's synthetic hallway. It captures the actual engine
frame and active WAD patches without starting a terminal session.

From the `loom-games` root, with the local Go workspace active:

```sh
export LOOM_DOOM_MENU_FRAME_OUT=/tmp/loom-doom-main.frame
(cd ../goom && go test ./engine -run '^TestNativeMainMenuFrame$' -count=1)
LOOM_DOOM_MENU_FRAME_IN="$LOOM_DOOM_MENU_FRAME_OUT" \
LOOM_DOOM_MENU_ANSI_OUT=/tmp/loom-doom-main.ansi \
  go test ./internal/doom -run '^TestDumpNativeMainMenuANSI$' -count=1
cat /tmp/loom-doom-main.ansi
```

The capture test uses the fork's `data/DOOM1.WAD` unless `LOOM_DOOM_MENU_WAD`
points to another copy of `doom1.wad`.

## Frame compatibility

The loom runner opts in via `LOOM_DOOM_MENU_OVERLAY=1` alongside FullView.
Without that capability, goom keeps baking the logo and skull into the scene.
The existing header, stats, face and 512-byte overlay prefix are unchanged.
Byte 472 of that overlay identifies the optional main-menu extension (version
1); bytes 474–475 give its length in little-endian. The tail immediately after
the legacy overlay carries two patches (logo then current skull), each stored
as little-endian `u16` width and height followed by tightly packed RGBA.
The reader checks the version, mapping length and exact patch sizes before
using the tail; legacy message and label fields remain readable independently.
