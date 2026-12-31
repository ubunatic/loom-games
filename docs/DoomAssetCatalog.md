# Doom Asset & TUI Coverage Catalog

Tracks every non-world Doom graphic, font, and screen asset from `doom1.wad` and `goom/internal/doom/`, comparing its **current renderer** in `loom-doom --native-hud` against its **target TUI state**.

> **Status legend:**
> - `native` — rendered directly by `loom-doom` using native sextant/cell specs
> - `native-partial` — rendered natively, but with known clarity/bleed or coverage gaps
> - `goom` — still drawn by `goom` into the RGBA framebuffer and passed through via sextant quantization
> - `keep` — intentionally kept as `goom` artwork (or live game framebuffer)

---

## 1. Status Bar & HUD (`082`)

| Asset / Lump pattern | `goom` source | Screen / Context | Current | Target | Issue |
|---|---|---|---|---|---|
| `STBAR`, `STARMS` | `stbar.go:148,169` | Bottom 32 px status bar background | `native` | Brushed-metal sextant plates (`spec/doom-native-hud.yaml`) | 082 |
| `STTNUM0..9`, `STTMINUS`, `STTPRCNT` | `stbar.go:174-187` | Big AMMO, HEALTH, ARMOR counters | `native` | Beveled red `font_big` digits | 082 |
| `STGNUM0..9`, `STYSNUM0..9` | `stbar.go:158` | ARMS weapon grid (`2..7`) | `native` | Native arms boxes (dim/lit) | 082 |
| `STKEYS0..5` | `stbar.go:201-203` | Keycards & skull keys | `native` | Native key panel cells | 082 |
| `STCFN` / ammo table labels | `stbar.go:138` | `BULL`, `SHEL`, `RCKT`, `CELL` table | `native` | Native `font_small` table | 082 |
| `STF*` (46 lumps: `STFST*`, `STFTL*`, `STFTR*`, `STFOUCH*`, `STFEVL*`, `STFKILL*`, `STFGOD0`, `STFDEAD0`) | `stbar.go:194`, `status.go:33` | Animated Doomguy face | `native` | Exported as 32×32 RGBA, composited into native face box | 082 |
| `STDISK`, `STCDROM` | *(not used by `goom`)* | Disk/CD busy icon | `unused` | Skip | — |
| `BRDR_TL`, `BRDR_T`, `BRDR_TR`, `BRDR_L`, `BRDR_R`, `BRDR_BL`, `BRDR_B`, `BRDR_BR` | *(bypassed in `FullView`)* | Classic reduced-view bevel border | `unused` | Bypassed by `FullView` / `--exact` | 083 |

---

## 2. Fonts & Dynamic Text Overlays (`084`)

| Asset / Lump pattern | `goom` source | Screen / Context | Current | Target | Issue |
|---|---|---|---|---|---|
| `STCFN033..096` (63 glyphs exported) | `video.go:27`, `stbar.go:214` | HUD pickup/status messages (`stbar.msg`) | `native` | Post-`renderRows` RAW `STCFN*` overlay (no 3-color scene clash; skip `R<=80` dark outline inside `ui_mask` so counters stay open) | 084 |
| `STCFN*` (level title) | `game.go:332` | Level title on automap | `native` | Native RAW `STCFN*` overlay (strip dark outline in `ui_mask`, no drop shadow on live scene) | 084 |
| `STCFN*` (`textCentered`) | `menu.go:461` | Menu prompts, confirmation & error dialogs | `native` | Native RAW `STCFN*` inside clean framed box or over BG-only scene cells | 084, 085 |
| `STCFN*` (`textLarge`) | `menu.go:451`, `inter.go:131` | Fallback menu labels & intermission titles | `native` menus; `goom` intermission | Native beveled menu font (`FONT_BIG` 10 px / `FONT_SMALL` 8 px, post-`renderRows`) | 084, 086 |
| `STCFN*` (save slot strings) | `menu_save.go:125` | `EMPTY SLOT` and typed save descriptions | `native` | RAW `STCFN*` (`R>80` strokes only, with original glyph top offsets) centered inside `M_LS*` trough rows `y0+3..11` (no bevel collision, no cross-row bleed) | 084, 085 |
| `STCFN*` (finale text) | `finale.go:212` | End-of-episode story crawl | `native` | Native RAW `STCFN*` over the original finale backdrop (scene reduced only under strokes) | 084, 086 |

---

## 3. Main & Sub-Menu Assets (`084`, `085`)

### 3a. Menu Titles & Headers

| Asset / Lump | `goom` source | Screen / Context | Current | Target | Issue |
|---|---|---|---|---|---|
| `M_DOOM` | `menu.go:60` | Main menu title logo (`123×60` px WAD patch) | `native` | Keep original multi-color WAD patch via 2-color per-cell sextants (`sprite_mask`); render 1:1 or scale cleanly to fit, collapse only transparent pixels to reduced scene BG; no shadows | 085 |
| `M_EPISOD` | `menu.go:73` | "Which Episode" header | `native` | Beveled red menu title (`title` casing: `FONT_BIG` initials, `FONT_SMALL` rest) over BG-only scene cells; no drop shadow | 084, 085 |
| `M_NEWG` | `menu.go:83` | "New Game" header | `native` | Beveled red menu title (`FONT_BIG` / `FONT_SMALL`) over BG-only scene cells; no drop shadow | 084, 085 |
| `M_SKILL` | `menu.go:84` | "Choose Skill Level" header | `native` | Beveled red menu title (`FONT_BIG` / `FONT_SMALL`) over BG-only scene cells; no drop shadow | 084, 085 |
| `M_OPTTTL` | `menu.go:91` | "Options" header (`OPTIONS`) | `native` | Beveled red `FONT_BIG` header centered over BG-only scene cells; no drop shadow | 084, 085 |
| `M_SVOL` | `menu.go:110` | "Sound Volume" header | `native` | Beveled red menu title (`FONT_BIG` / `FONT_SMALL`) over BG-only scene cells; no drop shadow | 084, 085 |
| `M_LOADG`, `M_LGTTL` | `menu.go:121` | "Load Game" header (`<big>L</big>OAD GAME`) | `native` | Beveled red title-case menu font: `L` in `FONT_BIG` (10 px), `OAD GAME` in `FONT_SMALL` (8 px), centered over BG-only scene cells; no drop shadow | 084, 085 |
| `M_SAVEG`, `M_SGTTL` | `menu.go:122` | "Save Game" header (`<big>S</big>AVE GAME`) | `native` | Beveled red title-case menu font: `S` in `FONT_BIG` (10 px), `AVE GAME` in `FONT_SMALL` (8 px), centered over BG-only scene cells; no drop shadow | 084, 085 |

### 3b. Menu Items

| Asset / Lump | `goom` source | Screen / Context | Current | Target | Issue |
|---|---|---|---|---|---|
| `M_NGAME` | `menu.go:61` | "New Game" | `native` | Post-`renderRows` beveled font over BG-only scene cells | 084, 085 |
| `M_OPTION` | `menu.go:62` | "Options" | `native` | Post-`renderRows` beveled font over BG-only scene cells | 084, 085 |
| `M_LOADG` | `menu.go:63` | "Load Game" | `native` | Post-`renderRows` beveled font over BG-only scene cells | 084, 085 |
| `M_SAVEG` | `menu.go:64` | "Save Game" | `native` | Post-`renderRows` beveled font over BG-only scene cells | 084, 085 |
| `M_RDTHIS` | `menu.go:65` | "Read This!" | `native` | Post-`renderRows` beveled font over BG-only scene cells | 084, 085 |
| `M_QUITG` | `menu.go:66` | "Quit Game" | `native` | Post-`renderRows` beveled font over BG-only scene cells | 084, 085 |
| `M_EPI1`–`M_EPI4` | `menu.go:75` | Episode names (Knee-Deep / Shores / Inferno / Thy Flesh Consumed) | `native` | Native beveled font over BG-only scene cells (viewport-safe) | 084, 085 |
| `M_JKILL`, `M_ROUGH`, `M_HURT`, `M_ULTRA`, `M_NMARE` | `menu.go:85` | Skill difficulty labels | `native` | Post-`renderRows` beveled font over BG-only scene cells | 084, 085 |
| `M_ENDGAM` | `menu.go:92` | "End Game" | `native` | Post-`renderRows` beveled font over BG-only scene cells | 084, 085 |
| `M_MESSG` | `menu.go:93` | "Messages" | `native` | Post-`renderRows` beveled font over BG-only scene cells | 084, 085 |
| Custom `Fullscreen:` | `menu.go` (options) | Fullscreen toggle row | `native` | Native beveled font + toggle over BG-only scene cells | 084, 085 |
| `M_MSENS` | `menu.go:101` | "Mouse Sensitivity" | `native` | Post-`renderRows` beveled font over BG-only scene cells | 084, 085 |
| `M_SVOL` | `menu.go:103` | "Sound Volume" | `native` | Post-`renderRows` beveled font over BG-only scene cells | 084, 085 |
| `M_SFXVOL`, `M_MUSVOL` | `menu.go:111,113` | SFX & Music volume labels | `native` | Post-`renderRows` beveled font over BG-only scene cells | 084, 085 |
| `M_DETAIL`, `M_DISOPT`, `M_GDHIGH`, `M_GDLOW`, `M_DISP`, `M_SCRNSZ` | *(not used by `goom`)* | Legacy detail / screen-size options | `unused` | Skip | — |

### 3c. Menu Controls & Chrome

| Asset / Lump | `goom` source | Screen / Context | Current | Target | Issue |
|---|---|---|---|---|---|
| `M_SKULL1`, `M_SKULL2` | `menu.go:397-399` | Animated menu cursor (`20×19` px WAD patches, `left=0, top=-1`) | `native` | Keep original multi-color WAD patches via 2-color per-cell sextants (`sprite_mask`) to preserve bone shading & red eyes; collapse only transparent pixels to true reduced scene BG; no shadow halo | 085 |
| `M_MSGON`, `M_MSGOFF` | `menu.go:357-359` | `ON` / `OFF` toggle badges | `native` | Native beveled `FONT_BIG` / `FONT_SMALL` `ON` (bright) / `OFF` (dim) over BG-only scene cells; no drop shadow | 084, 085 |
| `M_THERML`, `M_THERMM`, `M_THERMR`, `M_THERMO` | `menu.go:365-370` | Thermometer slider widgets | `native` | Frame & dark track live on `scene`/`cv`; only red knob uses `ui_mask` FG slot (no dark/bright averaging) | 085 |
| `M_LSLEFT`, `M_LSCNTR`, `M_LSRGHT` | `menu_save.go:111-115` | Save/load slot input bars (`8×14` px tiled WAD patches: olive-green bevel frame + speckled warm brown trough) | `native` | Exact tiled WAD patches placed at `y0+1` across 5 cell rows (15 px): row 0 top olive bevel, rows 1–3 (`y0+3..11`) brown trough interior, row 4 bottom olive bevel. Patch stays on `scene`/`cv`; only `R>80` RAW `STCFN*` strokes + cursor use `ui_mask`. No metal plates, no drop shadows; focused slot lifts trough `+10`. | 084, 085 |

---

## 4. Non-Menu Screens Outside the 3D World (`086`)

| Asset / Lump pattern | `goom` source | Screen / Context | Current | Target | Issue |
|---|---|---|---|---|---|
| `M_PAUSE` | `game.go:345` | Pause banner over gameplay | `goom` | Native metal banner (`PAUSED`) | 086 |
| `WIMAP0..2`, `WIA*`, `WISPLAT`, `WIURH*`, `WIOSH*` (97 `WI*` lumps) | `inter.go:146` | Intermission episode map background & splats | `goom` | Keep map backdrop or panelize stats over it | 086 |
| `WINUM0..9`, `WICOLON`, `WIPCNT`, `WIMINUS` | `inter.go:163,181,205` | Intermission stat numbers & `%` | `goom` | Native `font_big` / HUD digits on metal panel | 086 |
| `WITIME`, `WIPAR`, `WISUCKS`, `WIF`, `WIENTER`, `WIOST*`, `WIKILL*`, `WIITEM*`, `WISCRT*` | `inter.go:154,175,203-214` | Intermission labels (`KILLS`, `ITEMS`, `SECRET`, `TIME`, `PAR`, `FINISHED`, `ENTERING`) | `goom` | Native metal intermission panel using `font_labels` / menu font | 086 |
| `TITLEPIC` | `game.go:323` | Title screen artwork | `keep` | Full-screen `goom` artwork via sextants | 086 |
| `CREDIT` | `game.go:323` | Credits screen artwork | `keep` | Full-screen `goom` artwork via sextants | 086 |
| `HELP1`, `HELP2` | `menu.go:431` | "Read This!" help pages | `goom` | Keep artwork or native readable help panel | 086 |
| Finale flats & pictures (`finale.go`) | `finale.go:203,209` | End-of-episode text backdrop | `keep` | Clean dark/metal plate under RAW `STCFN*` crawl | 086 |
| Automap overlay | `automap.go`, `game.go:332` | Vector automap + level title | `keep` map/HUD artwork; `native` title | Keep crisp vector lines; native level title + HUD bar | 084, 086 |

---

## Maintenance

Update the **Current** column as issues `084`, `085`, and `086` land. Verify lump counts against `doom1.wad` whenever new WADs (e.g. Doom II / Freedoom) are tested.
