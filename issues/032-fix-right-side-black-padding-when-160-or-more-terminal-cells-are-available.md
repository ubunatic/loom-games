# 032 — Fix right-side black padding when 160 or more terminal cells are available

**Status**: Closed — Disabled aspect correction via private extra config and retained full native dummy texture captures; make check and make install passed. Live Chocolate Doom baseline had 266 active columns (x=0-265); installed terminal runner and gameplay HUD now span all 320 columns (x=0-319), with original config preserved.
**Priority**: P1 (High)
**Severity**: Normal
**Category**: Bug
**Related**: 023, 025, 027, 028

---

## 1. Problem & Motivation
When running `loom-doom --mode terminal` on a terminal with $\ge 160$ columns, the rendered game frame shows $\approx 20\%$ black padding on the right side ($133$ active columns of HUD/game $+ 27$ columns of black space $= 160$ total columns).

### Root Cause
1. In classic DOS Doom, the engine renders a native $320\times 200$ framebuffer ($1.6:1$ / $16:10$).
2. Chocolate Doom enables `aspect_ratio_correct 1` by default in its configuration (`chocolate-doom.cfg`).
3. When running under `-geometry 320x200` with `SDL_VIDEODRIVER=dummy`, Chocolate Doom's SDL renderer scales the internal frame into a $4:3$ area inside the $320\times 200$ target:
   $$\text{Active Width} = 200 \times \frac{4}{3} = \mathbf{266.6\text{ pixels}} \rightarrow \mathbf{133.3\text{ terminal cells}}$$
   $$\text{Black Padding} = 320 - 266.6 = \mathbf{53.4\text{ pixels}} \rightarrow \mathbf{26.7\text{ terminal cells}}$$
4. Because `loom-doom` already handles terminal character aspect ratio ($1:2$ cell ratio $\rightarrow 160\times 50$ cells), Chocolate Doom's internal pillarbox correction is redundant and causes the right-side padding.

## 2. Technical Specification
- In `internal/doom/runner.go` (and/or via `chocolate-doom.cfg` parameter overrides / SDL texture hook in `loomdoom_shim.c`):
  - When `--mode terminal` (or dummy video driver) is used, ensure Chocolate Doom does not apply internal aspect ratio correction (`aspect_ratio_correct 0` or `-nofullscreen -window` or auto-configuring configuration overrides or capturing the raw $320\times 200$ game buffer before renderer pillarboxing).
  - Also ensure that in `loomdoom_shim.c`, if `SDL_UpdateTexture` or `SDL_RenderPresent` is called, the raw $320\times 200$ frame data is captured across the full $320\times 200$ extent without pillarbox letterboxing.
- Verify that Doom's active HUD and 3D view span all 320 source pixels ($x \in [0, 319]$) $\rightarrow$ mapping to all 160 terminal cells ($x \in [0, 159]$).

## 3. Definition of Done & Goal
/goal Ensure Chocolate Doom renders to the full 320x200 buffer without internal aspect ratio pillarboxing in terminal mode, verified by tests, or stop and report when blocked on user input or a denied permission.
