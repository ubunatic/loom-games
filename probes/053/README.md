# Terminal Repaint Benchmark

Run from the repository root with a terminal at least 160 columns by 67 rows:

```sh
go run ./probes/053
```

The demo starts with a centered dark-gray 160×67 area on a dark-blue background. Resize the terminal to add or remove the surrounding area, or use the area controls to change the rectangle. `SIGWINCH` updates the layout after each resize.

The HUD reports target and measured FPS, frame count, elapsed time, frame composition and output write timings, and bytes written. The main compose and write values are moving averages over the last second; parenthesized averages and maximum remain cumulative since the last settings change or resize. Timing values use one decimal place in milliseconds with a 0.1 ms minimum; byte counts above 1 KiB are shown as whole KiB with a `k` suffix. These timings measure work performed by the process and the terminal write call; they do not measure when the terminal finishes displaying a frame.

Changing a render setting or resizing the terminal starts a fresh measurement window and resets the frame count, elapsed time, averages, maximum, and last-frame values. HUD text ends at the last character on each line; each character's background uses the animation color beneath it at 50% brightness.

Press `a` to cycle between no animation, Astra, and a moving rainbow across the whole rectangle. Astra uses deterministic Braille placement, a 150 ms phase cadence, the rectangle's dark-gray background, and a fade into that surface. Both animations are implemented locally so the probe stays independent of Loom's renderer. The HUD spans two key-hint rows and shades each HUD cell's background from the animation beneath it to 50% brightness.

With the background-plus-clear strategy selected, `c` disables the clear operation. The demo then paints only the centered area, leaving surrounding cells as they were; the HUD calls this out so partial repaint behavior is visible.

| Key | Action |
| --- | --- |
| `q` / F10 | Quit |
| Space | Pause or resume |
| `+` / `-` | Grow or shrink width and height |
| Page Up / Page Down | Raise or lower target FPS by 5 (range 1–120) |
| `w` / `W` | Grow or shrink width |
| `h` / `H` | Grow or shrink height |
| `p` | Cycle row, span, and per-cell cursor painting |
| `b` | Cycle full row fill and background-plus-clear strategies |
| `c` | Toggle clearing the screen before each frame |
| `a` | Cycle animations: off, Astra, rainbow |
| `t` | Toggle the alternate screen |

Run `go run ./probes/053 --help` to list all options.

## Command-line options

```sh
go run ./probes/053 --fps 60 --anim astra --paint spans --background fill --clear 1
go run ./probes/053 --tune 2s --fps 60 --altscreen 0
```

`--tune` accepts an optional duration and defaults to `10s`. The duration applies to each candidate: tuning runs the selected baseline, then each alternative paint, background, clear, and animation mode individually, plus alternate screen unless `--altscreen` pins it to `0` or `1`. The final report ranks candidates by the sum of their one-second moving compose and write averages; cumulative averages and maximum write time are included for reference. Press `q` or F10 to stop early and print results collected so far.

| Option | Values |
| --- | --- |
| `--tune [duration]` | Run and rank mode candidates; duration per candidate, default `10s` |
| `--fps` | Target frame rate, 1–120 (default `30`) |
| `--anim`, `-A` | `off`, `astra`, or `rainbow` |
| `--altscreen`, `-t` | Force alternate screen `0` or `1`; locks the `t` key and pins this mode during tuning |
| `--paint`, `-p` | `rows`, `spans`, or `cells` (also `0`–`2`) |
| `--background`, `-b` | `fill` or `clear` (also `0` or `1`) |
| `--clear`, `-c` | Clear before each frame: `0` or `1` |
