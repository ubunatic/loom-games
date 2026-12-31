#!/usr/bin/env python3
"""Focused tweak sheet blending ORIG and BEVL label styles on a metal plate.

Usage:
    python3 docs/design/loom-doom-native-hud-scripts/labels_tweak.py [out.ansi]

Default output: docs/design/loom-doom-native-hud-labels-tweak.ansi
"""
import os
import random
import sys

SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
if SCRIPT_DIR not in sys.path:
    sys.path.insert(0, SCRIPT_DIR)

import labels as L

OUT = sys.argv[1] if len(sys.argv) > 1 else "docs/design/loom-doom-native-hud-labels-tweak.ansi"

COLS, ROWS = 86, 24
W, H = COLS * 2, ROWS * 3


def draw_variant(cv, xs, y0, words, ramp, shadow_rgb=(28, 28, 28), shade_delta=None,
                 bevel=(0, 0, 0, 0), grain=0, gap=1):
    """Draw aligned words using ORIG_FONT with tunable ramp, shadow, bevel, and grain.

    bevel = (up, left, down, right) additive deltas on exposed edges.
    """
    up_d, lt_d, dn_d, rt_d = bevel
    for x0, word in zip(xs, words):
        fill = {}
        x = x0
        for ch in word:
            rows = L.ORIG_FONT[ch]
            w = len(rows[0])
            for j, r in enumerate(rows):
                for i, c in enumerate(r):
                    if c == "#":
                        fill[(x + i, y0 + j)] = (i, j)
            x += w + gap

        shadow = {(px + 1, py + 1) for px, py in fill} - set(fill)
        for px, py in shadow:
            if 0 <= px < W and 0 <= py < H:
                if shade_delta is not None:
                    v = L.clamp(cv[py][px][0] + shade_delta)
                    cv[py][px] = (v, v, v)
                else:
                    cv[py][px] = shadow_rgb

        rng = random.Random(sum(ord(c) for c in word) + y0)
        for (px, py), (_, j) in fill.items():
            if not (0 <= px < W and 0 <= py < H):
                continue
            v = ramp[min(j, len(ramp) - 1)]
            if up_d or lt_d or dn_d or rt_d:
                if (px, py - 1) not in fill:
                    v += up_d
                elif (px - 1, py) not in fill:
                    v += lt_d
                if (px, py + 1) not in fill:
                    v += dn_d
                elif (px + 1, py) not in fill:
                    v += rt_d
            if grain:
                v += rng.randint(-grain, grain)
            v = L.clamp(v)
            cv[py][px] = (v, v, v)


def make_metal(seed=7):
    rnd = random.Random(seed)
    coarse = [[rnd.uniform(-13, 13) for _ in range((W + H // 4) // 3 + 2)] for _ in range(H // 2 + 2)]
    cv = [[None] * W for _ in range(H)]
    for y in range(H):
        for x in range(W):
            v = L.clamp(82 + coarse[y // 2][(x + y // 4) // 3] + rnd.uniform(-9, 9))
            cv[y][x] = (v, v, v)
    return cv


def to_ansi_lines(cv, row_labels):
    lines = []
    for r in range(ROWS):
        row = []
        for c in range(COLS):
            pts = [cv[3 * r + i // 2][2 * c + i % 2] for i in range(6)]
            d = lambda a, b: (a[0] - b[0]) ** 2 + (a[1] - b[1]) ** 2 + (a[2] - b[2]) ** 2
            a, b = max(((p, q) for p in pts for q in pts), key=lambda t: d(*t))
            if L.lum(b) > L.lum(a):
                a, b = b, a
            hi = [i for i in range(6) if d(pts[i], a) < d(pts[i], b)]
            lo = [pts[i] for i in range(6) if i not in hi]
            fg = tuple(round(sum(pts[i][k] for i in hi) / len(hi)) for k in range(3)) if hi else (255, 255, 255)
            bg = tuple(round(sum(p[k] for p in lo) / len(lo)) for k in range(3)) if lo else (0, 0, 0)
            row.append((L.sextant([i in hi for i in range(6)]), fg, bg))

        if r in row_labels:
            for k, ch in enumerate(row_labels[r]):
                row[1 + k] = (ch, (235, 225, 190), (54, 54, 54))

        out, last = "", None
        for ch, fg, bg in row:
            if (fg, bg) != last:
                out += f"\x1b[38;2;{fg[0]};{fg[1]};{fg[2]};48;2;{bg[0]};{bg[1]};{bg[2]}m"
                last = (fg, bg)
            out += ch
        lines.append(out + "\x1b[0m")
    return lines


def main():
    cv = make_metal(seed=7)
    for x in range(W):
        cv[0][x] = tuple(L.clamp(k + 50) for k in cv[0][x])
        cv[H - 1][x] = tuple(L.clamp(k - 45) for k in cv[H - 1][x])
    for y in range(1, H - 1):
        cv[y][0] = tuple(L.clamp(k + 50) for k in cv[y][0])
        cv[y][W - 1] = tuple(L.clamp(k - 45) for k in cv[y][W - 1])

    xs = [18, 52, 98, 132]
    words = ["AMMO", "HEALTH", "ARMS", "ARMOR"]

    variants = [
        ("ORIG ", dict(ramp=[131, 147, 159, 171, 183], shadow_rgb=(28, 28, 28))),
        ("ORIG+", dict(ramp=[138, 154, 168, 180, 194], shadow_rgb=(24, 24, 24))),
        ("SOFT ", dict(ramp=[131, 147, 159, 171, 183], shade_delta=-42)),
        ("BLD1 ", dict(ramp=[131, 147, 159, 171, 183], shadow_rgb=(26, 26, 26), bevel=(10, 5, -8, -5))),
        ("BLD2 ", dict(ramp=[131, 147, 159, 171, 183], shadow_rgb=(24, 24, 24), bevel=(14, 8, -10, -8), grain=4)),
        ("BEVL ", dict(ramp=[131, 147, 159, 171, 183], shadow_rgb=(24, 24, 24), bevel=(18, 10, -14, -10), grain=6)),
    ]

    row_labels = {}
    for band, (tag, opts) in enumerate(variants):
        if band > 0:
            dy = band * 12 - 1
            for x in range(2, W - 2):
                cv[dy][x] = tuple(L.clamp(k - 28) for k in cv[dy][x])
                cv[dy + 1][x] = tuple(L.clamp(k + 22) for k in cv[dy + 1][x])
        draw_variant(cv, xs, band * 12 + 3, words, **opts)
        row_labels[band * 4 + 1] = tag

    lines = to_ansi_lines(cv, row_labels)
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        f.write("\n".join(lines) + "\n")
    print(f"wrote {OUT} ({COLS}x{ROWS} cells)")


if __name__ == "__main__":
    main()
