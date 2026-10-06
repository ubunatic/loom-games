---
title: "Loom Doom Terminal Input: Mouse Grab, Key Release, and Live Verification"
---

# Loom Doom Terminal Input: Mouse Grab, Key Release, and Live Verification

This study records the 6 October 2026 sprint on issues
[065](../../issues/065-verify-and-document-key-up-handling-across-terminals-kitty-keyboard-protocol-and-fallback.md)
and [066](../../issues/066-smarter-mouse-grab-and-release-in-loom-doom-terminal-mode.md).
Issue 065 is closed. Issue 066 remains in progress pending owner rechecks in Foot, Kitty,
and Alacritty.

## What changed

Terminal mode now treats legacy key input as bounded 75 ms taps because press-only reports
cannot reveal physical release. Kitty event reports provide real press, repeat, and release
events when negotiated. The negotiation parser accepts supported reply flags only.

Mouse mode starts with button-only SGR reports so an eligible click can be consumed to grab
motion reporting. `m` toggles motion tracking, and `Ctrl+G` toggles in both directions. `Esc`
and focus loss release held input; regaining focus does not automatically grab again.

The renderer separates glyph selection from input protocol selection. `Renderer.Mode` selects
half, quad, or sextant rendering. `Renderer.InputMode` selects terminal, capture, or Chocolate
Doom input behavior. A previous click-grab regression came from checking the glyph mode for the
value `terminal`, so terminal tracking setup was skipped even though `m` still worked.

While terminal mouse input is grabbed, Loom Doom pushes the documented OSC 22 `default`
pointer shape and pops it on release, focus loss, or shutdown. This requests the normal pointer shape and
restores the previous terminal shape where supported. It does not hide the desktop pointer; the
documented shape list contains no hidden value. Terminal mouse reports also provide no reliable
pointer-leave event or pointer confinement. Use capture mode when OS-level cursor control is
required.

## Debugging and verification

The first quota run exposed three issues: a test fixture used a Kitty reply that enabled flag 2,
a near-miss flag combination was accepted too broadly, and the Escape timeout leaked an internal
renderer shortcut into gameplay. Fixing the fixture, validating supported Kitty reply values, and
removing the leaked terminal shortcut restored the suite. A later user check in Foot and Kitty
showed click-to-grab still failed, `m` worked, `Ctrl+G` released but did not regrab, and the
pointer remained visible. That check exposed the glyph-mode/input-mode confusion; separate mode
fields and a two-way `Ctrl+G` transition fixed the local path.

Tests passed after the mode fix and after the OSC 22 lifecycle/default-shape changes. `make install`
also passed. The owner has not yet reported a post-fix live check of click-to-grab, the `Ctrl+G`
toggle, or the default pointer shape. Alacritty remains unchecked, and pointer hiding remains an
open terminal-capability question.

## Workflow lessons

- Check the worktree and quota guard before starting a test run. Pre-existing Snake rendering
  edits initially blocked the test gate; after the user approved aligning its assertion, that
  work was committed separately from the Doom sprint.
- Use the live terminal report as an acceptance test. Unit tests missed that renderer glyph mode
  and input mode were being confused.
- Keep issue status changes paired with the generated issue index. `harnez issues start/close`
  updates both; after a direct status edit, `harnez issues lint` detected drift and
  `harnez index` repaired it.
- Close-out `harnez status` surfaced pre-existing drift on closed Snake issues #006/#007.
  It was unrelated to this sprint and remains untouched.
- Run the full quota suite after production changes, then commit the verified diff. Avoid
  treating `make install` as a substitute for tests or live terminal checks.

## Remaining verification

In Foot, Kitty, and Alacritty, confirm that a click grabs motion and consumes its initiating
press; `m` and `Ctrl+G` toggle as expected; focus loss releases held input; and the pointer uses
the requested default shape. Record terminal versions and outcomes in
[TestedTerminals](../TestedTerminals.md).
Keep issue 066 open until those checks are recorded and the cursor-visibility requirement is
resolved or explicitly narrowed.
