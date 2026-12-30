#!/usr/bin/env bash
set -euo pipefail

probe=$(cd -- "$(dirname -- "$0")" && pwd)
repo=$(dirname "$(dirname "$probe")")
wad=$(realpath -- "${1:?usage: bash probes/082/run.sh /path/to/doom1.wad}")
test -r "$wad"
work=$(mktemp -d "${TMPDIR:-/tmp}/loom-hud082.XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
version=chocolate-doom-3.1.1
archive="$work/source.tar.gz"
curl -fsSL --max-time 60 "https://codeload.github.com/chocolate-doom/chocolate-doom/tar.gz/refs/tags/$version" -o "$archive"
printf '1edcc41254bdc194beb0d33e267fae306556c4d24110a1d3d3f865717f25da23  %s\n' "$archive" | sha256sum -c
mkdir "$work/source"
tar -xzf "$archive" --strip-components=1 -C "$work/source"
python3 "$probe/instrument.py" "$work/source"
if ! { cmake -S "$work/source" -B "$work/build" -G Ninja -DENABLE_SDL2_MIXER=OFF -DENABLE_SDL2_NET=OFF &&
       cmake --build "$work/build" --target chocolate-doom --parallel 4; } >"$work/build.log" 2>&1; then
    cat "$work/build.log" >&2
    exit 1
fi
make -C "$repo" doom-shim
python3 "$probe/observe.py" "$work" "$work/build/src/chocolate-doom" "$repo/libloomdoom.so" "$wad"
