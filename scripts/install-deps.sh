#!/usr/bin/env bash
# Install the system dependencies of loom-games on CachyOS/Arch or Ubuntu/Debian.
# Run through `make deps`. ASSUME_YES=1 skips the package manager prompts.
#
# CachyOS/Arch: packages from the official repos (no AUR); Chocolate Doom is not
# packaged there, so it is built from its upstream release tag into PREFIX.
# Ubuntu/Debian: everything, including Chocolate Doom, comes from apt.
set -euo pipefail

doom_version=3.1.1
prefix=${PREFIX:-$HOME/.local}

fail() { echo "❌ $*" >&2; exit 1; }

as_root() {
  if [ "$(id -u)" -eq 0 ]; then "$@"
  else command -v sudo >/dev/null || fail "sudo is missing; run as root or install it"
    sudo "$@"
  fi
}

install_arch() {
  local yes=()
  if [ -n "${ASSUME_YES:-}" ]; then yes=(--noconfirm); fi
  # -Syu: Arch does not support installing from a refreshed database without upgrading.
  as_root pacman -Syu --needed "${yes[@]}" \
    ca-certificates git gcc make go cmake pkgconf python \
    sdl2-compat sdl2_mixer sdl2_net sdl3 libpng libsamplerate \
    fluidsynth soundfont-fluid # MIDI music for the goom engine

  if PATH="$PATH:$prefix/bin" command -v chocolate-doom >/dev/null; then
    echo "✅ chocolate-doom already installed"
    return
  fi
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  git clone --depth 1 --branch "chocolate-doom-$doom_version" \
    https://github.com/chocolate-doom/chocolate-doom "$tmp/src"
  cmake -S "$tmp/src" -B "$tmp/build" -DCMAKE_BUILD_TYPE=Release -DCMAKE_INSTALL_PREFIX="$prefix"
  cmake --build "$tmp/build" --parallel "$(nproc)" --target chocolate-doom
  # Upstream's CMake files have no install rules: copy the binary ourselves.
  install -D -m 0755 "$tmp/build/src/chocolate-doom" "$prefix/bin/chocolate-doom"
  "$prefix/bin/chocolate-doom" -version
  case ":$PATH:" in
    *":$prefix/bin:"*) ;;
    *) echo "⚠️  add $prefix/bin to your PATH to use chocolate-doom outside of make" ;;
  esac
}

install_debian() {
  local yes=()
  if [ -n "${ASSUME_YES:-}" ]; then yes=(-y); fi
  as_root apt-get update
  local packages=(ca-certificates git gcc libc6-dev make golang-go chocolate-doom pkgconf
    libsdl2-dev libsdl2-mixer-dev
    fluid-soundfont-gm) # SDL headers and MIDI music: goom engine (make build-goom)
  # SDL3 is optional (capture mode falls back to SDL2) and missing on older releases.
  if apt-cache show libsdl3-0 >/dev/null 2>&1; then packages+=(libsdl3-0); fi
  as_root apt-get install "${yes[@]}" "${packages[@]}"
}

[ -r /etc/os-release ] || fail "/etc/os-release not found"
. /etc/os-release
case " ${ID:-} ${ID_LIKE:-} " in
  *" arch "*) install_arch ;;
  *" ubuntu "* | *" debian "*) install_debian ;;
  *) fail "unsupported system '${ID:-unknown}': CachyOS/Arch and Ubuntu/Debian only" ;;
esac
