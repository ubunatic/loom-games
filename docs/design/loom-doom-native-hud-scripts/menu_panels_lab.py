#!/usr/bin/env python3
"""Generate Doom main/options/episode/load-save menu ANSI previews.

Owner-approved direction (Issue 085):
- No metal plates for menus or save/load screens.
- Keep original M_DOOM logo (scaled to available space) on the main menu.
- Keep original M_SKULL1 selector across menus.
- Render directly over the live scene, reducing scene resolution under UI
  elements to a single background color per sextant cell so the full cell
  FG+BG budget goes into crisp beveled fonts and widgets.
- Save/Load menu reproduces original dark-interior framed slot boxes.

Outputs:
    docs/design/loom-doom-native-hud-panel-main.ansi
    docs/design/loom-doom-native-hud-panel-options.ansi
    docs/design/loom-doom-native-hud-panel-episode.ansi
    docs/design/loom-doom-native-hud-panel-loadsave.ansi
"""
import math
import os
import random
import sys

SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
if SCRIPT_DIR not in sys.path:
    sys.path.insert(0, SCRIPT_DIR)

import menu_font_lab as mfl
import stcfn_lab as sl

WAD_PATH = os.path.expanduser("~/.local/share/games/doom/doom1.wad")
OUT_DIR = os.path.join("docs", "design")

# Add digits needed for save slots and labels.
EXTRA_BIG = {
    "0": [".#####.", "##...##", "##...##", "##...##", "##...##", "##...##", ".#####."],
    "1": ["..###..", ".####..", "..###..", "..###..", "..###..", "..###..", ".#####."],
    "2": [".#####.", "##...##", "....##.", "..###..", ".##....", "##.....", "#######"],
    "3": [".#####.", "##...##", "....##.", "..###..", "....##.", "##...##", ".#####."],
    "4": ["...###.", "..####.", ".##.##.", "##..##.", "#######", "....##.", "....##."],
    "5": ["#######", "##.....", "######.", ".....##", ".....##", "##...##", ".#####."],
    "6": [".#####.", "##.....", "######.", "##...##", "##...##", "##...##", ".#####."],
}
EXTRA_SMALL = {
    "0": [".###.", "#...#", "#...#", "#...#", ".###."],
    "1": [".##..", "#.#..", "..#..", "..#..", ".###."],
    "2": [".###.", "#...#", "..##.", ".#...", "#####"],
    "3": [".###.", "#...#", "..##.", "#...#", ".###."],
    "4": ["#..#.", "#..#.", "#####", "...#.", "...#."],
    "5": ["#####", "#....", "####.", "....#", "####."],
    "6": [".###.", "#....", "####.", "#...#", ".###."],
}
mfl.FONT_BIG.update(EXTRA_BIG)
mfl.FONT_SMALL.update(EXTRA_SMALL)


def clamp(v, lo=0, hi=255):
    return max(lo, min(hi, int(round(v))))


def make_scene_bg(W, H, seed=11):
    """Synthesize a dim, textured Doom-like hallway backdrop (walls, ceiling, floor)."""
    rnd = random.Random(seed)
    cv = [[(16, 14, 14) for _ in range(W)] for _ in range(H)]
    cx, cy = W * 0.5, H * 0.44
    for y in range(H):
        for x in range(W):
            dx = (x - cx) / (W * 0.5)
            dy = (y - cy) / (H * 0.5)
            if abs(dx) < 0.24 and dy > -0.35 and dy < 0.35:
                # Far shadowed corridor
                dist = math.hypot(dx * 1.4, dy)
                v = 22 + 12 * (1.0 - min(1.0, dist))
                n = rnd.uniform(-2, 2)
                c = (clamp(v * 0.95 + n), clamp(v * 0.92 + n), clamp(v * 0.85 + n))
            elif abs(dx) >= abs(dy) * 0.72:
                # Side concrete/brown Doom wall with subtle vertical ribs & brick seams
                depth = min(1.0, abs(dx))
                base = 44 + 48 * depth
                rib = -14 if (int(abs(dx) * 14) % 3 == 0) else 0
                seam = -10 if ((y // 12 + int(abs(dx) * 6)) % 2 == 0 and y % 12 == 0) else 0
                warm = 10 * depth if dx < 0 else -4 * depth
                n = rnd.uniform(-4, 4)
                c = (
                    clamp(base + rib + seam + 12 + warm + n),
                    clamp(base + rib + seam - 2 + n),
                    clamp(base + rib + seam - 12 + n),
                )
            elif dy < 0:
                # Ceiling with light strip glow near center
                depth = min(1.0, abs(dy))
                glow = 24 if abs(dx) < 0.14 else 0
                base = 28 + 30 * depth + glow
                n = rnd.uniform(-3, 3)
                c = (clamp(base + n), clamp(base * 0.96 + n), clamp(base * 0.9 + n))
            else:
                # Floor tiles
                depth = min(1.0, dy)
                tile = 8 if ((int((x - cx) / max(1, (y - cy) * 0.35)) + int(y / 6)) % 2 == 0) else -6
                base = 34 + 34 * depth + tile
                n = rnd.uniform(-3, 3)
                c = (clamp(base * 1.02 + n), clamp(base * 0.94 + n), clamp(base * 0.82 + n))
            cv[y][x] = c
    return cv


def load_wad_patches():
    lumps = sl.read_wad(WAD_PATH)
    raw_pal = lumps["PLAYPAL"]
    pal = [(raw_pal[i * 3], raw_pal[i * 3 + 1], raw_pal[i * 3 + 2]) for i in range(256)]
    out = {}
    for name in ("M_DOOM", "M_SKULL1", "M_LSLEFT", "M_LSCNTR", "M_LSRGHT"):
        out[name] = sl.decode_patch(lumps[name], pal)
    return out


def scale_patch(patch, max_w, max_h):
    sw, sh = patch["w"], patch["h"]
    scale = min(max_w / sw, max_h / sh)
    nw = max(1, int(round(sw * scale)))
    nh = max(1, int(round(sh * scale)))
    pix = [[None] * nw for _ in range(nh)]
    for y in range(nh):
        sy = min(sh - 1, int(y / scale))
        for x in range(nw):
            sx = min(sw - 1, int(x / scale))
            pix[y][x] = patch["pixels"][sy][sx]
    return {"w": nw, "h": nh, "pixels": pix}


def draw_patch_sprite(cv, sprite_mask, x0, y0, patch):
    """Draw a full-color WAD patch without flattening it to a single FG color."""
    H = len(cv)
    W = len(cv[0])
    for py, row in enumerate(patch["pixels"]):
        y = y0 + py
        if not (0 <= y < H):
            continue
        for px, c in enumerate(row):
            if c is None:
                continue
            x = x0 + px
            if 0 <= x < W:
                cv[y][x] = c
                sprite_mask[y][x] = True


def measure_text(text, mode="title", gap=2):
    pen = 0
    for ch in text:
        if mode == "big":
            g = mfl.FONT_BIG.get(ch.upper(), mfl.FONT_BIG[" "])
        elif mode == "small":
            g = mfl.FONT_SMALL.get(ch.upper(), mfl.FONT_SMALL[" "])
        else:
            if ch.isupper() or ch in "!:.-":
                g = mfl.FONT_BIG.get(ch, mfl.FONT_BIG[" "])
            else:
                g = mfl.FONT_SMALL.get(ch.upper(), mfl.FONT_SMALL[" "])
        pen += len(g[0]) + gap
    return max(0, pen - gap)


def draw_menu_text(cv, ui_mask, x0, y0, text, mode="title", gap=2, seed=11, bright=False):
    """Draw beveled red menu text and mark only glyph pixels in ui_mask.

    Drop shadows darken the cell BG instead of competing for the FG slot.
    """
    h = len(cv)
    w = len(cv[0])
    rnd = random.Random(seed)
    fill = {}
    pen = x0
    for ch in text:
        if mode == "big":
            g = mfl.FONT_BIG.get(ch.upper(), mfl.FONT_BIG[" "])
            oy = y0
        elif mode == "small":
            g = mfl.FONT_SMALL.get(ch.upper(), mfl.FONT_SMALL[" "])
            oy = y0 + 2
        else:
            if ch.isupper() or ch in "!:.-":
                g = mfl.FONT_BIG.get(ch, mfl.FONT_BIG[" "])
                oy = y0
            else:
                g = mfl.FONT_SMALL.get(ch.upper(), mfl.FONT_SMALL[" "])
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

    rg = {}
    for (x, y), (ix, iy, gh) in fill.items():
        has_up = (x, y - 1) in fill
        has_left = (x - 1, y) in fill
        has_down = (x, y + 1) in fill
        has_right = (x + 1, y) in fill
        v = (170 if bright else 148) - 2 * iy
        if not has_up:
            v += 62
        elif not has_left:
            v += 34
        if not has_down:
            v -= 30
        elif not has_right:
            v -= 24
        v += rnd.randint(-8, 8)
        rg[(x, y)] = max(112, min(240 if bright else 215, v))

    for (x, y), v in rg.items():
        cv[y][x] = (v, 18 if bright else 0, 12 if bright else 0)
        ui_mask[y][x] = True
    return pen


def draw_slider(scene, cv, ui_mask, x0, y0, w, h, val, vmax=15):
    """Crisp thermometer-style slider without a metal plate behind it.

    Outer frame and inner track live on scene/cv so only the red knob uses the
    cell FG budget (no averaging dark track with bright knob).
    """
    H, W = len(cv), len(cv[0])
    for x in range(x0, x0 + w):
        for y in range(y0, y0 + h):
            if not (0 <= x < W and 0 <= y < H):
                continue
            if y in (y0, y0 + h - 1) or x in (x0, x0 + w - 1):
                c = (120, 118, 114)
            else:
                c = (24, 22, 22)
            scene[y][x] = c
            cv[y][x] = c
    inner_w = w - 6
    knob_x = x0 + 3 + int(round((inner_w - 4) * (val / vmax)))
    for x in range(x0 + 3, x0 + w - 3):
        for y in range(y0 + 3, y0 + h - 3):
            if knob_x <= x < knob_x + 4:
                cv[y][x] = (210, 46, 36) if y < y0 + h // 2 else (130, 18, 14)
                ui_mask[y][x] = True
            else:
                c = (54, 52, 50)
                scene[y][x] = c
                cv[y][x] = c


def draw_stcfn_text(cv, ui_mask, x0, y0, text, stcfn, gap=0):
    """Draw real RAW STCFN* glyphs from doom1.wad inside save/load slot boxes.

    Skip the baked-in dark outline (R <= 80) so counters/holes (A/B/D/E/O/P/R)
    stay crisp against the dark box fill instead of averaging into solid blobs.
    """
    H, W = len(cv), len(cv[0])
    pen = x0
    for ch in text.upper():
        if ch == " ":
            pen += 4
            continue
        g = stcfn.get(ch)
        if not g:
            pen += 4
            continue
        for iy, row in enumerate(g["rgb"]):
            y = y0 + iy
            if not (0 <= y < H):
                continue
            for ix, rgb in enumerate(row):
                if rgb is None or rgb[0] <= 80:
                    continue
                x = pen + ix
                if 0 <= x < W:
                    cv[y][x] = tuple(rgb)
                    ui_mask[y][x] = True
        pen += g["w"] + gap
    return pen


def draw_original_save_box(scene, cv, ui_mask, x0, y0, w, text, stcfn, patches, focused=False, cursor=False):
    """Replicate original Doom M_LSLEFT/M_LSCNTR/M_LSRGHT save bar from doom1.wad.

    Patch height is 14px; placing it at y0+1 aligns it to 5 exact 3px cell rows:
    - cell row 0 (y0+0..2): top olive bevel (patch rows 0..1)
    - cell rows 1-3 (y0+3..11): warm brown trough interior (patch rows 2..10)
    - cell row 4 (y0+12..14): bottom olive bevel (patch rows 11..13)
    Only bright STCFN* strokes and cursor use ui_mask; the tiled patch stays on
    scene/cv so text renders razor-sharp over the warm brown trough.
    """
    H, W = len(cv), len(cv[0])
    left_p = patches["M_LSLEFT"]
    cntr_p = patches["M_LSCNTR"]
    rght_p = patches["M_LSRGHT"]
    # Keep patch width a multiple of 8 for clean tiling.
    tiles = max(1, (w - left_p["w"] - rght_p["w"]) // cntr_p["w"])
    total_w = left_p["w"] + tiles * cntr_p["w"] + rght_p["w"]
    py0 = y0 + 1
    lift = 10 if focused else 0

    def blit_bg(patch, ox):
        for py, row in enumerate(patch["pixels"]):
            y = py0 + py
            if not (0 <= y < H):
                continue
            for px, c in enumerate(row):
                if c is None:
                    continue
                x = ox + px
                if 0 <= x < W:
                    if lift:
                        c = (clamp(c[0] + lift), clamp(c[1] + lift), clamp(c[2] + lift // 2))
                    scene[y][x] = c
                    cv[y][x] = c

    blit_bg(left_p, x0)
    ox = x0 + left_p["w"]
    for _ in range(tiles):
        blit_bg(cntr_p, ox)
        ox += cntr_p["w"]
    blit_bg(rght_p, ox)

    tx = x0 + 8
    ty = y0 + 4  # bright STCFN* strokes (rows 1..5) center inside y0+3..11 trough
    end_x = draw_stcfn_text(cv, ui_mask, tx, ty, text, stcfn)
    if cursor:
        cx = end_x + 1
        for y in range(y0 + 4, y0 + 11):
            for x in range(cx, cx + 2):
                if 0 <= x < W and 0 <= y < H:
                    cv[y][x] = (230, 220, 190)
                    ui_mask[y][x] = True


def quantize_two_color(pts):
    lums = [0.299 * c[0] + 0.587 * c[1] + 0.114 * c[2] for c in pts]
    mn, mx = min(lums), max(lums)
    if mx - mn < 4:
        avg = tuple(clamp(sum(c[k] for c in pts) / len(pts)) for k in range(3))
        return f"\x1b[48;2;{avg[0]};{avg[1]};{avg[2]}m "
    mid = (mn + mx) / 2
    bits = 0
    fg_l, bg_l = [], []
    for i, c in enumerate(pts):
        if lums[i] >= mid:
            bits |= 1 << i
            fg_l.append(c)
        else:
            bg_l.append(c)
    fg = tuple(clamp(sum(c[k] for c in fg_l) / len(fg_l)) for k in range(3))
    bg = tuple(clamp(sum(c[k] for c in bg_l) / len(bg_l)) for k in range(3))
    if bits == 63:
        return f"\x1b[48;2;{fg[0]};{fg[1]};{fg[2]}m "
    if bits == 0:
        return f"\x1b[48;2;{bg[0]};{bg[1]};{bg[2]}m "
    return f"\x1b[38;2;{fg[0]};{fg[1]};{fg[2]};48;2;{bg[0]};{bg[1]};{bg[2]}m{mfl.SEXT[bits]}"


def emit_with_bg_reduction(scene, final_cv, ui_mask, sprite_mask):
    """Emit 2x3 sextant ANSI.

    - sprite_mask cells (M_DOOM, M_SKULL1/2): full 2-color per-cell sextant
      quantization preserving multi-color bevels & glowing red eyes; transparent
      scene pixels in those cells collapse to a single reduced scene BG color.
    - ui_mask cells (fonts, sliders, save boxes): single averaged FG color +
      single reduced scene BG color so the full cell budget goes into crispness.
    - Untouched scene cells: full 2-color sextant quantization of the scene.
    """
    H = len(final_cv)
    W = len(final_cv[0])
    rows = []
    for cy in range(0, H, 3):
        parts = []
        for cx in range(0, W, 2):
            has_sprite = False
            has_ui = False
            ui_pts = []
            bg_pts = []
            for dy in range(3):
                for dx in range(2):
                    x, y = cx + dx, cy + dy
                    if sprite_mask[y][x]:
                        has_sprite = True
                    elif ui_mask[y][x]:
                        has_ui = True
                        ui_pts.append((dx, dy, final_cv[y][x]))
                    bg_pts.append(scene[y][x])
            # Single BG color from the underlying scene at true brightness (no shadow halo)
            br = clamp(sum(c[0] for c in bg_pts) / len(bg_pts))
            bg = clamp(sum(c[1] for c in bg_pts) / len(bg_pts))
            bb = clamp(sum(c[2] for c in bg_pts) / len(bg_pts))
            if has_sprite:
                # Preserve multi-color sprite detail; flatten only transparent scene pixels
                pts = [
                    final_cv[cy + dy][cx + dx]
                    if (sprite_mask[cy + dy][cx + dx] or ui_mask[cy + dy][cx + dx])
                    else (br, bg, bb)
                    for dy in range(3)
                    for dx in range(2)
                ]
                parts.append(quantize_two_color(pts))
            elif has_ui:
                fr = clamp(sum(c[0] for _, _, c in ui_pts) / len(ui_pts))
                fg = clamp(sum(c[1] for _, _, c in ui_pts) / len(ui_pts))
                fb = clamp(sum(c[2] for _, _, c in ui_pts) / len(ui_pts))
                bits = 0
                for dx, dy, _ in ui_pts:
                    bits |= 1 << (dy * 2 + dx)
                if bits == 63:
                    parts.append(f"\x1b[48;2;{fr};{fg};{fb}m ")
                else:
                    parts.append(f"\x1b[38;2;{fr};{fg};{fb};48;2;{br};{bg};{bb}m{mfl.SEXT[bits]}")
            else:
                pts = [final_cv[cy + dy][cx + dx] for dy in range(3) for dx in range(2)]
                parts.append(quantize_two_color(pts))
        rows.append("".join(parts) + "\x1b[0m")
    return "\n".join(rows) + "\n"


def write_preview(name, scene, final_cv, ui_mask, sprite_mask):
    path = os.path.join(OUT_DIR, name)
    text = emit_with_bg_reduction(scene, final_cv, ui_mask, sprite_mask)
    with open(path, "w", encoding="utf-8") as f:
        f.write(text)
    cols = len(final_cv[0]) // 2
    rows = len(final_cv) // 3
    print(f"wrote {path} ({cols}x{rows} cells, {len(final_cv[0])}x{len(final_cv)} px)")


def new_frame(W, H, seed):
    scene = make_scene_bg(W, H, seed=seed)
    cv = [row[:] for row in scene]
    ui_mask = [[False] * W for _ in range(H)]
    sprite_mask = [[False] * W for _ in range(H)]
    return scene, cv, ui_mask, sprite_mask


def build_main(patches):
    W, H = 240, 156  # 120x52 cells (fits 1:1 123x60 M_DOOM + menu items comfortably)
    scene, cv, mask, smask = new_frame(W, H, seed=11)
    # Exact 1:1 M_DOOM logo (123x60) — no downscale blur
    logo = patches["M_DOOM"]
    draw_patch_sprite(cv, smask, (W - logo["w"]) // 2, 8, logo)
    skull = patches["M_SKULL1"]
    items = ["New Game", "Options", "Load Game", "Save Game", "Read This!", "Quit Game"]
    x_text = 74
    y = 76
    for i, label in enumerate(items):
        if i == 0:
            draw_patch_sprite(cv, smask, x_text - skull["w"] - 6, y - 5, skull)
        draw_menu_text(cv, mask, x_text, y, label, mode="title", bright=(i == 0))
        y += 12
    write_preview("loom-doom-native-hud-panel-main.ansi", scene, cv, mask, smask)


def build_options(patches):
    W, H = 264, 132  # 132x44 cells
    scene, cv, mask, smask = new_frame(W, H, seed=17)
    skull = patches["M_SKULL1"]
    title = "OPTIONS"
    draw_menu_text(cv, mask, (W - measure_text(title, mode="big")) // 2, 14, title, mode="big", bright=True)
    x_text = 50
    rows = [
        ("End Game", None, None),
        ("Messages:", "ON", None),
        ("Fullscreen:", "OFF", None),
        ("Mouse Sensitivity", None, 9),
        ("Sound Volume", None, None),
    ]
    y = 36
    for i, (label, toggle, slider) in enumerate(rows):
        if i == 3:
            draw_patch_sprite(cv, smask, x_text - skull["w"] - 6, y - 5, skull)
        draw_menu_text(cv, mask, x_text, y, label, mode="title", bright=(i == 3))
        if toggle is not None:
            draw_menu_text(cv, mask, x_text + measure_text(label, mode="title") + 10, y, toggle, mode="title", bright=(toggle == "ON"))
        if slider is not None:
            draw_slider(scene, cv, mask, x_text, y + 12, 132, 9, slider, vmax=15)
            y += 12
        y += 16
    write_preview("loom-doom-native-hud-panel-options.ansi", scene, cv, mask, smask)


def build_episode(patches):
    W, H = 264, 108  # 132x36 cells
    scene, cv, mask, smask = new_frame(W, H, seed=23)
    skull = patches["M_SKULL1"]
    title = "Which Episode"
    draw_menu_text(cv, mask, (W - measure_text(title, mode="title")) // 2, 14, title, mode="title", bright=True)
    x_text = 42
    items = ["Knee-Deep in the Dead", "The Shores of Hell", "Inferno"]
    y = 40
    for i, label in enumerate(items):
        if i == 0:
            draw_patch_sprite(cv, smask, x_text - skull["w"] - 6, y - 5, skull)
        draw_menu_text(cv, mask, x_text, y, label, mode="title", bright=(i == 0))
        y += 18
    write_preview("loom-doom-native-hud-panel-episode.ansi", scene, cv, mask, smask)


def build_loadsave(patches, stcfn):
    W, H = 264, 150  # 132x50 cells
    scene, cv, mask, smask = new_frame(W, H, seed=29)
    skull = patches["M_SKULL1"]
    title = "Save game"  # <big>S</big>AVE GAME via title mode (FONT_BIG initial, FONT_SMALL rest)
    draw_menu_text(cv, mask, (W - measure_text(title, mode="title")) // 2, 12, title, mode="title", bright=True)
    slots = [
        "HANGAR START",
        "EMPTY SLOT",
        "TOXIC REFINERY",
        "EMPTY SLOT",
        "EMPTY SLOT",
        "EMPTY SLOT",
    ]
    bx = 52
    bw = 176
    y = 36
    for i, text in enumerate(slots):
        focused = i == 2
        if focused:
            draw_patch_sprite(cv, smask, bx - skull["w"] - 6, y - 2, skull)
        draw_original_save_box(scene, cv, mask, bx, y, bw, text, stcfn, patches, focused=focused, cursor=focused)
        y += 18
    write_preview("loom-doom-native-hud-panel-loadsave.ansi", scene, cv, mask, smask)


def main():
    patches = load_wad_patches()
    stcfn = sl.extract_stcfn(WAD_PATH)
    build_main(patches)
    build_options(patches)
    build_episode(patches)
    build_loadsave(patches, stcfn)


if __name__ == "__main__":
    main()
