#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
shm_file=/dev/shm/loom_doom_shm
probe=$(mktemp)
trap 'rm -f "$probe" "$shm_file"' EXIT

sdl_library=$(ldconfig -p | awk '/libSDL2-2\.0\.so\.0 \(/ { print $NF; exit }')
if test -z "$sdl_library"
then
   printf 'SDL2 runtime library was not found by ldconfig.\n' >&2
   exit 2
fi
cc "$repo_root/doom/shim/test_capture.c" -o "$probe" "$sdl_library"
rm -f "$shm_file"
LD_PRELOAD="$repo_root/libloomdoom.so" xvfb-run -a "$probe"
python3 - "$shm_file" <<'PY'
import mmap
import os
import struct
import sys
import time

path = sys.argv[1]
size = 64 + 320 * 200 * 4
with open(path, "r+b", buffering=0) as f:
    with mmap.mmap(f.fileno(), size, access=mmap.ACCESS_READ) as view:
        for _ in range(100):
            first = struct.unpack_from("=Q", view, 0)[0]
            width, height, pitch, fmt = struct.unpack_from("=IIII", view, 8)
            pixels = view[64:]
            second = struct.unpack_from("=Q", view, 0)[0]
            if first == second and first % 2 == 0 and first > 0:
                if (width, height, pitch, fmt) != (320, 200, 1280, 2):
                    raise SystemExit(f"bad header: {width}x{height}, pitch={pitch}, format={fmt}")
                if not any(pixels):
                    raise SystemExit("frame payload is all zero")
                print(f"captured stable frame seq={first}, {width}x{height}, {len(pixels)} bytes")
                break
            time.sleep(0.01)
        else:
            raise SystemExit("no stable captured frame found")
PY
