#!/usr/bin/env python3
"""Extract STCFN* font patches from doom1.wad and generate comparison ANSI plates.

Usage:
    python3 docs/design/loom-doom-native-hud-scripts/stcfn_lab.py [path/to/doom1.wad]

Outputs:
    docs/design/loom-doom-native-hud-stcfn-metal.ansi   (Alphabet metal plate)
    docs/design/loom-doom-native-hud-stcfn-bg.ansi      (Cutout/transparency over background)
    docs/design/loom-doom-native-hud-scripts/stcfn_dump.json
"""
import json
import os
import random
import struct
import sys

WAD_PATH = sys.argv[1] if len(sys.argv) > 1 else os.path.expanduser("~/.local/share/games/doom/doom1.wad")
OUT_METAL = "docs/design/loom-doom-native-hud-stcfn-metal.ansi"
OUT_BG = "docs/design/loom-doom-native-hud-stcfn-bg.ansi"
OUT_JSON = "docs/design/loom-doom-native-hud-scripts/stcfn_dump.json"

SEXT = " \U0001fb00\U0001fb01\U0001fb02\U0001fb03\U0001fb04\U0001fb05\U0001fb06\U0001fb07\U0001fb08\U0001fb09\U0001fb0a\U0001fb0b\U0001fb0c\U0001fb0d\U0001fb0e\U0001fb0f\U0001fb10\U0001fb11\U0001fb12\U0001fb13\u258c\U0001fb14\U0001fb15\U0001fb16\U0001fb17\U0001fb18\U0001fb19\U0001fb1a\U0001fb1b\U0001fb1c\U0001fb1d\U0001fb1e\U0001fb1f\U0001fb20\U0001fb21\U0001fb22\U0001fb23\U0001fb24\U0001fb25\U0001fb26\U0001fb27\u2590\U0001fb28\U0001fb29\U0001fb2a\U0001fb2b\U0001fb2c\U0001fb2d\U0001fb2e\U0001fb2f\U0001fb30\U0001fb31\U0001fb32\U0001fb33\U0001fb34\U0001fb35\U0001fb36\U0001fb37\U0001fb38\U0001fb39\U0001fb3a\U0001fb3b\u2588"


def clamp(v, lo=0, hi=255):
    return max(lo, min(hi, int(round(v))))


def lum(c):
    return 0.299 * c[0] + 0.587 * c[1] + 0.114 * c[2]


def read_wad(path):
    with open(path, "rb") as f:
        data = f.read()
    ident, num_lumps, dir_off = struct.unpack_from("<4sii", data, 0)
    if ident not in (b"IWAD", b"PWAD"):
        raise ValueError(f"not a WAD file: {ident!r}")
    lumps = {}
    for i in range(num_lumps):
        off, size, raw_name = struct.unpack_from("<ii8s", data, dir_off + i * 16)
        name = raw_name.split(b"\x00", 1)[0].decode("ascii", errors="ignore").upper()
        lumps[name] = data[off : off + size]
    return lumps


def decode_patch(raw, pal):
    w, h, left, top = struct.unpack_from("<hhhh", raw, 0)
    col_offs = struct.unpack_from(f"<{w}i", raw, 8)
    pixels = [[None] * w for _ in range(h)]
    for x, off in enumerate(col_offs):
        p = off
        while p < len(raw):
            topdelta = raw[p]
            if topdelta == 0xFF:
                break
            length = raw[p + 1]
            p += 3  # skip topdelta, length, unused pad byte
            for j in range(length):
                y = topdelta + j
                if 0 <= y < h:
                    idx = raw[p + j]
                    pixels[y][x] = tuple(pal[idx])
            p += length + 1  # skip trailing pad byte
    return {"w": w, "h": h, "left": left, "top": top, "pixels": pixels}


def extract_stcfn(wad_path):
    lumps = read_wad(wad_path)
    raw_pal = lumps["PLAYPAL"]
    pal = [(raw_pal[i * 3], raw_pal[i * 3 + 1], raw_pal[i * 3 + 2]) for i in range(256)]
    glyphs = {}
    for code in range(33, 96):
        name = f"STCFN{code:03d}"
        if name not in lumps:
            continue
        p = decode_patch(lumps[name], pal)
        # Keep non-empty binary mask and raw RGB rows.
        rows = []
        rgb_rows = []
        for y in range(p["h"]):
            rows.append("".join("#" if px is not None else "." for px in p["pixels"][y]))
            rgb_rows.append([list(px) if px is not None else None for px in p["pixels"][y]])
        glyphs[chr(code)] = {"code": code, "w": p["w"], "h": p["h"], "left": p["left"], "top": p["top"], "mask": rows, "rgb": rgb_rows}
    return glyphs


def make_metal(W, H, seed=7):
    rnd = random.Random(seed)
    coarse = [[rnd.uniform(-13, 13) for _ in range((W + H // 4) // 3 + 2)] for _ in range(H // 2 + 2)]
    cv = [[None] * W for _ in range(H)]
    for y in range(H):
        for x in range(W):
            v = clamp(82 + coarse[y // 2][(x + y // 4) // 3] + rnd.uniform(-9, 9))
            cv[y][x] = (v, v, v)
    return cv


def make_scene_bg(W, H, seed=11):
    """Dark Doom-ish stone/moss/crimson gradient background to test cutout readability."""
    rnd = random.Random(seed)
    cv = [[None] * W for _ in range(H)]
    for y in range(H):
        t = y / max(1, H - 1)
        for x in range(W):
            u = x / max(1, W - 1)
            # Subtle vertical stone seam + warm torchlight glow on the right + dim floor
            seam = -8 if (x % 36 in (0, 1)) or (y % 18 == 0 and (x // 36 + y // 18) % 2 == 0) else 0
            r = 26 + 34 * (1 - abs(u - 0.72) * 2.2 if abs(u - 0.72) < 0.45 else 0) + 18 * t + seam + rnd.uniform(-4, 4)
            g = 30 + 20 * (1 - t) + 14 * (u < 0.35) + seam + rnd.uniform(-4, 4)
            b = 28 + 12 * (1 - t) + seam + rnd.uniform(-4, 4)
            cv[y][x] = (clamp(r), clamp(g), clamp(b))
    return cv


def draw_text(cv, W, H, glyphs, x0, y0, text, mode="raw", gap=1, space_w=4, shadow_delta=-42):
    """Draw text with one of: raw, red, soft, gold."""
    x = x0
    fill = {}
    max_h = 8
    for ch in text:
        if ch == " ":
            x += space_w
            continue
        g = glyphs.get(ch.upper())
        if g is None:
            x += space_w
            continue
        # Bottom-align slightly taller glyphs (like Q) or use y0 baseline; STCFN is mostly 7px tall.
        dy = max(0, 7 - g["h"])
        for j, row in enumerate(g["mask"]):
            for i, c in enumerate(row):
                if c == "#":
                    fill[(x + i, y0 + dy + j)] = (g["rgb"][j][i], j, g["h"])
        x += g["w"] + gap

    if mode != "raw":
        shadow = {(px + 1, py + 1) for px, py in fill} - set(fill)
        for px, py in shadow:
            if 0 <= px < W and 0 <= py < H:
                br, bg, bb = cv[py][px]
                cv[py][px] = (clamp(br + shadow_delta), clamp(bg + shadow_delta), clamp(bb + shadow_delta))

    # Color ramps indexed by vertical row (top -> bottom)
    red_ramp = [
        (255, 195, 110),
        (248, 120, 48),
        (225, 62, 24),
        (196, 36, 16),
        (164, 20, 12),
        (132, 12, 8),
        (96, 8, 6),
    ]
    soft_ramp = [
        (183, 183, 183),
        (171, 171, 171),
        (159, 159, 159),
        (147, 147, 147),
        (139, 139, 139),
        (131, 131, 131),
        (120, 120, 120),
    ]
    gold_ramp = [
        (255, 242, 160),
        (255, 214, 92),
        (242, 174, 48),
        (214, 132, 28),
        (182, 98, 18),
        (148, 70, 12),
        (114, 48, 8),
    ]

    for (px, py), (raw_rgb, j, gh) in fill.items():
        if not (0 <= px < W and 0 <= py < H):
            continue
        if mode == "raw":
            cv[py][px] = tuple(raw_rgb)
            continue
        # Preserve STCFN's baked-in dark outline pixels so inner holes (A/B/D/E/O/P/Q/R)
        # stay sharp instead of filling into solid blocks.
        r0, g0, b0 = raw_rgb
        src_lum = 0.299 * r0 + 0.587 * g0 + 0.114 * b0
        if src_lum < 32:
            # Dark outline pixel: shade relative to background instead of flattening.
            br, bg, bb = cv[py][px]
            cv[py][px] = (clamp(br - 46), clamp(bg - 46), clamp(bb - 46))
            continue
        if mode == "red":
            t = clamp(j, 0, len(red_ramp) - 1)
            base = red_ramp[t]
            scale = min(1.15, max(0.35, r0 / 215.0))
            cv[py][px] = (clamp(base[0] * scale), clamp(base[1] * scale), clamp(base[2] * scale))
        elif mode == "soft":
            # Bottom-lit ramp matching approved STBAR SOFT labels, modulated by WAD shade
            base = soft_ramp[min(max(0, gh - 1 - j), len(soft_ramp) - 1)]
            scale = min(1.12, max(0.45, r0 / 215.0))
            cv[py][px] = (clamp(base[0] * scale), clamp(base[1] * scale), clamp(base[2] * scale))
        elif mode == "gold":
            base = gold_ramp[min(j, len(gold_ramp) - 1)]
            scale = min(1.15, max(0.35, r0 / 215.0))
            cv[py][px] = (clamp(base[0] * scale), clamp(base[1] * scale), clamp(base[2] * scale))


def to_ansi(cv, cols, rows, row_labels=None):
    lines = []
    for r in range(rows):
        row = []
        for c in range(cols):
            pts = [cv[3 * r + i // 2][2 * c + i % 2] for i in range(6)]
            d = lambda a, b: (a[0] - b[0]) ** 2 + (a[1] - b[1]) ** 2 + (a[2] - b[2]) ** 2
            a, b = max(((p, q) for p in pts for q in pts), key=lambda t: d(*t))
            if lum(b) > lum(a):
                a, b = b, a
            hi = [i for i in range(6) if d(pts[i], a) < d(pts[i], b)]
            lo = [pts[i] for i in range(6) if i not in hi]
            hi_p = [pts[i] for i in hi]
            if not hi_p or not lo:
                avg = tuple(sum(p[k] for p in pts) // 6 for k in range(3))
                row.append(f"\x1b[48;2;{avg[0]};{avg[1]};{avg[2]}m ")
            else:
                fg = tuple(sum(p[k] for p in hi_p) // len(hi_p) for k in range(3))
                bg = tuple(sum(p[k] for p in lo) // len(lo) for k in range(3))
                mask = sum(1 << i for i in hi)
                row.append(f"\x1b[38;2;{fg[0]};{fg[1]};{fg[2]};48;2;{bg[0]};{bg[1]};{bg[2]}m{SEXT[mask]}")
        lbl = f"  \x1b[38;5;245m{row_labels[r]}\x1b[0m" if row_labels and r in row_labels else ""
        lines.append("".join(row) + "\x1b[0m" + lbl)
    return "\n".join(lines) + "\n"


def main():
    glyphs = extract_stcfn(WAD_PATH)
    print(f"Extracted {len(glyphs)} STCFN glyphs from {WAD_PATH}")
    with open(OUT_JSON, "w") as f:
        json.dump(glyphs, f)

    # 1) Alphabet metal plate: 4 styles x 2 lines (A-M / N-Z 0-9 !?:.-)
    cols, rows = 104, 30
    W, H = cols * 2, rows * 3
    cv = make_metal(W, H, seed=7)
    sections = [
        ("RAW", "raw", 4),
        ("RED", "red", 26),
        ("SOFT", "soft", 48),
        ("GOLD", "gold", 70),
    ]
    labels = {}
    for name, mode, y0 in sections:
        draw_text(cv, W, H, glyphs, 4, y0, "ABCDEFGHIJKLMN", mode=mode)
        draw_text(cv, W, H, glyphs, 4, y0 + 10, "OPQRSTUVWXYZ 0123456789 !?:.-", mode=mode)
        labels[y0 // 3] = f"{name}  (STCFN alphabet on brushed metal)"
    with open(OUT_METAL, "w") as f:
        f.write(to_ansi(cv, cols, rows, labels))
    print(f"Wrote {OUT_METAL} ({cols}x{rows} cells, {W}x{H} px)")

    # 2) Transparency / cutout plate over dark Doom scene background
    cols2, rows2 = 104, 30
    W2, H2 = cols2 * 2, rows2 * 3
    cv2 = make_scene_bg(W2, H2, seed=11)
    samples = [
        ("RAW", "raw", 4, "PICKED UP A MEDIKIT!  NEW GAME"),
        ("RED", "red", 26, "PICKED UP A MEDIKIT!  NEW GAME"),
        ("SOFT", "soft", 48, "ENTERING: HANGAR      OPTIONS"),
        ("GOLD", "gold", 70, "PRESS SPACE TO START  QUIT"),
    ]
    labels2 = {}
    for name, mode, y0, line1 in samples:
        draw_text(cv2, W2, H2, glyphs, 4, y0, line1, mode=mode)
        draw_text(cv2, W2, H2, glyphs, 4, y0 + 10, "AMMO 50/200  HEALTH 100%  ARMOR 0%", mode=mode)
        labels2[y0 // 3] = f"{name}  (transparent cutout + -42 shadow over scene)"
    with open(OUT_BG, "w") as f:
        f.write(to_ansi(cv2, cols2, rows2, labels2))
    print(f"Wrote {OUT_BG} ({cols2}x{rows2} cells, {W2}x{H2} px)")

    # 3) Main menu pre-rendered graphic lumps (M_NGAME, M_OPTION, M_LOADG, M_SAVEG, M_RDTHIS, M_QUITG)
    lumps = read_wad(WAD_PATH)
    raw_pal = lumps["PLAYPAL"]
    pal = [(raw_pal[i * 3], raw_pal[i * 3 + 1], raw_pal[i * 3 + 2]) for i in range(256)]
    out_menu = "docs/design/loom-doom-native-hud-menu-lumps.ansi"
    cols3, rows3 = 104, 34
    W3, H3 = cols3 * 2, rows3 * 3
    cv3 = make_scene_bg(W3, H3, seed=19)
    menu_names = ["M_NGAME", "M_OPTION", "M_LOADG", "M_SAVEG", "M_RDTHIS", "M_QUITG"]
    y = 4
    mlabels = {}
    for name in menu_names:
        if name not in lumps:
            continue
        p = decode_patch(lumps[name], pal)
        # Draw RAW on left
        for j in range(p["h"]):
            for i in range(p["w"]):
                px_val = p["pixels"][j][i]
                if px_val is not None and 0 <= 6 + i < W3 and 0 <= y + j < H3:
                    cv3[y + j][6 + i] = px_val
        mlabels[y // 3] = f"{name} (pre-rendered WAD graphic, {p['w']}x{p['h']}px)"
        y += max(p["h"], 14) + 1
    with open(out_menu, "w") as f:
        f.write(to_ansi(cv3, cols3, rows3, mlabels))
    print(f"Wrote {out_menu} ({cols3}x{rows3} cells, {W3}x{H3} px)")


if __name__ == "__main__":
    main()
