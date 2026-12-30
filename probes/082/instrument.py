#!/usr/bin/env python3
"""Instrument a scratch copy of the pinned Chocolate Doom source."""
import shutil
import sys
from pathlib import Path


root = Path(sys.argv[1]) / "src"
shutil.copyfile(Path(__file__).with_name("hud_canary.h"), root / "hud_canary.h")


def insert(path, anchor, code):
    p = root / path
    text = p.read_text()
    if text.count(anchor) != 1:
        raise SystemExit(f"unexpected upstream source: {p}: {anchor!r}")
    p.write_text(text.replace(anchor, code + anchor, 1))


insert("doom/st_stuff.c", '#include "st_lib.h"', '''#include <string.h>
#include "hud_canary.h"
#include "i_swap.h"
''')
insert("doom/st_stuff.c", "void ST_Drawer (boolean fullscreen, boolean refresh)", '''pixel_t hud082_face[2][SCREENWIDTH * SCREENHEIGHT];

boolean HUD082_Face(void)
{
    patch_t *face;
    int x, y, w, h, i;
    if (st_faceindex < 0 || st_faceindex >= ST_NUMFACES)
        return false;
    face = faces[st_faceindex];
    x = ST_FACESX - SHORT(face->leftoffset);
    y = ST_FACESY - SHORT(face->topoffset);
    w = SHORT(face->width);
    h = SHORT(face->height);
    if (w <= 0 || h <= 0 || x < HUD082_FACE_X || y < HUD082_FACE_Y ||
        x + w > HUD082_FACE_X + HUD082_FACE_W ||
        y + h > HUD082_FACE_Y + HUD082_FACE_H)
        return false;
    for (i = 0; i < 2; ++i)
    {
        memset(hud082_face[i], i ? 255 : 0, sizeof(hud082_face[i]));
        V_UseBuffer(hud082_face[i]);
        V_DrawPatch(ST_FACESX, ST_FACESY, face);
    }
    V_RestoreBuffer();
    return true;
}

''')
insert("doom/d_main.c", '#include "doomstat.h"', '#include "hud_canary.h"\n')
insert("doom/d_main.c", '    redrawsbar = false;', '    hud082_ready = false;\n')
insert("doom/d_main.c", '    return wipe;', '''    if (!wipe && gamestate == GS_LEVEL && gametic && usergame &&
        !netgame && !demoplayback && !automapactive && !menuactive && !paused &&
        displayplayer == consoleplayer && viewheight == SCREENHEIGHT &&
        scaledviewwidth == SCREENWIDTH && !viewwindowx && !viewwindowy &&
        HUD082_Face())
    {
        static int first_tic = -1;
        player_t *p = &players[displayplayer];
        if (first_tic < 0)
            first_tic = gametic;
        // Deterministic hazard for the probe: arm the current sector after
        // the idle/movement samples. Normal P_PlayerInSpecialSector applies
        // damage on a subsequent tic; never set HP or the face ourselves.
        if (getenv("HUD082_FRAMES") && gametic - first_tic >= 100)
            p->mo->subsector->sector->special = 5;
        hud082_metadata[0] = gametic;
        hud082_metadata[1] = p->health;
        hud082_metadata[2] = p->damagecount;
        hud082_metadata[3] = p->mo->x;
        hud082_metadata[4] = p->mo->y;
        hud082_metadata[5] = p->mo->angle;
        hud082_ready = true;
    }

''')
insert("i_video.c", '#include "SDL.h"', '#include "hud_canary.h"\n#include <stdio.h>\n')
insert("i_video.c", 'void I_FinishUpdate (void)', '''boolean hud082_ready;
int32_t hud082_metadata[6];

static void HUD082_Publish(void)
{
    static FILE *out;
    const char *path = getenv("HUD082_FRAMES");
    int k, y;
    hud082_ready = false;
    if (!path)
        return;
    if (!out)
    {
        out = fopen(path, "wb");
        if (!out)
            I_Error("HUD082: cannot open sample stream");
    }
    // Native endian, local probe only. All parts precede the same SDL blit.
    if (fwrite(hud082_metadata, sizeof(hud082_metadata), 1, out) != 1 ||
        fwrite(palette, sizeof(palette), 1, out) != 1 ||
        fwrite(I_VideoBuffer, SCREENWIDTH * SCREENHEIGHT, 1, out) != 1)
        I_Error("HUD082: sample write failed");
    for (k = 0; k < 2; ++k)
        for (y = HUD082_FACE_Y; y < HUD082_FACE_Y + HUD082_FACE_H; ++y)
            if (fwrite(hud082_face[k] + y * SCREENWIDTH + HUD082_FACE_X,
                       HUD082_FACE_W, 1, out) != 1)
                I_Error("HUD082: face write failed");
    if (fflush(out) != 0)
        I_Error("HUD082: sample flush failed");
}

''')
insert("i_video.c", '    SDL_LockTexture(texture, &blit_rect, &argbbuffer->pixels,', '''    if (hud082_ready)
        HUD082_Publish();

''')
