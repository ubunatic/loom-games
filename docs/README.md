<!-- managed by harnez index: only the studies table is generated; evergreen documentation and other tables are hand-written -->
# Docs Index

## Project Docs (loom-games)

| Doc | What it covers |
|---|---|
| [LoomDoom.md](LoomDoom.md) | loom-doom architecture: SHM frame lifecycle and protocol, renderer and scaling, color modes, hotkeys, HUD, IWADs, game-state limits |
| [ContainerInstall.md](ContainerInstall.md) | Published `go install` image, Loom Doom IWAD download, runtime requirements, live-frame check, and Podman cleanup |
| [InputCapture.md](InputCapture.md) | `--mode capture`: SDL3 grab surface, input ring ABI, C helper lifecycle, Wayland/X11 notes |
| [TerminalFpsDesign.md](TerminalFpsDesign.md) | Design for terminal-rendered FPS games: two-surface input model, grab bindings, pitfalls, checklist |
| [TestedTerminals.md](TestedTerminals.md) | Doom terminal compatibility reported by the owner, incl. which terminals deliver real key-up |
| [Roadmap.md](Roadmap.md) | Now / Next / Later / Shipped, linked to `issues/` |
| [design/](design/) | Approved ANSI mockups (`cat` in a 24-bit terminal): loom-doom HUD, Snake screens (v0, v1) |
| [data/](data/) | ANSI reference captures: Doom hotkeys and render HUD, Snake settings |

**`docs/studies/`** — case studies

<!-- harnez:begin docs-studies-index -->
| File | Topic |
|------|-------|
| [studies/2026-10-04-terminal-doom-story.md](studies/2026-10-04-terminal-doom-story.md) | From a Snake prototype to Doom in the terminal |
| [studies/2026-10-05-pi-doom-research.md](studies/2026-10-05-pi-doom-research.md) | Pi Doom: a WebAssembly game inside a terminal agent |
| [studies/2026-10-06-container-and-native-capture-research.md](studies/2026-10-06-container-and-native-capture-research.md) | Container Installation and Native Input Capture Research |
| [studies/2026-10-06-release-recovery.md](studies/2026-10-06-release-recovery.md) | Loom Games v0.1.5 Release Recovery |
| [studies/2026-10-06-terminal-input-sprint.md](studies/2026-10-06-terminal-input-sprint.md) | Loom Doom Terminal Input: Mouse Grab, Key Release, and Live Verification |
| [studies/2026-10-10-two-agent-lean-sprint-069-input-capture-canary.md](studies/2026-10-10-two-agent-lean-sprint-069-input-capture-canary.md) | Issue 069 Lean Sprint: SDL Input-Capture Canary |
| [studies/2026-12-27-loom-doom-one-line-install-story.md](studies/2026-12-27-loom-doom-one-line-install-story.md) | Loom Doom: from a patched system game to a one-line install |
| [studies/SnakeV0Challenges.md](studies/SnakeV0Challenges.md) | Snake v0 Implementation Challenges & Retrospective |
| [studies/google-jules-performance-story.md](studies/google-jules-performance-story.md) | Google Jules performance work across Cati and Loom Games |
<!-- harnez:end docs-studies-index -->



## Shared Practice Docs (managed by harnez, do not edit here)

AgenticLoop.md, Bash.md, Canary.md, Git.md, Go.md, GoRelease.md, IssueTracking.md, Make.md, ManPages.md,
Markdown.md, Search.md, Spec.md. Fixes to these belong in harnez.

## Related
- Issues: [../issues/README.md](../issues/README.md)
- Specs: `../spec/` (`snake.yaml`, `doom.yaml`, schemas in `spec/schemas/`)
