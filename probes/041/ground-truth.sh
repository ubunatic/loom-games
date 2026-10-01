#!/bin/sh
set -eu

repo=$(git rev-parse --show-toplevel)
unset DISPLAY WAYLAND_DISPLAY
export SDL_VIDEODRIVER=dummy
export SDL_AUDIODRIVER=dummy

exec go -C "$repo" run ./probes/041/probe-b/cmd/ground-truth "$@"
