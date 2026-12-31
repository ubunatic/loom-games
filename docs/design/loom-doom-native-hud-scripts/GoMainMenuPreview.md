# Go-rendered native menu previews

The Go previews use actual E1M1 frames, rather than the Python previews'
synthetic backgrounds. They use the engine's active WAD patches and normal
menu input handling, but do not require a terminal session.

From the `loom-games` root, with the local Go workspace active:

```sh
export LOOM_DOOM_MENU_CAPTURE_DIR=/tmp/loom-doom-go-menus
mkdir -p "$LOOM_DOOM_MENU_CAPTURE_DIR"
(cd ../goom && go test ./engine -run '^TestNativeMenuFrames$' -count=1)
go test ./internal/doom -run '^TestDumpNativeMenuANSI$' -count=1
cat "$LOOM_DOOM_MENU_CAPTURE_DIR/main.ansi"
```

The capture test uses the fork's `data/DOOM1.WAD` unless `LOOM_DOOM_MENU_WAD`
points to another copy of `doom1.wad`. `episode-narrow.ansi` is 80 columns
wide; `load.ansi` and `save.ansi` still show the engine's original rendering.

## Frame compatibility

The loom runner opts in via `LOOM_DOOM_MENU_OVERLAY=2` alongside FullView.
Legacy readers do not request the clean-scene payload, and older writers
ignore the capability. The original header, stats, face and 512-byte overlay
prefix are unchanged. Byte 472 of the overlay holds the extension version (1);
bytes 474–475 give its length in little-endian. The tail immediately after the
legacy overlay starts with a little-endian `u16` JSON metadata length, then the
metadata, then two patches (logo and current skull). A patch is two
little-endian `u16` dimensions and tightly packed RGBA, or zero dimensions if
absent. The decoder checks the version, mapping length and exact patch sizes
before using the tail; legacy message and label fields remain independent.
