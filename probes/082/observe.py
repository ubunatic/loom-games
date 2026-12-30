#!/usr/bin/env python3
"""Drive live Doom through Loom's SDL input queue; report evidence, not images."""
import hashlib
import mmap
import os
import struct
import subprocess
import sys
import time
from pathlib import Path


META = struct.Struct("=6i")
WIDTH, HEIGHT = 320, 200
SCENE = WIDTH * HEIGHT
FACE = 32 * 32
SIZE = META.size + 256 * 4 + SCENE + 2 * FACE


def send(ring, scancode, down):
    head, tail = struct.unpack_from("=II", ring)
    if (head - tail) % (1 << 32) >= 256:
        raise RuntimeError("Doom input ring full")
    off = 64 + (head % 256) * 56
    ring[off:off + 56] = bytes(56)
    struct.pack_into("=I", ring, off, 0x300 if down else 0x301)
    ring[off + 12] = int(down)
    struct.pack_into("=II", ring, off + 16, scancode, (1 << 30) | scancode)
    struct.pack_into("=I", ring, 0, (head + 1) % (1 << 32))


def sample(record):
    tic, hp, damage, x, y, angle = META.unpack_from(record)
    start = META.size + 256 * 4
    scene = record[start:start + SCENE]
    one = record[start + SCENE:start + SCENE + FACE]
    two = record[-FACE:]
    mask = bytes(a == b for a, b in zip(one, two))
    if not 0 < sum(mask) < FACE:
        raise RuntimeError(f"missing face ink or transparency at tic {tic}")
    # 194x67, one Loom status row: fitViewport chooses 160x50 cells, with
    # ten cells (20 image subpixels) beside each edge of the 140x9 HUD.
    # The scene scales to 320x150 subpixels: output rows 123..149 sample
    # input rows 164..199. Compare indices, so palette flashes alone cannot pass.
    left = b"".join(scene[row:row + 20] for row in range(164 * WIDTH, SCENE, WIDTH))
    right = b"".join(scene[row - 20:row] for row in range(165 * WIDTH, SCENE + 1, WIDTH))
    face = bytes(a if m else 0 for a, m in zip(one, mask)) + mask
    return tic, hp, damage, (x, y, angle), left, right, face


def inspect(work, engine, shim, wad):
    (work / "doom.cfg").write_text("screenblocks 11\n")
    (work / "extra.cfg").write_text("aspect_ratio_correct 0\nvanilla_keyboard_mapping 0\nshow_endoom 0\n")
    frames = work / "frames"
    frames.touch()
    input_path = work / "input"
    log_path = work / "engine.log"
    with input_path.open("w+b") as input_file, frames.open("rb") as stream, log_path.open("w+") as log:
        input_file.truncate(64 + 256 * 56 + 64)
        with mmap.mmap(input_file.fileno(), 0) as ring:
            env = dict(os.environ, SDL_VIDEODRIVER="dummy", SDL_RENDER_DRIVER="software",
                       LOOM_DOOM_WASD="0", LD_PRELOAD=shim, HUD082_FRAMES=str(frames),
                       LOOM_DOOM_INPUT_SHM=str(input_path), LOOM_DOOM_FRAME_SHM=str(work / "shm"))
            args = [engine, "-iwad", wad, "-warp", "1", "8", "-skill", "4", "-nomonsters",
                    "-nosound", "-nogui", "-geometry", "320x200", "-window",
                    "-config", str(work / "doom.cfg"), "-extraconfig", str(work / "extra.cfg")]
            proc = subprocess.Popen(args, env=env, stdin=subprocess.DEVNULL, stdout=log, stderr=log)
            motion = idle = hit = prev = None
            steps = iter([(40, 82, True), (67, 82, False)])
            step = next(steps, None)
            first = None
            count = 0
            try:
                deadline = time.monotonic() + 16
                while time.monotonic() < deadline:
                    if proc.poll() is not None:
                        raise RuntimeError(f"Doom exited: {proc.returncode}")
                    offset = stream.tell()
                    record = stream.read(SIZE)
                    if len(record) < SIZE:
                        stream.seek(offset)
                        time.sleep(0.01)  # wait for the real external producer
                        continue
                    cur = sample(record)
                    count += 1
                    if first is None:
                        first = cur
                    delta = cur[0] - first[0]
                    if prev:
                        if (not idle and cur[1] == prev[1] == 100
                                and cur[3:6] == prev[3:6] and cur[6] != prev[6]):
                            idle = (prev, cur)
                        if (not motion and cur[3][:2] != prev[3][:2]
                                and cur[4] != prev[4] and cur[5] != prev[5]):
                            motion = (prev, cur)
                        if not hit and cur[1] < prev[1] and cur[2] > 0 and cur[6] != prev[6]:
                            hit = (prev, cur)
                    if idle and motion and hit:
                        break
                    while step and delta >= step[0]:
                        send(ring, *step[1:])
                        step = next(steps, None)
                    prev = cur
                if not (idle and motion and hit):
                    raise RuntimeError(f"incomplete evidence: samples={count} idle={bool(idle)} "
                                       f"motion={bool(motion)} damage={bool(hit)} "
                                       f"last={prev[:4] if prev else None}")
            except BaseException:
                log.seek(0)
                print(log.read(), file=sys.stderr)
                raise
            finally:
                if proc.poll() is None:
                    proc.terminate()
                    try:
                        proc.wait(timeout=3)
                    except subprocess.TimeoutExpired:
                        proc.kill()
                        proc.wait()
    print(f"Chocolate Doom 3.1.1 / SDL dummy / E1M8: {count} same-frame scene + face samples")
    print("194x67 with one status row: 160x50 viewport, centered 140x9 HUD footprint, 10 live columns per side")
    for what, pair in (("idle face", idle), ("moving scene", motion), ("damage face", hit)):
        a, b = pair
        dh = lambda data: hashlib.sha256(data).hexdigest()[:12]
        print(f"{what}: tic {a[0]}->{b[0]} HP {a[1]}->{b[1]} damage {a[2]}->{b[2]} "
              f"position {a[3][:2]}->{b[3][:2]} left {dh(a[4])}->{dh(b[4])} "
              f"right {dh(a[5])}->{dh(b[5])} face {dh(a[6])}->{dh(b[6])}")


if __name__ == "__main__":
    inspect(Path(sys.argv[1]), *sys.argv[2:])
