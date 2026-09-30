# Roadmap

## Product Value Axis

**Loom Games** is a showcase collection of fast, playable terminal games built using the `loom` TUI library and high-performance terminal rendering tools (such as `cati`). The project demonstrates that modern terminals can host both classic 2D arcade experiences (Snake) and high-framerate 3D gaming (DOOM) with responsive controls, sub-pixel glyph rendering (Braille, half-block, sextants), and zero-friction desktop/headless workflows.

---

## Now

Immediate focus on launching the **Loom Doom** real-time pipeline and closing active Snake navigation polish.

- **Add SDL2 shared memory frame capture shim for Chocolate Doom** ([018](../issues/018-add-sdl2-shared-memory-frame-capture-shim-for-chocolate-doom.md))
  - *Theme*: Loom Doom
  - *Dependencies*: None
  - *Value*: Unlocks zero-lag, pixel-perfect 320x200 framebuffer extraction from stock Chocolate Doom via `libloomdoom.so` without modifying upstream engine code.
- **Add loom-doom Cobra CLI and terminal frame renderer** ([019](../issues/019-add-loom-doom-cobra-cli-and-terminal-frame-renderer.md))
  - *Theme*: Loom Doom
  - *Dependencies*: 018
  - *Value*: Delivers the `cmd/loom-doom` entrypoint, managing the engine lifecycle and streaming live 35 FPS half-block/sextant frames to the terminal via `cati` / Loom.
- **Use current Loom features and arrow key title navigation in Snake** ([016](../issues/016-use-current-loom-features-and-arrow-key-title-navigation-in-snake.md))
  - *Theme*: Snake Modernization
  - *Dependencies*: None
  - *Value*: Polishes Snake's title UI and menus with standard arrow/key navigation matching modern Loom patterns.
- **Check snake entities against effective gameplay bounds** ([011](../issues/011-check-snake-entities-against-effective-gameplay-bounds.md))
  - *Theme*: Snake Core
  - *Dependencies*: None
  - *Value*: Guarantees entity placement stays strictly within active playable bounds across dynamic terminal resizes.

---

## Next

Expanding control flexibility for Loom Doom and deepening Snake gameplay UI.

- **Implement choco, terminal, and hybrid input modes in loom-doom** ([020](../issues/020-implement-choco-terminal-and-hybrid-input-modes-in-loom-doom.md))
  - *Theme*: Loom Doom
  - *Dependencies*: 018, 019
  - *Value*: Gives players full control flexibility: desktop focus mode for raw keyup/keydown responsiveness, pure headless terminal mode (with Kitty keyboard protocol and mouse tracking) for SSH/desktop-free play, and hybrid mode.
- **Add a right-side Snake game information panel** ([013](../issues/013-add-a-right-side-snake-game-information-panel.md))
  - *Theme*: Snake UI
  - *Dependencies*: 016
  - *Value*: Improves in-game layout by showing live stats, difficulty, controls, and high scores alongside the active arena.
- **Detect held and repeated keyboard input in Snake** ([014](../issues/014-detect-held-and-repeated-keyboard-input-in-snake.md))
  - *Theme*: Snake Controls
  - *Dependencies*: 016
  - *Value*: Enhances turn responsiveness during fast continuous key presses.

---

## Later

Experimental rendering modes and expanded game titles.

- **Explore sextant snake rendering mode** ([010](../issues/010-explore-sextant-snake-rendering-mode.md))
  - *Theme*: Experimental Rendering
  - *Value*: Tests 2x3 sextant character block resolution in Snake for higher grid density.
- **Add a Super Easy Snake mode with wall auto-turning** ([015](../issues/015-add-a-super-easy-snake-mode-with-wall-auto-turning.md))
  - *Theme*: Accessibility
  - *Value*: Introduces casual/forgiving mode for beginners or test bots.
- **Unified Loom Games Launcher**: Global multi-game selector CLI to launch Snake, Doom, and future titles.
- **Automated IWAD / Asset Downloader**: Streamlined in-CLI asset fetching and integrity verification for additional Doom WADs.

---

## Shipped

- **Snake v0 Implementation** ([001](../issues/001-implement-snake-game.md), [002](../issues/002-setup-go-module-and-loom-tui-foundation.md), [003](../issues/003-implement-snake-core-engine-and-unit-tests.md), [004](../issues/004-build-snake-tui-views-matching-v0-mockups.md), [005](../issues/005-integrate-game-loop-input-handling-and-end-to-end-playability.md)) — Core engine, ANSI mockups, game loop, and initial playability.
- **Movement & Spawn Corrections** ([006](../issues/006-snake-food-spawning-can-stop-at-higher-scores.md), [007](../issues/007-snake-v0-movement-speed-differs-by-direction.md)) — Fixed directional timing anomalies and high-score food spawning.
- **Advanced Render Modes** ([008](../issues/008-use-connected-two-dot-braille-snake-rendering.md), [009](../issues/009-add-half-block-snake-rendering-mode.md)) — Added 2-dot Braille grid and Unicode half-block rendering modes.
- **Arena Geometry Alignment** ([012](../issues/012-investigate-unexpected-game-over-at-invisible-walls.md)) — Corrected invisible wall collisions and aligned view boundaries.
- **FPS Meter & Persistent Settings** ([017](../issues/017-add-snake-fps-meter-and-persistent-difficulty-settings.md)) — Real-time FPS measurement and spec-driven difficulty persistence in user config.
