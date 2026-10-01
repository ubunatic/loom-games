#!/usr/bin/env bash
set -euo pipefail

script_dir=$(dirname "$(realpath "$0")")
repo_root=$(git -C "$script_dir" rev-parse --show-toplevel)
build_dir="$script_dir/build"
source_dir="$build_dir/source"
archive="$build_dir/chocolate-doom-3.1.1.tar.gz"
url="https://codeload.github.com/chocolate-doom/chocolate-doom/tar.gz/refs/tags/chocolate-doom-3.1.1"
sha256="1edcc41254bdc194beb0d33e267fae306556c4d24110a1d3d3f865717f25da23"

mkdir -p "$build_dir"
if ! test -f "$archive"
then curl -fL --retry 2 "$url" -o "$archive"
fi
printf '%s  %s\n' "$sha256" "$archive" | sha256sum --check --status

if test -d "$source_dir"
then rm -rf "$source_dir"
fi
mkdir -p "$source_dir"
tar -xzf "$archive" --strip-components=1 -C "$source_dir"
patch --ignore-whitespace -d "$source_dir" -p1 < "$script_dir/hook.patch"

started=$(date +%s)
(cd "$source_dir" && ./autogen.sh --disable-sdl2mixer --disable-sdl2net --without-libpng --without-libsamplerate --without-fluidsynth)
make -C "$source_dir" -j"$(getconf _NPROCESSORS_ONLN)"
elapsed=$(($(date +%s) - started))
binary="$source_dir/src/chocolate-doom"
cp "$binary" "$build_dir/chocolate-doom-hooked"
size=$(stat -c '%s' "$build_dir/chocolate-doom-hooked")
printf 'build_seconds=%s\nbinary_bytes=%s\nsource_sha256=%s\n' "$elapsed" "$size" "$sha256" \
    | tee "$build_dir/measurements.txt"
printf 'Binary: %s\n' "$build_dir/chocolate-doom-hooked"

go -C "$repo_root" build -o "$build_dir/read-state" ./probes/041/probe-a/cmd/read-state
