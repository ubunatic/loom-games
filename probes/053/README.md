# Terminal Repaint Benchmark

Run from the repository root with a terminal at least 160 columns by 67 rows:

```sh
go run ./probes/053
```

The demo starts with a centered light-gray 160×67 area on a dark-blue background. Resize the terminal to add or remove the surrounding area, or use the area controls to change the rectangle. `SIGWINCH` updates the layout after each resize.

The HUD reports target and measured FPS, frame count, elapsed time, current and average frame composition time, current, average, and maximum output write time, and bytes written. Timing values use one decimal place in milliseconds with a 0.1 ms minimum; byte counts above 1 KiB are shown as whole KiB with a `k` suffix. These timings measure work performed by the process and the terminal write call; they do not measure when the terminal finishes displaying a frame.

With the background-plus-clear strategy selected, `c` disables the clear operation. The demo then paints only the centered area, leaving surrounding cells as they were; the HUD calls this out so partial repaint behavior is visible.

| Key | Action |
| --- | --- |
| `q` | Quit |
| Space | Pause or resume |
| `+` / `-` | Grow or shrink width and height |
| `]` / `[` | Raise or lower target FPS by 5 (range 1–120) |
| `w` / `W` | Grow or shrink width |
| `h` / `H` | Grow or shrink height |
| `p` | Cycle row, span, and per-cell cursor painting |
| `b` | Cycle full row fill and background-plus-clear strategies |
| `c` | Toggle clearing the screen before each frame |
| `a` | Toggle the alternate screen |

Run `go run ./probes/053 --help` to see the frame-rate option.
