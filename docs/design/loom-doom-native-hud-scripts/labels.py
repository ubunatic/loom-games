#!/usr/bin/env python3
"""Extract AMMO, HEALTH, ARMS, ARMOR labels onto a metal-plate ANSI comparison pane.

Usage:
    python3 docs/design/loom-doom-native-hud-scripts/labels.py [out.ansi]

Default output: docs/design/loom-doom-native-hud-labels.ansi
"""
import random
import struct
import subprocess
import sys
import zlib
import os

OUT = sys.argv[1] if len(sys.argv) > 1 else "docs/design/loom-doom-native-hud-labels.ansi"
ORIG_RGBA = "/tmp/loom-hud-mock/orig.rgba"

# Exact original Doom STBAR bounding boxes (320x200 frame, STBAR starts at y=168).
ORIG_WORDS = [
    ("AMMO", 8, 39),
    ("HEALTH", 54, 96),
    ("ARMS", 110, 140),
    ("ARMOR", 188, 226),
]

# Original Doom STBAR letter masks (5 rows high, 1px gap between letters).
# Extracted directly from orig.rgba y=191..195.
ORIG_FONT = {
    "A": ["..###.", ".##.##", "######", "##..##", "##..##"],
    "M": [".#...#.", "###.###", "#######", "##.#.##", "##...##"],
    "O": [".#####.", "##...##", "##...##", "##...##", ".#####."],
    "H": ["##...##", "##...##", "#######", "##...##", "##...##"],
    "E": [".#####", "##....", "######", "##....", ".#####"],
    "L": ["##..", "##..", "##..", "##..", "####"],
    "T": ["######", "..##..", "..##..", "..##..", "..##.."],
    "R": ["#####.", "....##", "#####.", "##..##", "##..##"],
    "S": [".#####", "##....", ".####.", "....##", "#####."],
}

# Current v21/hud9 LET font (5x6, top-lit) for direct comparison.
V21_FONT = {
    "A": [".###.", "##.##", "##.##", "#####", "##.##", "##.##"],
    "M": ["#...#", "##.##", "#####", "#.#.#", "#...#", "#...#"],
    "O": [".###.", "##.##", "##.##", "##.##", "##.##", ".###."],
    "H": ["##.##", "##.##", "#####", "##.##", "##.##", "##.##"],
    "E": ["#####", "##...", "####.", "##...", "##...", "#####"],
    "L": ["##...", "##...", "##...", "##...", "##...", "#####"],
    "T": ["#####", ".##..", ".##..", ".##..", ".##..", ".##.."],
    "R": ["####.", "##.##", "##.##", "####.", "##.#.", "##.##"],
    "S": [".####", "##...", ".###.", "...##", "...##", "####."],
}

# Crisp bottom-lit steel ramp observed in original STBAR (y=191..195).
ORIG_RAMP = [131, 147, 159, 171, 183]
# Cell-aligned high-contrast ramp for 2-row sextant readability.
BOLD_RAMP = [126, 146, 166, 186, 206]
# Current v21 top-lit ramp from hud9.py.
V21_RAMP = [150, 150, 137, 137, 124, 124]

# Canvas: 172x60 subpixels => 86x20 terminal cells.
# Fits comfortably side-by-side in any >=90 col truecolor terminal.
COLS, ROWS = 86, 20
W, H = COLS * 2, ROWS * 3


def clamp(v):
    return max(0, min(255, int(round(v))))


def sextant(bits):
    m = sum(1 << i for i, on in enumerate(bits) if on)
    if m == 0:
        return " "
    if m == 63:
        return "█"
    if m == 21:
        return "▌"
    if m == 42:
        return "▐"
    return chr(0x1FB00 + m - 1 - (m > 21) - (m > 42))


def make_metal(seed=7):
    rnd = random.Random(seed)
    coarse = [[rnd.uniform(-13, 13) for _ in range((W + H // 4) // 3 + 2)] for _ in range(H // 2 + 2)]
    cv = [[None] * W for _ in range(H)]
    for y in range(H):
        for x in range(W):
            v = clamp(82 + coarse[y // 2][(x + y // 4) // 3] + rnd.uniform(-9, 9))
            cv[y][x] = (v, v, v)
    return cv


def draw_word_mask(cv, x0, y0, word, font, ramp, shadow_rgb=(30, 30, 30), shade_delta=None,
                   gap=1, cell_snap=False, bevel=False):
    fill = {}
    x = x0
    for ch in word:
        rows = font[ch]
        w = len(rows[0])
        for j, r in enumerate(rows):
            for i, c in enumerate(r):
                if c == "#":
                    fill[(x + i, y0 + j)] = (i, j)
        x += w + gap

    # Optionally align drop shadow to avoid losing ink inside mixed cells
    shadow = {(px + 1, py + 1) for px, py in fill} - set(fill)

    for px, py in shadow:
        if 0 <= px < W and 0 <= py < H:
            if shade_delta is not None:
                v = clamp(cv[py][px][0] + shade_delta)
                cv[py][px] = (v, v, v)
            else:
                cv[py][px] = shadow_rgb

    rng = random.Random(sum(ord(c) for c in word) + y0)
    for (px, py), (i, j) in fill.items():
        if not (0 <= px < W and 0 <= py < H):
            continue
        v = ramp[min(j, len(ramp) - 1)]
        if bevel:
            up = (px, py - 1) not in fill
            dn = (px, py + 1) not in fill
            lt = (px - 1, py) not in fill
            rt = (px + 1, py) not in fill
            if up:
                v += 18
            elif lt:
                v += 10
            if dn:
                v -= 14
            elif rt:
                v -= 10
            v += rng.randint(-6, 6)
        v = clamp(v)
        cv[py][px] = (v, v, v)

    if cell_snap:
        # In any 2x3 cell that contains fill pixels, clamp non-fill pixels
        # that aren't shadow to the mean metal tone so strokes stay crisp.
        cells = {(px // 2, py // 3) for px, py in fill}
        for cx, cy in cells:
            pts = [(cx * 2 + a, cy * 3 + b) for b in range(3) for a in range(2)]
            fpts = [p for p in pts if p in fill]
            fv = clamp(sum(cv[y][x][0] for x, y in fpts) / len(fpts))
            for x, y in fpts:
                cv[y][x] = (fv, fv, fv)


def draw_orig_extract(cv, xs, y0):
    if not os.path.exists(ORIG_RGBA):
        return
    raw = open(ORIG_RGBA, "rb").read()
    for cur, (name, sx0, sx1) in zip(xs, ORIG_WORDS):
        for j in range(6):
            for i in range(sx1 - sx0):
                idx = ((191 + j) * 320 + sx0 + i) * 4
                c = (raw[idx], raw[idx + 1], raw[idx + 2])
                if 0 <= cur + i < W and 0 <= y0 + j < H:
                    cv[y0 + j][cur + i] = c


def plate_border(cv):
    for x in range(W):
        cv[0][x] = tuple(clamp(k + 50) for k in cv[0][x])
        cv[H - 1][x] = tuple(clamp(k - 45) for k in cv[H - 1][x])
    for y in range(1, H - 1):
        cv[y][0] = tuple(clamp(k + 50) for k in cv[y][0])
        cv[y][W - 1] = tuple(clamp(k - 45) for k in cv[y][W - 1])


def row_divider(cv, y):
    for x in range(2, W - 2):
        cv[y][x] = tuple(clamp(k - 28) for k in cv[y][x])
        if y + 1 < H:
            cv[y + 1][x] = tuple(clamp(k + 22) for k in cv[y + 1][x])


def lum(c):
    return c[0] * 0.299 + c[1] * 0.587 + c[2] * 0.114


def to_ansi_lines(cv, labels):
    lines = []
    for r in range(ROWS):
        row = []
        for c in range(COLS):
            pts = [cv[3 * r + i // 2][2 * c + i % 2] for i in range(6)]
            d = lambda a, b: (a[0] - b[0]) ** 2 + (a[1] - b[1]) ** 2 + (a[2] - b[2]) ** 2
            a, b = max(((p, q) for p in pts for q in pts), key=lambda t: d(*t))
            if lum(b) > lum(a):
                a, b = b, a
            hi = [i for i in range(6) if d(pts[i], a) < d(pts[i], b)]
            lo = [pts[i] for i in range(6) if i not in hi]
            fg = tuple(round(sum(pts[i][k] for i in hi) / len(hi)) for k in range(3)) if hi else (255, 255, 255)
            bg = tuple(round(sum(p[k] for p in lo) / len(lo)) for k in range(3)) if lo else (0, 0, 0)
            ch = sextant([i in hi for i in range(6)])
            row.append((ch, fg, bg))

        # Overlay row title badge on left (cols 1..6) for easy identification
        if r in labels:
            tag = labels[r]
            for k, ch in enumerate(tag):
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
    plate_border(cv)

    # Row bands (each 12 subpixels = 4 terminal rows; 5 bands = 20 rows total)
    # 0: raw STBAR crop from orig.rgba
    # 1: clean ORIG_FONT masks, bottom-lit ramp + dark shadow
    # 2: clean ORIG_FONT masks, high-contrast bottom-lit + cell-snapped strokes
    # 3: clean ORIG_FONT masks, bevelled lit edges + subtle grain
    # 4: current v21 (hud9.py) 5x6 LET font, top-lit ramp + relative shade
    xs = [18, 52, 98, 132]
    words = ["AMMO", "HEALTH", "ARMS", "ARMOR"]

    # Band 0: literal orig.rgba pixels (y=3..8), aligned word-by-word with xs
    draw_orig_extract(cv, xs, 3)

    for band in range(1, 5):
        row_divider(cv, band * 12 - 1)

    # Band 1: exact masks, bottom-lit ramp, dark shadow
    for x, w in zip(xs, words):
        draw_word_mask(cv, x, 15, w, ORIG_FONT, ORIG_RAMP, shadow_rgb=(28, 28, 28))

    # Band 2: bold high-contrast bottom-lit + cell snap
    for x, w in zip(xs, words):
        draw_word_mask(cv, x, 27, w, ORIG_FONT, BOLD_RAMP, shadow_rgb=(22, 22, 22), cell_snap=True)

    # Band 3: bevelled edges + slight grain
    for x, w in zip(xs, words):
        draw_word_mask(cv, x, 39, w, ORIG_FONT, ORIG_RAMP, shadow_rgb=(24, 24, 24), bevel=True)

    # Band 4: current v21 style (hud9.py)
    for x, w in zip(xs, words):
        draw_word_mask(cv, x, 51, w, V21_FONT, V21_RAMP, shade_delta=-30, gap=1)

    row_labels = {
        1: "RAW  ",
        5: "ORIG ",
        9: "BOLD ",
        13: "BEVL ",
        17: "V21  ",
    }
    lines = to_ansi_lines(cv, row_labels)
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        f.write("\n".join(lines) + "\n")
    print(f"wrote {OUT} ({COLS}x{ROWS} cells)")


if __name__ == "__main__":
    main()
