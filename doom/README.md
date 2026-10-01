# LOOM DOOM

Install and launch LOOM DOOM on a Linux desktop:

```sh
./doom/install.sh
```

The installer installs the native Chocolate Doom engine through a supported
Linux package manager when needed, downloads Freedoom Phase 1, verifies its
SHA-256 checksum, and launches the game. Freedoom is a complete free game with
original content compatible with Doom engines; this installer does not fetch
copyrighted Doom game data.

After installation, launch it again with:

```sh
chocolate-freedoom
```

Or run the enhanced Go terminal/hybrid/capture client:

```sh
loom-doom --mode capture
```

The installer needs `curl`, `unzip`, and `sha256sum`. If your Linux
distribution is not detected, install the `chocolate-doom` package yourself and
rerun the installer. Ensure `~/.local/bin` is on your `PATH` to use
`chocolate-freedoom` from a terminal.

Upstream projects:

- [Chocolate Doom](https://www.chocolate-doom.org/)
- [Freedoom](https://freedoom.github.io/)
