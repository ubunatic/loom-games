---
title: "Loom Doom: from a patched system game to a one-line install"
kind: story
---

# Loom Doom: from a patched system game to a one-line install

**Project:** loom-games, with changes in goom, sitegen and ubunatic.com
**Period:** 2026-12-27 (commits 15:22 to 17:56, install verified 18:02 CET)
**Previous story:** [From a Snake prototype to Doom in the terminal](2026-10-04-terminal-doom-story.md), covering through 2026-10-04. This story covers one day; the releases v0.1.4 to v0.1.6 and the input sprints in between are in the [input sprint](2026-10-06-terminal-input-sprint.md), [release recovery](2026-10-06-release-recovery.md) and [canary sprint](2026-10-10-two-agent-lean-sprint-069-input-capture-canary.md) studies.
**Writer:** Claude (Sonnet 5.6).
**Second-vendor review:** `codex:sol:med` (GPT-6.2 Sol). Five findings applied: how the install test works, limits of the latest-tag fix, the goom commit range and paths, the licence wording, and the scope of 071. It could not independently verify the diff line totals, release assets or test runs.

## 1. Executive Summary

At the start of the day, `loom-doom` ran a system Chocolate Doom through a C shim. By the end it builds the pure Go `goom` engine into the program, and `go install ubunatic.com/loom-games/cmd/loom-doom@latest && loom-doom setup` works, checked by installing the published module with an empty module cache and running `setup --yes` and a headless engine run as root in clean Arch and Ubuntu 24.04 containers. Two releases shipped, v0.2.0 and v0.2.1. The first did not install reliably, and fixing that took a change of where Go fetches the source.

| Delivery | Evidence |
|---|---|
| goom engine, WASD keys, TUI stats bar, dependency setup | `1b4df92`, `74f1730` |
| goom: offscreen host mode, module rename, headless Go backend | goom branch `offscreen-engine`, `fa09373^..5d4da19` |
| Container install test | `cc812e1` |
| New release signing key; v0.2.0 and v0.2.1 | `55d36c9`, `17a58a3`, `89e86a6` |
| One-line install, README, shorter help | `b32eed6` |
| Public GitHub mirror for Go | `4bd65d4`, sitegen `855a2e2`, ubunatic.com `49525b6` |
| `make install-release` | `446b618`, `a4554a8` |

No ticket was closed. Three were opened: [070](../../issues/070-add-a-license-and-check-the-goom-licence-before-further-binary-releases.md), [071](../../issues/071-make-the-release-attach-the-archive-push-the-mirror-and-verify-the-published-install.md), [072](../../issues/072-test-the-remaining-install-paths-archive-without-go-and-setup-with-sudo-prompts.md). The day's work was driven by the owner's live requests, not by tickets.

## 2. What Worked Well

- **One make target per engine variant.** `run-doom-<variant>` let the owner try what worked, and report exactly what did not: Esc, arrows, Space and F10 worked, WASD did not.
- **Owner play tests.** The missing WASD mapping and the persisted volume setting came from real play.
- **Clean-container install test.** With `VERSION` set it downloads the published module on the host, then checks setup and the engine on two distributions. It was run for both release tags.
- **Keeping the vanity import path.** Only the `go-import` target changed, so users' install commands stayed the same.

## 3. Honest Post-Mortem

| What went wrong | How it was caught | What fixed it | Open risk |
|---|---|---|---|
| v0.2.0 was released before its published install had been run; installs failed with 504, then 404 and 429 | The owner pasted the failing `make test-install` output | GitHub mirror, since Codeberg blocks Google's addresses | Other vanity modules that point to Codeberg may hit the same block (not checked) |
| Even after the mirror, the checksum lookup for v0.2.1 kept failing for about 30 minutes | Repeated lookup | Time; `install-release` skips verification only on a 404 from the checksum server | An unverified install is possible in that window |
| The release omitted the archive, twice | Checking release assets | Uploaded by hand | 071 |
| The agent said `make install-release` installs the latest tag; the module proxy still returned v0.2.0 | The owner: it should use the latest | `GONOPROXY` for this module (`a4554a8`) | A plain `go install …@latest` can still get an older version from the proxy; `install-release` installs unverified while the checksum server answers 404 |
| Making goom the default made older tests hang recursively | Test run | Tests pin `--engine=chocolate`; a `TestMain` guard | none known |
| Shortening the help broke a test that expected removed phrases | Test run | Test updated | none known |
| The first new signing key had a type the release tool rejected | harnez key check | Regenerated as Ed25519 and the unpushed commit amended | Key has no password and no known backup |
| The website deploy needed a `reuse` tool and an SSH alias that this machine lacked | `make sync` failed | Scripts run directly, then `reuse` installed by the owner and the alias removed | none known |

Unverified at the end of the day: the README's archive-only steps, the sudo and confirmation prompts in `setup`, and a desktop play test of the released build by the agent.

## 4. Quality & Invariants Audit

| Invariant | Assessment |
|---|---|
| Architecture and module separation | goom is now an importable module with a host interface; loom-doom depends on a pseudo-version of a fork branch that is not merged into the fork's default branch. The Chocolate Doom path remains as an option. |
| Idempotency | The container test runs `setup` twice and checks that the second run has no packages to install. Only the package step is checked. |
| Backward compatibility | The default engine changed. The old engine stays selectable. The install command and import path did not change. |
| Test coverage and verification | `make check` and `make test-q1` passed before commits; container install passed for both tags, with checksum verification for v0.2.1. Test lines: +224, -8. |

## 5. Efficiency & Velocity

loom-games, `1b4df92~1..a4554a8`: 10 commits, of which 2 are version bumps. 27 files, 1112 insertions and 63 deletions outside `issues/`. By path: about 794 code lines added (53 removed), 224 test lines, 77 Markdown lines and 17 module or workspace lines. The other repositories add 3 goom commits (86 files, mostly a module rename and a new backend), 1 sitegen commit and 2 ubunatic.com commits.

**Verdict: improved for delivery, unchanged for release verification.** A user can now install without a system Doom package or a C build of the shim. The release itself still needed manual repair.

**Agentic flow.** The previous story praised checks at the real boundary. That held for gameplay and failed for publishing: the module proxy and checksum server were the boundary, and they were tested only after the release. The owner corrected the outcome at least twice (the failing install, the meaning of latest). The session also lost time to long commands that had to be moved to background tasks.

## 6. Key Learnings

1. A release is done when the published command works on a clean machine, not when the tag is pushed.
2. The module proxy and checksum server can lag or be refused by the code host, and local builds do not show it. Ticket 071 proposes a check of the published install in `make release`.
3. A source mirror is part of the release: forgetting to push it would leave Go on the old version. `make release` now pushes it.

## 7. File & Diff Summary

- `cmd/loom-doom/`: goom engine selection, `setup`, shorter help.
- goom fork, `cmd/goom-loom/` and `engine/`: offscreen engine.
- `scripts/`, `Makefile`: dependency install, container install test, `install-release`, mirror push.
- `README.md`, `docs/LoomDoom.md`: install instructions.
- `keys/`, `version.yaml`: signing key and version bumps.
