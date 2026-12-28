# 073 — goom engine finds no IWAD where loom-doom lists one (without --wad)

**Status**: Closed — searches doom2/doom/doom1 (lower then upper) then freedoom1/freedoom2 in loom-doom dirs, falls back to engine search (data/cwd/Chocolate Doom), names loom-doom setup when goom finds none, and keeps engine -h working
**Priority**: P2 (Medium)
**Severity**: Major
**Category**: Bug
**Related**: [047](047-support-the-doom-shareware-iwad-doom1-wad-fetch-verify-select.md), [LoomDoom](../docs/LoomDoom.md) §7

---

## 1. Problem & Motivation
Without `--wad`, the default goom engine searches other places than `loom-doom` does. `wad list`
and `setup` report a WAD as installed, then the game fails with `no IWAD found, use -iwad`
(`-iwad` is not a `loom-doom` flag).

## 2. Technical Specification / Findings
- `loom-doom` (`internal/doom/iwad.go`): `$DOOMWADDIR`, `~/.local/share/games/doom`,
  `/usr/share/games/doom`, `/usr/share/doom`; `doom1.wad`, `freedoom1.wad`, `freedoom2.wad`.
- goom (`engine/engine.go` `findIWAD`, at 5d4da19): `~/.local/share/games/doom`,
  `/usr/share/games/doom`, `data`, `.`; only `doom2.wad`, `doom.wad`, `doom1.wad` (and upper case).
- `Runner` passes `-iwad` only when `--wad` is set.

Reproduced at 68ca0cd (`x.wad` is the shareware IWAD):

1. Only `$DOOMWADDIR/doom1.wad`: `wad list` shows it, `loom-doom engine -nosound` exits 1.
2. Only `~/.local/share/games/doom/freedoom1.wad` (a link to `x.wad`): `setup --dry-run` prints
   `wad: found freedoom1` and downloads nothing; the engine exits 1.

Workaround: `loom-doom --wad <path>`. Whether goom plays Freedoom is untested.

## 3. Implementation & Verification Plan
Resolve the IWAD in `loom-doom` for both engines and always pass `-iwad`; fail with a message
naming `loom-doom setup` when none is found. Test both cases above with a temporary HOME.
