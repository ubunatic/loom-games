# Roadmap

## Product Value Axis

**Loom Games** is a showcase collection of fast, playable terminal games built using the `loom` TUI library and high-performance terminal rendering tools (such as `cati`). The project demonstrates that modern terminals can host both classic 2D arcade experiences (Snake) and high-framerate 3D gaming (DOOM) with responsive controls, sub-pixel glyph rendering (Braille, half-block, sextants), and zero-friction desktop/headless workflows.

---

## Now

Immediate focus on closing active Snake modernization and gameplay polish.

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

Expanding Snake UI depth and controls.

- **Add a right-side Snake game information panel** ([013](../issues/013-add-a-right-side-snake-game-information-panel.md))
  - *Theme*: Snake UI
  - *Dependencies*: 016
  - *Value*: Improves in-game layout by showing live stats, difficulty, controls, and high scores alongside the active arena.
- **Detect held and repeated keyboard input in Snake** ([014](../issues/014-detect-held-and-repeated-keyboard-input-in-snake.md))
  - *Theme*: Snake Controls
  - *Dependencies*: 016
  - *Value*: Enhances turn responsiveness during fast continuous key presses.

---

## Next: Doom Game Hooks

Doom game hooks and UI takeover (user roadmap 2026-10-01).

- **Phase 1: hook into the game** ([041](../issues/041-probe-two-ways-to-read-doom-game-state-own-build-with-a-hook-vs-reading-the-frame.md), [042](../issues/042-detect-doom-game-state-active-ui-parts-and-their-values-and-show-them-on-an-extended-hud-page.md))
  - *Theme*: Doom Game Hooks
  - *Dependencies*: 041 picks the approach (own build with a hook vs frame recognition) for 042
  - *Value*: loom-doom knows game state, active UI parts and their values each frame and shows them on the grab HUD.
- **Phase 2: strangler takeover of the status bar** ([043](../issues/043-add-a-game-neutral-spec-format-for-replacing-game-ui-parts-with-tui-elements.md), [044](../issues/044-replace-the-doom-ammo-table-with-a-native-tui-element.md), [045](../issues/045-replace-the-doom-owned-weapons-panel-with-a-native-tui-element.md), [046](../issues/046-replace-the-doom-big-ammo-health-and-armor-numbers-with-native-tui-elements.md))
  - *Theme*: Doom UI Takeover
  - *Dependencies*: 042; 043 before 044-046
  - *Value*: Doom's UI parts become native TUI elements, each configured in `spec/` (hook, geometry, presentation), game-neutral enough to move into loom/grab for other games.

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

---

## Shipped

- **Loom Doom Capture, HUD & IWADs** ([035](../issues/035-add-hardware-input-capture-mode-loom-doom-mode-capture-for-fine-grained-mouse-and-raw-key-events.md), [036](../issues/036-add-debug-flag-to-loom-doom-with-capture-diagnostics-line-in-info-bar-to-debug-non-working-mode-capture.md), [037](../issues/037-add-grabber-hud-overlay-to-loom-doom-toggled-with-f12-release-moves-to-ctrl-g.md), [038](../issues/038-make-the-loom-doom-hud-background-see-through.md), [047](../issues/047-support-the-doom-shareware-iwad-doom1-wad-fetch-verify-select.md)) — SDL3 transparent grab surface for raw mouse/keys on GNOME Wayland, F12 MangoHud-style HUD with see-through, spec-tuned background, and spec-driven IWAD selection with verified `wad fetch` (doom1 shareware).
- **Loom Doom Real-Time Pipeline & Controls** ([018](../issues/018-add-sdl2-shared-memory-frame-capture-shim-for-chocolate-doom.md), [019](../issues/019-add-loom-doom-cobra-cli-and-terminal-frame-renderer.md), [020](../issues/020-implement-choco-terminal-and-hybrid-input-modes-in-loom-doom.md), [021](../issues/021-add-shell-completion-and-flag-completion-functions-to-loom-doom.md), [022](../issues/022-add-live-interactive-hotkeys-in-loom-doom-m-mode-switch-i-render-info-q-quit.md), [023](../issues/023-tune-loom-doom-scaling-grid-with-safe-multiples-and-mode-dependent-downscaling.md), [024](../issues/024-expose-window-and-source-render-metrics-in-info-overlay-and-ensure-clean-native-320x200-capture-path.md), [025](../issues/025-add-rich-status-bar-with-live-telemetry-and-interactive-render-controls-r-s-f-f10-m.md), [026](../issues/026-add-monochrome-dithered-and-grayscale-color-modes-with-c-cycle-hotkey.md), [027](../issues/027-force-320x200-resolution-for-chocolate-doom-backend-in-terminal-mode.md), [028](../issues/028-tune-safe-mode-grid-geometry-160-horizontal-cells-maps-to-50-vertical-cells-for-visual-aspect-ratio.md), [029](../issues/029-force-enable-doom-mouse-forward-and-backward-movement-in-terminal-mode.md), [030](../issues/030-boost-mouse-look-sensitivity-in-terminal-mode-based-on-grid-resolution.md), [031](../issues/031-resolve-scale-hotkey-wasd-conflict-and-unify-scaling-modes-toggle-chain.md), [032](../issues/032-fix-right-side-black-padding-when-160-or-more-terminal-cells-are-available.md), [033](../issues/033-set-sextant-renderer-and-scaled-viewport-as-default-in-loom-doom.md), [034](../issues/034-embed-libloomdoom-so-and-required-assets-in-binary-for-standalone-execution-outside-repo.md)) — Complete terminal Doom player with zero-latency SDL2 SHM interception, embedded `libloomdoom.so` for standalone out-of-tree execution, ANSI half/quad/six renderers defaulting to high-density sextant (`six`) and proportional `scaled` viewport, safe 80x25 / 160x50 / 320x100 multiple grid snapping, full-width 320-pixel un-pillarboxed frame capture, unified `v` view/scaling toggle cycle (`scaled` $\rightarrow$ `fullwidth` $\rightarrow$ `safe`), collision-free WASD navigation, grid-scaled mouse look sensitivity, forced vertical mouse walking (`novert 0`), centered letterboxing, interactive hotkeys (`r`, `v`, `m`, `c`, `i`, `F10`), live telemetry status bar, grayscale/dithered monochrome palettes, and full terminal/hybrid input translation into SDL events.
- **Snake v0 Implementation** ([001](../issues/001-implement-snake-game.md), [002](../issues/002-setup-go-module-and-loom-tui-foundation.md), [003](../issues/003-implement-snake-core-engine-and-unit-tests.md), [004](../issues/004-build-snake-tui-views-matching-v0-mockups.md), [005](../issues/005-integrate-game-loop-input-handling-and-end-to-end-playability.md)) — Core engine, ANSI mockups, game loop, and initial playability.
- **Movement & Spawn Corrections** ([006](../issues/006-snake-food-spawning-can-stop-at-higher-scores.md), [007](../issues/007-snake-v0-movement-speed-differs-by-direction.md)) — Fixed directional timing anomalies and high-score food spawning.
- **Advanced Render Modes** ([008](../issues/008-use-connected-two-dot-braille-snake-rendering.md), [009](../issues/009-add-half-block-snake-rendering-mode.md)) — Added 2-dot Braille grid and Unicode half-block rendering modes.
- **Arena Geometry Alignment** ([012](../issues/012-investigate-unexpected-game-over-at-invisible-walls.md)) — Corrected invisible wall collisions and aligned view boundaries.
- **FPS Meter & Persistent Settings** ([017](../issues/017-add-snake-fps-meter-and-persistent-difficulty-settings.md)) — Real-time FPS measurement and spec-driven difficulty persistence in user config.
