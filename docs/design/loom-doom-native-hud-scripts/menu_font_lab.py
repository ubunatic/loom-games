#!/usr/bin/env python3
"""Generate Doom native menu font ANSI plates matching the HUD font_big bevel style.

Outputs:
    docs/design/loom-doom-native-hud-menu-font-alpha.ansi  (Big + Small-caps A-Z)
    docs/design/loom-doom-native-hud-menu-font-demo.ansi   (Main menu title-case demo)
"""
import random
import os

OUT_ALPHA = "docs/design/loom-doom-native-hud-menu-font-alpha.ansi"
OUT_DEMO = "docs/design/loom-doom-native-hud-menu-font-demo.ansi"

SEXT = " \U0001fb00\U0001fb01\U0001fb02\U0001fb03\U0001fb04\U0001fb05\U0001fb06\U0001fb07\U0001fb08\U0001fb09\U0001fb0a\U0001fb0b\U0001fb0c\U0001fb0d\U0001fb0e\U0001fb0f\U0001fb10\U0001fb11\U0001fb12\U0001fb13\u258c\U0001fb14\U0001fb15\U0001fb16\U0001fb17\U0001fb18\U0001fb19\U0001fb1a\U0001fb1b\U0001fb1c\U0001fb1d\U0001fb1e\U0001fb1f\U0001fb20\U0001fb21\U0001fb22\U0001fb23\U0001fb24\U0001fb25\U0001fb26\U0001fb27\u2590\U0001fb28\U0001fb29\U0001fb2a\U0001fb2b\U0001fb2c\U0001fb2d\U0001fb2e\U0001fb2f\U0001fb30\U0001fb31\U0001fb32\U0001fb33\U0001fb34\U0001fb35\U0001fb36\U0001fb37\U0001fb38\U0001fb39\U0001fb3a\U0001fb3b\u2588"

# 10 px tall chunky beveled caps matching spec/doom-native-hud.yaml font_big.
FONT_BIG = {
    "A": [
        ".########.",
        "##########",
        "###....###",
        "###....###",
        "##########",
        "##########",
        "###....###",
        "###....###",
        "###....###",
        "###....###",
    ],
    "B": [
        "#########.",
        "##########",
        "###....###",
        "###....###",
        "#########.",
        "#########.",
        "###....###",
        "###....###",
        "##########",
        "#########.",
    ],
    "C": [
        ".#########",
        "##########",
        "###.......",
        "###.......",
        "###.......",
        "###.......",
        "###.......",
        "###.......",
        "##########",
        ".#########",
    ],
    "D": [
        "########..",
        "#########.",
        "###...####",
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "###...####",
        "#########.",
        "########..",
    ],
    "E": [
        "##########",
        "##########",
        "###.......",
        "###.......",
        "########..",
        "########..",
        "###.......",
        "###.......",
        "##########",
        "##########",
    ],
    "F": [
        "##########",
        "##########",
        "###.......",
        "###.......",
        "########..",
        "########..",
        "###.......",
        "###.......",
        "###.......",
        "###.......",
    ],
    "G": [
        ".#########",
        "##########",
        "###.......",
        "###.......",
        "###..#####",
        "###..#####",
        "###....###",
        "###....###",
        "##########",
        ".########.",
    ],
    "H": [
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "##########",
        "##########",
        "###....###",
        "###....###",
        "###....###",
        "###....###",
    ],
    "I": [
        "######",
        "######",
        "..##..",
        "..##..",
        "..##..",
        "..##..",
        "..##..",
        "..##..",
        "######",
        "######",
    ],
    "J": [
        "....######",
        "....######",
        ".......###",
        ".......###",
        ".......###",
        "###....###",
        "###....###",
        "###....###",
        "##########",
        ".########.",
    ],
    "K": [
        "###...####",
        "###..####.",
        "###.####..",
        "#######...",
        "######....",
        "######....",
        "###.###...",
        "###..###..",
        "###...###.",
        "###....###",
    ],
    "L": [
        "###.......",
        "###.......",
        "###.......",
        "###.......",
        "###.......",
        "###.......",
        "###.......",
        "###.......",
        "##########",
        "##########",
    ],
    "M": [
        "###....###",
        "####..####",
        "##########",
        "###.##.###",
        "###.##.###",
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "###....###",
    ],
    "N": [
        "###....###",
        "####...###",
        "#####..###",
        "######.###",
        "###.######",
        "###..#####",
        "###...####",
        "###....###",
        "###....###",
        "###....###",
    ],
    "O": [
        ".########.",
        "##########",
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "##########",
        ".########.",
    ],
    "P": [
        "#########.",
        "##########",
        "###....###",
        "###....###",
        "##########",
        "#########.",
        "###.......",
        "###.......",
        "###.......",
        "###.......",
    ],
    "Q": [
        ".########.",
        "##########",
        "###....###",
        "###....###",
        "###....###",
        "###.##.###",
        "###..#####",
        "###...####",
        "##########",
        ".######.##",
    ],
    "R": [
        "#########.",
        "##########",
        "###....###",
        "###....###",
        "##########",
        "#########.",
        "###..###..",
        "###...###.",
        "###....###",
        "###....###",
    ],
    "S": [
        ".#########",
        "##########",
        "###.......",
        "###.......",
        ".########.",
        "..########",
        ".......###",
        ".......###",
        "##########",
        "#########.",
    ],
    "T": [
        "##########",
        "##########",
        "...####...",
        "...####...",
        "...####...",
        "...####...",
        "...####...",
        "...####...",
        "...####...",
        "...####...",
    ],
    "U": [
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "##########",
        ".########.",
    ],
    "V": [
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "####..####",
        ".###..###.",
        ".########.",
        "..######..",
        "..######..",
        "...####...",
    ],
    "W": [
        "###....###",
        "###....###",
        "###....###",
        "###....###",
        "###.##.###",
        "###.##.###",
        "##########",
        "####..####",
        "###....###",
        "###....###",
    ],
    "X": [
        "###....###",
        "####..####",
        ".###..###.",
        "..######..",
        "...####...",
        "...####...",
        "..######..",
        ".###..###.",
        "####..####",
        "###....###",
    ],
    "Y": [
        "###....###",
        "###....###",
        "####..####",
        ".########.",
        "..######..",
        "...####...",
        "...####...",
        "...####...",
        "...####...",
        "...####...",
    ],
    "Z": [
        "##########",
        "##########",
        "......###.",
        ".....###..",
        "....###...",
        "...###....",
        "..###.....",
        ".###......",
        "##########",
        "##########",
    ],
    "!": [
        "###",
        "###",
        "###",
        "###",
        "###",
        "###",
        "...",
        "...",
        "###",
        "###",
    ],
    ":": [
        "...",
        "...",
        "###",
        "###",
        "...",
        "...",
        "###",
        "###",
        "...",
        "...",
    ],
    ".": [
        "...",
        "...",
        "...",
        "...",
        "...",
        "...",
        "...",
        "...",
        "###",
        "###",
    ],
    "-": [
        "......",
        "......",
        "......",
        "......",
        "######",
        "######",
        "......",
        "......",
        "......",
        "......",
    ],
    " ": [
        ".....",
    ] * 10,
}

# 8 px tall matching small-caps for trailing letters in title-case menu labels.
# Wider counters (especially A, B, E, G, M, N, S, W) keep holes crisp in 2x3 sextants.
FONT_SMALL = {
    "A": [
        ".######.",
        "##...###",
        "##....##",
        "########",
        "##....##",
        "##....##",
        "##....##",
        "##....##",
    ],
    "B": [
        "######..",
        "##...##.",
        "##...##.",
        "######..",
        "##...##.",
        "##....##",
        "#######.",
        "######..",
    ],
    "C": [
        ".######.",
        "###..###",
        "##......",
        "##......",
        "##......",
        "##......",
        "###..###",
        ".######.",
    ],
    "D": [
        "#####...",
        "##..##..",
        "##...##.",
        "##...##.",
        "##...##.",
        "##...##.",
        "##..##..",
        "#####...",
    ],
    "E": [
        "#######.",
        "##......",
        "##......",
        "######..",
        "##......",
        "##......",
        "##......",
        "#######.",
    ],
    "F": [
        "#######.",
        "##......",
        "##......",
        "######..",
        "##......",
        "##......",
        "##......",
        "##......",
    ],
    "G": [
        ".######.",
        "##...###",
        "##......",
        "##..####",
        "##...###",
        "##....##",
        "##...###",
        ".######.",
    ],
    "H": [
        "##....##",
        "##....##",
        "##....##",
        "########",
        "##....##",
        "##....##",
        "##....##",
        "##....##",
    ],
    "I": [
        "######",
        "..##..",
        "..##..",
        "..##..",
        "..##..",
        "..##..",
        "..##..",
        "######",
    ],
    "J": [
        "...#####",
        "......##",
        "......##",
        "......##",
        "##....##",
        "##....##",
        "###..###",
        ".######.",
    ],
    "K": [
        "##...###",
        "##..###.",
        "##.###..",
        "#####...",
        "##.###..",
        "##..###.",
        "##...###",
        "##....##",
    ],
    "L": [
        "##......",
        "##......",
        "##......",
        "##......",
        "##......",
        "##......",
        "##......",
        "#######.",
    ],
    "M": [
        "##....##",
        "###..###",
        "########",
        "##.##.##",
        "##.##.##",
        "##....##",
        "##....##",
        "##....##",
    ],
    "N": [
        "##....##",
        "###...##",
        "####..##",
        "##.##.##",
        "##..####",
        "##...###",
        "##....##",
        "##....##",
    ],
    "O": [
        ".######.",
        "##...###",
        "##....##",
        "##....##",
        "##....##",
        "##....##",
        "##...###",
        ".######.",
    ],
    "P": [
        "######..",
        "##...##.",
        "##...##.",
        "######..",
        "##......",
        "##......",
        "##......",
        "##......",
    ],
    "Q": [
        ".######.",
        "##...###",
        "##....##",
        "##....##",
        "##.##.##",
        "##..####",
        "##...###",
        ".#####.#",
    ],
    "R": [
        "######..",
        "##...##.",
        "##...##.",
        "######..",
        "##..##..",
        "##...##.",
        "##...##.",
        "##....##",
    ],
    "S": [
        ".#######",
        "##......",
        "##......",
        ".######.",
        "......##",
        "......##",
        "##...###",
        ".######.",
    ],
    "T": [
        "########",
        "...##...",
        "...##...",
        "...##...",
        "...##...",
        "...##...",
        "...##...",
        "...##...",
    ],
    "U": [
        "##....##",
        "##....##",
        "##....##",
        "##....##",
        "##....##",
        "##....##",
        "###..###",
        ".######.",
    ],
    "V": [
        "##....##",
        "##....##",
        "##....##",
        "###..###",
        ".##..##.",
        ".######.",
        "..####..",
        "...##...",
    ],
    "W": [
        "##....##",
        "##....##",
        "##....##",
        "##.##.##",
        "##.##.##",
        "########",
        "###..###",
        "##....##",
    ],
    "X": [
        "##....##",
        "###..###",
        ".######.",
        "..####..",
        "..####..",
        ".######.",
        "###..###",
        "##....##",
    ],
    "Y": [
        "##....##",
        "###..###",
        ".######.",
        "..####..",
        "...##...",
        "...##...",
        "...##...",
        "...##...",
    ],
    "Z": [
        "########",
        ".....##.",
        "....##..",
        "...##...",
        "..##....",
        ".##.....",
        "##......",
        "########",
    ],
    "!": [
        "##",
        "##",
        "##",
        "##",
        "##",
        "..",
        "##",
        "##",
    ],
    ":": [
        "..",
        "##",
        "##",
        "..",
        "..",
        "##",
        "##",
        "..",
    ],
    ".": [
        "..",
        "..",
        "..",
        "..",
        "..",
        "..",
        "##",
        "##",
    ],
    "-": [
        "......",
        "......",
        "......",
        "######",
        "######",
        "......",
        "......",
        "......",
    ],
    " ": [
        "...",
    ] * 8,
}


def clamp(v, lo=0, hi=255):
    return max(lo, min(hi, int(round(v))))


def make_metal(w, h, seed=7):
    rnd = random.Random(seed)
    coarse = [[rnd.uniform(-13, 13) for _ in range((w + h // 4) // 3 + 2)] for _ in range(h // 2 + 2)]
    cv = [[None] * w for _ in range(h)]
    for y in range(h):
        for x in range(w):
            v = clamp(82 + coarse[y // 2][(x + y // 4) // 3] + rnd.uniform(-9, 9))
            cv[y][x] = (v, v, v)
    return cv


def make_scene_bg(w, h):
    rnd = random.Random(42)
    cv = [[(0, 0, 0)] * w for _ in range(h)]
    for y in range(h):
        for x in range(w):
            if y < h * 0.42:
                # dim ceiling
                t = y / (h * 0.42)
                base = 22 + 12 * t
                cv[y][x] = (clamp(base * 0.8), clamp(base * 0.72), clamp(base * 0.65))
            elif y < h * 0.68:
                # stone corridor wall
                brick = ((y // 8) % 2) * 10
                mortar = 1 if (y % 8 == 0 or (x + brick) % 16 == 0) else 0
                base = 34 if mortar else (48 + ((x // 16 + y // 8) % 3) * 5)
                cv[y][x] = (clamp(base + rnd.randint(-3, 3)), clamp(base * 0.88 + rnd.randint(-3, 3)), clamp(base * 0.78 + rnd.randint(-3, 3)))
            else:
                # dark floor
                t = (y - h * 0.68) / (h * 0.32)
                base = 28 + 18 * t + rnd.randint(-2, 2)
                cv[y][x] = (clamp(base * 0.9), clamp(base * 0.82), clamp(base * 0.75))
    return cv


def draw_beveled_text(cv, x0, y0, text, mode="title", gap=2, seed=11):
    """Draw beveled red text matching spec/doom-native-hud.yaml big digit styling.

    mode:
      "big"   - every char from FONT_BIG
      "small" - every char from FONT_SMALL
      "title" - uppercase chars from FONT_BIG, lowercase chars from FONT_SMALL (baseline aligned)
    """
    h = len(cv)
    w = len(cv[0])
    rnd = random.Random(seed)
    fill = {}  # (x, y) -> (ix, iy, glyph_h)
    pen = x0
    for ch in text:
        if mode == "big":
            g = FONT_BIG.get(ch.upper(), FONT_BIG[" "])
            oy = y0
        elif mode == "small":
            g = FONT_SMALL.get(ch.upper(), FONT_SMALL[" "])
            oy = y0 + 2
        else:
            if ch.isupper() or ch in "!:.-":
                g = FONT_BIG.get(ch, FONT_BIG[" "])
                oy = y0
            else:
                g = FONT_SMALL.get(ch.upper(), FONT_SMALL[" "])
                oy = y0 + 2
        gh = len(g)
        gw = len(g[0])
        for iy, row in enumerate(g):
            for ix, c in enumerate(row):
                if c == "#":
                    px, py = pen + ix, oy + iy
                    if 0 <= px < w and 0 <= py < h:
                        fill[(px, py)] = (ix, iy, gh)
        pen += gw + gap

    # Tight bottom-right drop shadow (darkens background instead of replacing with fat #430000 box).
    shadow = set()
    for (x, y) in fill:
        np = (x + 1, y + 1)
        if np not in fill and 0 <= np[0] < w and 0 <= np[1] < h:
            shadow.add(np)
    for (x, y) in shadow:
        r, g, b = cv[y][x]
        cv[y][x] = (max(0, r - 38), max(0, g - 38), max(0, b - 38))

    # Exact font_big bevel lighting from spec/doom-native-hud.yaml.
    rg = {}
    for (x, y), (ix, iy, gh) in fill.items():
        has_up = (x, y - 1) in fill
        has_left = (x - 1, y) in fill
        has_down = (x, y + 1) in fill
        has_right = (x + 1, y) in fill
        v = 148 - 2 * iy
        if not has_up:
            v += 62
        elif not has_left:
            v += 34
        if not has_down:
            v -= 30
        elif not has_right:
            v -= 24
        v += rnd.randint(-9, 9)
        rg[(x, y)] = max(112, min(215, v))

    # Partial-cell averaging matching renderer.go drawBigDigits so 2x3 sextants stay smooth.
    for cy in range(0, h, 3):
        for cx in range(0, w, 2):
            red = [(cx + a, cy + b) for b in range(3) for a in range(2) if (cx + a, cy + b) in rg]
            if 0 < len(red) < 6:
                avg = int(round(sum(rg[p] for p in red) / len(red)))
                for p in red:
                    rg[p] = avg

    for (x, y), v in rg.items():
        cv[y][x] = (v, 0, 0)
    return pen


def encode_sextants(cv):
    h = len(cv)
    w = len(cv[0])
    out = []
    for cy in range(0, h, 3):
        parts = []
        last_fg = last_bg = None
        for cx in range(0, w, 2):
            pts = [cv[cy + b][cx + a] for b in range(3) for a in range(2)]
            # Simple 2-color cluster: brightest vs darkest luminance
            lums = [0.299 * p[0] + 0.587 * p[1] + 0.114 * p[2] for p in pts]
            avg = (min(lums) + max(lums)) / 2.0
            if max(lums) - min(lums) < 4:
                bg = pts[0]
                fg = bg
                mask = 0
            else:
                hi = [p for p, l in zip(pts, lums) if l >= avg]
                lo = [p for p, l in zip(pts, lums) if l < avg]
                fg = tuple(clamp(sum(c[i] for c in hi) / len(hi)) for i in range(3))
                bg = tuple(clamp(sum(c[i] for c in lo) / len(lo)) for i in range(3))
                mask = sum(1 << i for i, l in enumerate(lums) if l >= avg)
            if mask == 0:
                ch = " "
            else:
                ch = SEXT[mask]
            esc = ""
            if fg != last_fg:
                esc += f"\x1b[38;2;{fg[0]};{fg[1]};{fg[2]}m"
                last_fg = fg
            if bg != last_bg:
                esc += f"\x1b[48;2;{bg[0]};{bg[1]};{bg[2]}m"
                last_bg = bg
            parts.append(esc + ch)
        out.append("".join(parts) + "\x1b[0m")
    return "\n".join(out) + "\n"


def write_alpha_plate():
    w, h = 216, 84  # 108 x 28 cells
    cv = make_metal(w, h, seed=7)
    draw_beveled_text(cv, 6, 4, "ABCDEFGHIJKLM", mode="big", gap=2, seed=1)
    draw_beveled_text(cv, 6, 18, "NOPQRSTUVWXYZ", mode="big", gap=2, seed=2)
    draw_beveled_text(cv, 6, 36, "ABCDEFGHIJKLM", mode="small", gap=2, seed=3)
    draw_beveled_text(cv, 6, 48, "NOPQRSTUVWXYZ", mode="small", gap=2, seed=4)
    draw_beveled_text(cv, 6, 66, "New Game  Options", mode="title", gap=2, seed=5)
    with open(OUT_ALPHA, "w", encoding="utf-8") as f:
        f.write(encode_sextants(cv))
    print(f"wrote {OUT_ALPHA} ({w//2}x{h//3} cells, {w}x{h} px)")


def write_demo_plate():
    w, h = 216, 114  # 108 x 38 cells
    cv = make_scene_bg(w, h)
    items = [
        "New Game",
        "Options",
        "Load Game",
        "Save Game",
        "Read This!",
        "Quit Game",
    ]
    y = 6
    for i, label in enumerate(items):
        draw_beveled_text(cv, 22, y, label, mode="title", gap=2, seed=100 + i)
        y += 18
    with open(OUT_DEMO, "w", encoding="utf-8") as f:
        f.write(encode_sextants(cv))
    print(f"wrote {OUT_DEMO} ({w//2}x{h//3} cells, {w}x{h} px)")


if __name__ == "__main__":
    os.makedirs("docs/design", exist_ok=True)
    write_alpha_plate()
    write_demo_plate()
