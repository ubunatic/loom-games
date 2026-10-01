# 039 — Add a screenshot key to loom-doom that saves the TUI as an .ansi file

**Status**: Open
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Feature
**Related**: 037 (HUD overlay, F12 toggle, Ctrl+G release), 038 (see-through HUD background)

---

/goal A key in loom-doom saves the current rendered TUI screen (frame, HUD and info bar as shown) as an `.ansi`
file that `cat` reproduces in a 24-bit terminal; the key works both from the terminal and while grabbed (like
F12 for the HUD in 037); with tests and a user live check; or stop and report when blocked on a user decision.

## 1. Problem & Motivation
The user wants screenshots of the TUI as `.ansi` files (user request: "add a HUD/grab key to make screenshots of
the TUI as .ansi files"). Uses: compare the live HUD with the mockup `docs/design/loom-doom-hud.ansi`, attach
exact screens to tickets (e.g. 038), and keep design references that stay text, unlike PNG screenshots.

## 2. Technical Specification / Findings
- The renderer already builds each frame as a list of ANSI rows (`frameRows` in `internal/doom/render.go`,
  including the HUD from 037); a screenshot writes those rows as shown, with a trailing reset per line.
- In capture mode the helper must consume the key and signal Go through the SHM header, the same way 037 signals
  the F12 HUD toggle (counter in the status word); in the terminal the key is parsed in the input path and never
  sent to Doom.
- Show a short confirmation with the file path (e.g. in the HUD or info bar for a few seconds).

Open points (user decision, ask before implementing):
1. Which key. Taken: m, i, q, r, s, f, c, v, F10, F12 (HUD), Ctrl+G (release), Ctrl+Q (quit). Doom uses F1-F11
   and Pause. Candidates: Ctrl+P, Ctrl+S, or Print Screen in the grabber (the desktop may take Print Screen
   before the terminal sees it).
2. Where to save. Candidates: current directory, or `$XDG_PICTURES_DIR/loom-doom/` with a timestamped name
   such as `loom-doom-20261001-153000.ansi`; maybe a `--screenshot-dir` flag.

## 3. Implementation & Verification Plan
- Tests: the written file equals the rendered rows for a fixed frame (with and without HUD); file naming; the
  key is not forwarded to Doom (terminal and helper paths); the SHM signal is pinned like 037's.
- User live check: press the key in and out of grab, `cat` the file, compare with the screen.
