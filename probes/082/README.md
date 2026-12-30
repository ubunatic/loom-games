# Issue 082 M1: live scene and face source

Run from the repo root with a local Doom shareware IWAD (not downloaded by the probe):

```sh
bash probes/082/run.sh "$HOME/.local/share/games/doom/doom1.wad"
```

Requires Linux, Python 3, curl, a C compiler, CMake, Ninja, and SDL2 development headers. The script verifies the same Chocolate Doom 3.1.1 source archive as probe 041 and instruments a temporary build only. It drives E1M8 through the existing Loom SDL input queue. A test-only hook arms a damaging floor after the movement sample; the game simulation applies the damage, not the probe. Raw samples are private to the temporary directory and removed at exit. Only numeric evidence is printed.

## Source and layout

At `screenblocks 11`, Chocolate Doom renders a full 320×200 scene with its status bar not drawn. Its status ticker still selects the live face. The probe draws that exact face patch through `V_DrawPatch` on two scratch buffers with different fills, comparing them to recover opacity without relying on a reserved palette index. It checks the patch's actual offset-adjusted bounds against `[144,176) × [168,200)` before drawing. The pre-blit hook records the scene, current engine palette, both face buffers, and player metadata together, and consumes the readiness flag so a wipe cannot republish the previous pair. The probe excludes menu, non-level, demo, paused, network and automap draws.

At 194×67 with one reserved Loom status row, the current sextant fit is 160×50 cells (320×150 subpixels); a centered 140×9 HUD leaves ten game columns on each side. The bottom nine rows sample source rows 164–199. The probe compares both side strips in that source band and compares the face's opaque index data plus mask. Comparing indices prevents the red palette flash from being mistaken for either movement or a new face.

## Observed

Chocolate Doom 3.1.1, SDL dummy/software, E1M8: 125 sampled scene/face pairs. Hashes below are truncated SHA-256 values of the sampled regions.

| Event | Tics | Evidence |
|---|---|---|
| Idle | 17→18 | HP 100, both side hashes unchanged; face `9100ed8e14ef`→`db133aa4b077` |
| Walk | 45→46 | Position changed; left `786524a0f7ac`→`20487d5e44bb`, right `60bea5bdd2b1`→`e0a7068ced11` |
| Floor damage | 128→129 | HP 100→90, damage counter 0→9, both side hashes unchanged; face `db133aa4b077`→`31c68d2ab262` |

This proves the pixel source and space for the layout, not terminal glyph fidelity, an ABI, or a production activation/fallback path. The current SDL preload and pinned goom engine expose a composited frame, not this pair. Forcing fullscreen is only a probe setting: it changes the engine projection and does not preserve the original bar-bearing frame for fallback. Production engine choice, integration and fallback behavior need host review before M2. No engine build, IWAD assets, or capture are checked in.
