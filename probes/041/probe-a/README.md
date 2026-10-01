# Issue 041 probe A: Chocolate Doom state hook

This throwaway probe builds Chocolate Doom 3.1.1 with a small in-tree hook that
publishes game state, menu state, player health, and the selected weapon's ammo
once per game tic. It does not launch the game.

## Source and build

- Source tag: `chocolate-doom-3.1.1`
- Source URL: <https://codeload.github.com/chocolate-doom/chocolate-doom/tar.gz/refs/tags/chocolate-doom-3.1.1>
- SHA-256: `1edcc41254bdc194beb0d33e267fae306556c4d24110a1d3d3f865717f25da23`
- License: GNU GPL version 2 or later; keep license and source offer obligations in mind before distributing a modified binary.
- Required build tools: C compiler, make, Autoconf/Automake/libtool, pkg-config, and SDL2 development headers (`SDL2-devel`).
- Optional dependencies are disabled for this minimal probe build: SDL2_mixer, SDL2_net, libpng, libsamplerate, and FluidSynth.
- Observed build effort: 21–22 seconds across three builds from Autotools bootstrap/configure through the full upstream build on the current Fedora x86_64 environment (excluding source download).
- Observed hooked binary size: 3,001,632 bytes (about 2.86 MiB), unstripped.

Run `./probes/041/probe-a/build.sh`. The downloaded source, patched tree, binary,
reader executable, and measured `build_seconds`/`binary_bytes` are kept under the
ignored `build/` directory.

The intended runtime embed path is a replacement engine binary: issue 034 currently
embeds `libloomdoom.so`, which intercepts SDL and depends on an external
`/usr/bin/chocolate-doom`. The hooked build is a separate executable and cannot
be installed by embedding it as that preload library. Making it the engine would
require packaging its executable and runtime assets, then changing the process
launcher to invoke it. A source bundle also carries GPL-2 distribution terms.

## SHM ABI and reader

The hook writes to `/dev/shm/loom_doom_state_041`, separate from the framebuffer
SHM. The fixed 64-byte little-endian block is:

| Offset | Size | Value |
| ---: | ---: | --- |
| 0 | 4 | ABI version (`1`) |
| 4 | 4 | Block size (`64`) |
| 8 | 8 | Sequence counter; odd while writing, even when stable |
| 16 | 8 | Doom game tic, useful for detecting a stale/non-advancing writer |
| 24 | 4 | `gamestate_t`: 0 level, 1 intermission, 2 finale, 3 title/demo |
| 28 | 4 | Menu active (`0`/`1`) |
| 32 | 4 | Player available (`0`/`1`) |
| 36 | 4 | Health, or `-1` without a player |
| 40 | 4 | Ammo for the selected weapon, or `-1` when absent/not applicable |
| 44 | 20 | Reserved, zero-filled |

The Go reader is tested against a fake block for normal reads, a version mismatch,
and a truncated block. For a live session, run the reader while the host/user runs
the hooked game: `go run ./probes/041/probe-a/cmd/read-state`.

No game launch is included in this probe. This is an exact-value proof of concept;
the live SHM publisher remains to be exercised by the host/user.
