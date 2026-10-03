# Docs Index

## Project Docs (loom-games)

| Doc | What it covers |
|---|---|
| [LoomDoom.md](LoomDoom.md) | loom-doom architecture: SHM frame protocol, renderer and scaling, color modes, hotkeys, HUD, IWADs, game-state limits |
| [InputCapture.md](InputCapture.md) | `--mode capture`: SDL3 grab surface, input ring ABI, C helper lifecycle, Wayland/X11 notes |
| [TerminalRepaintProbe.md](TerminalRepaintProbe.md) | Probe 053 repaint strategies, incremental row diffing, animation registry, tuning, and measurement semantics |
| [Roadmap.md](Roadmap.md) | Now / Next / Later / Shipped, linked to `issues/` |
| [design/](design/) | Approved ANSI mockups (`cat` in a 24-bit terminal): loom-doom HUD, Snake screens (v0, v1) |
| [data/](data/) | ANSI reference captures: Doom hotkeys and render HUD, Snake settings |

**`docs/studies/`** — case studies

| File | Topic |
|------|-------|
| [studies/SnakeV0Challenges.md](studies/SnakeV0Challenges.md) | Snake v0 Implementation Challenges & Retrospective |


## Shared Practice Docs (managed by harnez, do not edit here)

AgenticLoop.md, Bash.md, Canary.md, Git.md, Go.md, GoRelease.md, IssueTracking.md, Make.md, ManPages.md,
Markdown.md, Search.md, Spec.md. Fixes to these belong in harnez.

## Related
- Issues: [../issues/README.md](../issues/README.md)
- Specs: `../spec/` (`snake.yaml`, `doom.yaml`, schemas in `spec/schemas/`)
