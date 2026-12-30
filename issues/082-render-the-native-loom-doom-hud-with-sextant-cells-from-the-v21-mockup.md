# 082 — Render the native loom-doom HUD with sextant cells from the v21 mockup

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: 041/042 (values), 043 (replacement spec), 044-046 (element tickets, overlap), 040/052 (performance)

---

/goal In sextant mode, loom-doom draws the status bar as native cells that match the v21 mockup, with live values,
tests and a user live check; or stop and report when blocked on a user decision.

**How you are graded**: the user compares the live HUD with v21 in their own terminal. Digits and frames must be
cell-for-cell equal to the mockup, no cell may need more than two colours, and unchanged elements must not be
redrawn. A build that only looks similar, or that changes the approved design to fit the code, is not done.

## 1. Problem & Motivation
The Doom status bar is downscaled with the frame and gets blurry. The user designed a native HUD that mimics it
(metal plates, big red numbers, face, key cards, ammo table). This ticket records how to render it.

## 2. Design (approved mockups)
References: `docs/design/loom-doom-native-hud-v21.ansi` (full HUD; not committed, it holds a
game scene from id Software's data; the face is replaced by a silhouette) and `docs/design/loom-doom-native-hud-v9i-digits.ansi` (digits).

- 9 cell rows x 140 columns, centred. The 3D scene stays visible on both sides. Native cell size; not scaled.
- Panel widths in subpixels (2x3 per cell): ammo 42, health 54, arms 32, face 32, armor 54, keys 10, table 56.
- Plates: 1-subpixel top and side bevels, no bottom bevel (they run off the screen). A plate with a dark right
  side has `🬕` in its top row, fg (119,119,119), bg the side's dark tone.
- A cell holds only two colours. Every shape and bevel is built around that.

## 3. How to render

| Element | Method | Redraw |
|---|---|---|
| Metal plates, labels | rendered once (or baked), fixed noise seed | on resize |
| Big numbers | Cati library (`sextant.RenderToGrid`), one cached cell block per (field, value) | on value change |
| Arms buttons, ammo table | drawn into the pixel canvas, rendered with Cati (3x5 small font) | on value change |
| Key column, corner cells | hand-built cells (glyph, fg, bg, bold); no pixel conversion | on key pickup |
| Face | cropped from the live frame, source x 142..178, y 168..200, trimmed to the panel width | on change |

- Use Cati, not the game's fast path: `renderSextantFast` differed from Cati in 103 of 840 cells (brighter
  stripes), and the user approved the Cati look. Write an own HUD renderer only if measurements require it.
- Values: `GameStats` (`internal/doom/stats.go`) has health, armor, ammo, max ammo, weapons and keys. It has no
  face state, hence the crop. Ammo never exceeds 3 digits (maxima 200/400, 50/100, 50/100, 300/600).
- Data (geometry, colours, digit shapes, key variants) goes into an embedded spec (`docs/Spec.md`, 043), not
  into Go constants.
- Rows beside the bar still belong to the 3D view and repaint every frame; measure that cost (040, 052).

### Big digits
Fill 10x10 subpixels in a 12x12 box = 6x4 cells, box x even and y a multiple of 3, advance 12, so no digit
shares a cell with another. Rows of the fill (`#` set):

```
T=.########.  S=#########.  F=##########  L=###.......  R=.......###  B=###....###
0  T F B B B B B B F T
1  ..######..  .#######..  .#######..  then 7x ...#####..
2  S F R R .######### S L L F F
3  S F R R ..######## ..######## R R F S
4  4x ###...###.  2x #########.  4x ......###.
5  F F L L S F R R F S
6  .######### F L L S F B B F T
7  ########..  #########.  then 8x ......####
8  T F B B T T B B F T
9  T F B B F .######### R R F S
%  ###....###  ###...###.  ###...###.  .....###..  ....###...  ...###....  ..###.....  .###...###  .###...###  ###....###
```

- Frame: (67,0,0), all 8 neighbours of the fill; a cell with fill holds only fill and frame.
- Shadow: the fill+frame shape offset (1,1) and (2,2). For 3, 6, 9 and % drop subpixels (13,13), (12,13), (13,12)
  of the box. Grain: `clamp(48 + (metal-82)*0.6, 36, 60)`; a mixed cell has one tone per side.
- A shadow cell that also has frame turns its metal subpixels into shadow; other metal there is at least 76.
- Red bevel: body `148-2*row`; top edge +62, else left +34; bottom edge -30, else right -24; noise ±9 seeded per
  glyph; clamp 112..215; a cell with frame flattens its fill to the mean.

### Key column
5x9 cells, 3 rows per card. Card: `🬦⁝≡` (`⁝≡` bold); fg of `🬦` is the card colour on metal.

| Card | Card colour | Ink |
|---|---|---|
| blue | (45,75,205) | (196,210,248) |
| yellow | (212,176,20) | (62,46,8) |
| red | (198,20,20) | (240,200,190) |

Bevel: light top line per key (metal+52), dark = metal-28 for the card shadow (below only), bottom line (not under
the last key) and right side; light left line at x1; lower keys' top lines stop 2 subpixels early. Grain as on the
plates. `⁝` and `≡` are ambiguous-width and may be 2 wide on CJK-width terminals.

## 4. Open questions
- Behaviour in half and quad mode and on terminals narrower than 140 columns (proposal: keep Doom's own bar).
- Whether 043's spec format comes first, or this HUD starts it.
- Look of a missing key card, the 400/100/600 backpack maxima and a 3-digit health are not mocked up.

## 5. Verification
- Tests: each digit and key card against expected cells; two-colour rule; all digit pairs leave digits and frames
  unchanged; unchanged values cause no redraw.
- User live check: values follow play; compare with v21.

The mockup scripts are ephemeral (`/tmp/loom-hud-mock/`); a copy is in `docs/design/loom-doom-native-hud-scripts/`
(/tmp paths hardcoded). `hud9.py`, `compose_i.py` and `hud21.py` hold the noise, digit and key rules.
