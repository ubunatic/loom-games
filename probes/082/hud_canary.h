/* Standalone Chocolate Doom 3.1.1 source probe, not a Loom engine ABI. */
#ifndef HUD082_CANARY_H
#define HUD082_CANARY_H

#include "i_video.h"

#define HUD082_FACE_X 144
#define HUD082_FACE_Y 168
#define HUD082_FACE_W 32
#define HUD082_FACE_H 32

boolean HUD082_Face(void);
/* Set only for a complete fullscreen level draw; consumed at presentation. */
extern boolean hud082_ready;
extern int32_t hud082_metadata[6]; /* tic, health, damagecount, x, y, angle */
/* Two draws of the same patch on different backgrounds: equality marks ink. */
extern pixel_t hud082_face[2][SCREENWIDTH * SCREENHEIGHT];

#endif
