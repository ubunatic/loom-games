# Container Install and Runtime Check

`Containerfile` tests the published Go install path without copying or mounting the
repository. The builder installs `snake` and `loom-doom` with `go install` from
`ubunatic.com/loom-games`; `LOOM_GAMES_REF` defaults to `v0.1.4` and can be overridden
when building.

## What the image installs

- `chocolate-doom` is the engine process that Loom Doom supervises. The package supplies
  the executable and SDL runtime libraries; it does not supply the Doom game data.
- `loom-doom wad fetch doom1` downloads the configured shareware IWAD during the image
  build. It decompresses the file, verifies the configured size and SHA-1, then installs
  it under `/root/.local/share/games/doom/doom1.wad`.
- The final stage uses Debian Trixie because the published embedded `libloomdoom.so`
  requires `GLIBC_2.38`; Debian Bookworm's glibc is too old. `/usr/games` is added to
  `PATH` because Debian installs `chocolate-doom` there.
- `ca-certificates` is required for Loom Doom's HTTPS IWAD download.
- `GONOSUMDB` is scoped to `ubunatic.com/loom-games` because the public checksum database
  had not indexed the new vanity module path when this container flow was verified.

## Build and launch

Run from the repository root:

```sh
podman build -f Containerfile -t loom-games-install-test .
podman run --rm -it loom-games-install-test loom-doom --mode terminal --wad doom1
```

The build checks both installed CLIs, the engine executable, and the installed IWAD
path. The launch command starts the actual game in the terminal. Exit with Loom Doom's
quit key or Ctrl-C; `--rm` removes the container after the process exits.

## Frame capture verification

Loom Doom starts Chocolate Doom with `libloomdoom.so` preloaded. The shim intercepts
SDL rendering calls and writes frames into `/dev/shm/loom_doom_shm`; Loom Doom reads the
shared framebuffer and renders it in the terminal. The shared header's first 64-bit
value is the frame sequence counter.

The image was run with `--mode terminal --wad doom1`. The sequence counter advanced from
308 to 716 while the container remained running, confirming that the engine loaded the
IWAD and the shim published live frames.

A bounded rerun on 2026-10-06 read a frame sequence of 200 after three seconds. A host-side
pseudo-terminal was required for Loom Doom's terminal renderer; the Doom engine itself
still ran with SDL's dummy video driver and no host display. The container is an install
and headless-frame smoke fixture, not a cross-platform desktop runner. See
[`studies/2026-10-06-container-and-native-capture-research.md`](studies/2026-10-06-container-and-native-capture-research.md)
for the platform findings and capture direction.

## Container process hygiene

`--rm` only removes a container after its process exits. It does not stop a still-running
game if the Podman client is interrupted. Bound smoke runs with `timeout`, and use a
container name when detaching so it can be explicitly stopped and removed. After a
diagnostic run, check `podman ps -a` and the host process list for `podman`, `conmon`,
`chocolate-doom`, and `loom-doom` processes.

In this session, an unbounded headless Chocolate Doom diagnostic outlived its tool
session and left a container running. It was stopped and removed after discovery. A
later live-frame check used a named container and explicitly stopped and removed it.
