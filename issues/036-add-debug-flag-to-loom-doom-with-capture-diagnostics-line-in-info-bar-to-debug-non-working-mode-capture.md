# 036 — Add --debug flag to loom-doom with capture diagnostics line in info bar to debug non-working --mode capture

**Status**: Closed — Capture mode works on GNOME Wayland: SDL3 borderless transparent window sized to the screen grabs keys and mouse without a click (default; SDL2 fallback), F12/focus loss release, m regrab, Ctrl+Q/F10 quit, --debug info line with capture diagnostics; user-verified live
**Priority**: P1 (High)
**Severity**: Major
**Category**: Bug
**Related**: 035, 024, 025

---

## 1. Problem & Motivation
`loom-doom --mode capture` (shipped in 035) does not work yet in live use. The cause is not known.
There is no way to see what the capture path is doing at runtime, so it cannot be diagnosed.

## 2. Technical Specification / Findings
- Add a `--debug` flag to `loom-doom` (`cmd/loom-doom/main.go`).
- Add an extra line to the `i` info bar showing capture-mode state, e.g. whether the SDL grab
  surface/helper is running, grab active, focus, relative mouse mode, and input-ring event
  counters (key/mouse events written). Exact fields are up to the implementer; pick what
  actually helps find the failure.
- With `--debug`, the info bar is shown from start (no need to press `i`).
- Uncertain: the root cause of the capture failure. Fixing it is in scope only if the debug
  output makes it obvious; otherwise record findings here and file a follow-up.

## 3. Implementation & Verification Plan
/goal Add `--debug` and the capture diagnostics info-bar line, verify them live with `loom-doom --mode capture --debug`, and record what the line shows about the capture failure, or stop and report when blocked on display access, a user decision, or a denied permission.

- Check current code and recent commits first (035 and `docs/InputCapture.md` describe the capture design).
- Add tests for flag parsing and the info-line rendering.
- Run `make install` and verify live.

## 4. Delivery & Review Log
**M1 delivered (debug flag + capture info line)**: commit `a39a2a0`. `--debug` starts with the info bar on;
capture mode adds `capture: helper … | grab … | focus … | rel … | keys N | mouse N`, read from the helper's
status/counters in the input SHM header (offsets 8–63), plus helper exit/start errors.
Behavior changes: a helper start failure or crash no longer aborts the session; it is shown in the line instead.

Live finding (developer run): `helper running | grab on | focus no | rel yes | keys 0 | mouse 0`.
The hidden grab surface never receives keyboard/pointer focus, so no events reach Doom. This is the likely
root cause of the non-working capture mode; not fixed yet (awaiting user decision).

Review notes / Pre-Work for a follow-up milestone:
- Without `--debug`, a failed helper now degrades silently (info bar off). Consider returning the error, or
  forcing the info bar on, when capture fails and `--debug` is not set.
- Unrelated pre-existing bug: root `version.go` declares `package loom-games` (invalid), so `go vet .` fails;
  introduced by the v0.1.1 release bump `b9c7f73`. The developer worked around it with a temporary overlay.

## 5. M2 — Fix capture focus so input reaches Doom
User confirmed live: `capture: helper running | grab on | focus no | rel yes | keys 0 | mouse 0`; key presses
and mouse moves did nothing. (`version.go` package name is fixed in `e45a65b`; no overlay needed now.)

Pre-Work / Required Refinements:
- When capture fails and `--debug` is not set, don't degrade silently: return the error or force the info bar on.

M2 tasks:
- Find why the hidden grab surface never gets focus (window flags, size/visibility, Wayland vs X11 —
  a hidden/1x1 window usually cannot take keyboard focus on Wayland) and make the surface take focus on start
  (e.g. visible small/borderless window, `SDL_RaiseWindow`, `SDL_SetWindowInputFocus`, keyboard grab).
- Live acceptance: `loom-doom --mode capture --debug` shows `focus yes`, and `keys`/`mouse` counters rise when
  the user presses keys and moves the mouse; Doom reacts. Record the actual display server used.

**M2 delivered (capture surface focus)**: commit `d95f19b` (after loom bump `6bf8b18` unblocked `make check`).
The capture window is now a visible 32x32 borderless always-on-top surface (opacity 0 removed, the
state-only `SDL_WINDOW_INPUT_FOCUS` creation flag dropped), raised, with `SDL_SetWindowInputFocus`
requested; a focus-request failure is written to the ring error. Without `--debug`, start failures abort
with the error and runtime failures force the info bar on. `make test-q1` green.
Review risk: Wayland compositors usually refuse programmatic focus; `SDL_SetWindowInputFocus` may report
"not supported", and the user may have to click the surface once. Awaiting the user's live check.

## 6. M3 — Find out why focus and events are never seen (probe first)
User live check after M2 (GNOME, Wayland): no square visible, but a `doom-capture` entry appears in Alt-Tab.
Status line stays `helper running | grab on | focus no | rel yes | keys 0 | mouse 0`; Doom does not react.

Hypotheses to confirm or reject with evidence, not guesses (see docs/Canary.md):
- H1: the window is never drawn. On Wayland a surface without a committed buffer stays unmapped/invisible
  and cannot take focus. Fix would be filling and presenting the window surface (`SDL_GetWindowSurface`,
  `SDL_FillRect`, `SDL_UpdateWindowSurface`) in a visible color.
- H2: the helper mis-decodes events. It declares SDL constants and the `SDL_Event` layout by hand (dlsym, no
  SDL headers); a wrong event type, window-event ID or offset would hide focus and key events even when the
  window has focus. Check every constant/offset against SDL2 headers.
- H3: SDL picks a backend (x11 via XWayland vs wayland) where grab/relative mode behaves differently.

M3 tasks:
- Add an opt-in trace (e.g. `LOOM_DOOM_CAPTURE_TRACE=<file>`) that logs the SDL video driver in use, window
  flags after create/raise, and every raw event type (and window event ID) the helper receives.
- Fix what the evidence shows (H1 is likely needed regardless), plus a unit/static check for H2 constants.
- Live acceptance (user runs it): a clearly visible capture window; after it is focused (Alt-Tab or click),
  `focus yes` and rising `keys`/`mouse` counters; Doom reacts. The trace file is the fallback evidence.

**M3 delivered (probe + visible surface)**: commit `83c2905`. H1 confirmed in code: the window was created
but no surface was ever presented; it now fills and presents a magenta 32x32 surface. H2 rejected: the
hand-written SDL2 constants, event size and field offsets match upstream SDL2 headers (now pinned by a test
and `_Static_assert`s). H3 open. Opt-in trace: `LOOM_DOOM_CAPTURE_TRACE=<file>` logs the video driver, window
flags, surface presentation and raw events. `make test-q1` green. Awaiting the user's live check with trace.

**M3 live result (user, GNOME Wayland)**: magenta square visible; trace shows `video_driver=wayland` (H3
answered) and SHOWN, EXPOSED, FOCUS_GAINED at start. Status at start `focus yes | keys 0 | mouse 0`; after
clicking the square `keys 6 | mouse 312` and everything works. Remaining gap: before the click the pointer is
not locked (terminal text cursor still shows), and a click on the terminal takes focus away from the surface.
Cause: Wayland pointer lock (`zwp_pointer_constraints`) only engages while the pointer is over the locking
surface, and clients cannot move the pointer, so a 32x32 window needs a click.

## 7. M4 — Canary: semi-transparent capture square
User request: before trying a transparent fullscreen surface, make the magenta 32x32 square semi-transparent
(e.g. 50% alpha) to test whether GNOME Wayland composites per-pixel alpha from the SDL window surface.
- Present an alpha-carrying buffer (ARGB8888 surface with alpha ~0x80), and/or `SDL_SetWindowOpacity` as a
  second attempt; log in the trace which method was used, the surface pixel format, and any SDL error.
- Keep everything else unchanged (size, position, focus/grab behavior).
- Live acceptance (user): the square shows the desktop/terminal through it. Outcome decides the fullscreen step.

**M4 delivered (alpha canary)**: commit `9e40e78`. The square is filled with magenta at alpha 128 via
`SDL_MapRGBA`; the trace logs the surface pixel format and masks. If the format has no alpha channel, or a
surface step fails, the helper falls back to `SDL_SetWindowOpacity(0.5)` and traces the method and any error.
Size, position, focus and grab code unchanged. `make test-q1` green (display vars unset). Awaiting live check.

**M4 live result (user, GNOME Wayland)**: square stays opaque. Trace: surface `SDL_PIXELFORMAT_ARGB8888`
with alpha mask, magenta drawn at alpha 128 and presented, so the opacity fallback did not run. The compositor
ignores the buffer alpha (SDL2's Wayland window surface is treated as opaque). A transparent fullscreen
capture surface is therefore not viable on this path.

## 8. M5 — Canary: fullscreen grab, then shrink to 1x1
User idea: start fullscreen so the pointer is necessarily over the surface and the Wayland pointer lock engages
without a click, then shrink the window to 1x1 px so the terminal is visible again. Later (only if this canary
passes): an `m` TUI toggle that re-runs fullscreen -> lock -> shrink whenever the loom-doom terminal gains focus
(DECSET 1004 focus events or a TUI click), with a helper-side release key and a ~1 s debounce.

This milestone is the canary only:
- Behind an opt-in env var (e.g. `LOOM_DOOM_CAPTURE_SHRINK=1`; default behaviour unchanged): create the helper
  window fullscreen-desktop on the display under the pointer, present the surface, raise/focus, enable relative
  mouse mode; once `SDL_WINDOW_INPUT_FOCUS` and `SDL_WINDOW_MOUSE_FOCUS` are both set (or ENTER + FOCUS_GAINED
  seen; time out after ~2 s and trace it), resize to 1x1 (leave fullscreen first) and re-present.
- Trace with timestamps: each phase (fullscreen, lock-ready or timeout, shrink), window flags after each phase,
  and every event after the shrink, including MOUSEMOTION counts per second, so we see whether relative mouse
  events keep flowing after the shrink and whether LEAVE/FOCUS_LOST arrive.
- Keys must keep flowing regardless; mouse motion after the shrink is the open question.
- Live acceptance (user): with the env var set, no click needed; after the shrink the terminal shows the game,
  Doom reacts to keys and mouse. Outcome decides whether to build the `m` toggle (M6) or keep a larger window.

**M5 delivered (fullscreen-shrink canary)**: commit `2f35468`. With `LOOM_DOOM_CAPTURE_SHRINK=1` the helper
opens fullscreen-desktop, waits up to 2 s for input + mouse focus (flags or FOCUS_GAINED + ENTER), re-enables
relative mouse mode, leaves fullscreen, resizes to 1x1 and re-presents. Timestamped trace: phases, flags,
events, per-second motion counts after the shrink. Native Wayland gives no global pointer position, so the
display falls back to the primary one (traced). Default behaviour unchanged. `make test-q1` green.

**M5 live result (user, GNOME Wayland)**: fullscreen flash then terminal back: yes. Keys reach Doom without a
click: yes. Mouse: no, terminal cursor visible. Trace: focus + ENTER after 12 ms, relative mode on, shrink to
1x1 ok; 50 ms later LEAVE (then a stray ENTER), and 0 mouse motion events per second for the whole run. As
predicted: after the shrink the pointer is no longer over the surface, GNOME moves pointer focus away, and the
pointer lock ends. Keyboard focus survives the shrink. Shrinking is not viable for the mouse on native Wayland.

**M5 X11 retry (user)**: `SDL_VIDEODRIVER=x11` (XWayland) did not help either.

## 9. M6 — Canary: real transparency via SDL3
Why M4 stayed opaque: Fedora 44 ships `sdl2-compat` (SDL2 API on top of SDL3, `libSDL2-2.0.so.0` 2.32.72) and
SDL3 3.4.16. SDL3 only composites alpha for windows created with `SDL_WINDOW_TRANSPARENT`; the SDL2 API has no
such flag and sdl2-compat has no transparency hint (its binary has no "transparen" string). If a transparent
fullscreen surface works, the pointer stays over it, so the lock should persist without shrinking.
- Behind opt-in env `LOOM_DOOM_CAPTURE_SDL3=1` (default path unchanged): dlopen `libSDL3.so.0` directly, create
  a borderless fullscreen window with `SDL_WINDOW_TRANSPARENT`, fill it with a faint tint (e.g. magenta alpha
  ~0x20, so it is visibly see-through, not invisible), present, raise, enable relative mouse mode.
- Brief canary: trace only (video driver, window flags, surface format, SDL errors, per-second key and mouse
  motion counts, LEAVE/FOCUS events). Forwarding input to the ring is not required in this milestone.
- Exit on Escape or after 15 s, so the user cannot get stuck behind a fullscreen window.
- Pin SDL3 constants against upstream SDL3 headers (test or `_Static_assert`) like M3 did for SDL2.
- Live acceptance (user): the terminal is visible through the tint, the cursor is hidden, and the trace shows
  nonzero mouse motion without a click.

**M6 delivered (SDL3 transparency canary)**: commit `042f5a9`. With `LOOM_DOOM_CAPTURE_SDL3=1` the helper
dlopens `libSDL3.so.0`, creates a fullscreen borderless `SDL_WINDOW_TRANSPARENT` window, fills it with magenta at
alpha 0x20 via `SDL_MapSurfaceRGBA`, enables relative mouse mode, traces per-second key and motion counts and
focus/enter/leave events, and exits on Escape or after 15 s. SDL3 constants pinned in tests. `make test-q1` green.

**M6 live result (user)**: `capture surface exited before becoming ready`; trace: `SDL3 symbol error: required
API missing`. Host check against `nm -D /usr/lib64/libSDL3.so.0`: `SDL_SetRelativeMouseMode` does not exist in
SDL3; it is `SDL_SetWindowRelativeMouseMode(SDL_Window *, bool)`. All other loaded names exist.

**M6b Pre-Work / Required Refinements**:
- Use `SDL_SetWindowRelativeMouseMode(win, true)`.
- The symbol error trace must name each missing symbol.
- Add a test that every SDL3 name the helper loads is declared in the upstream SDL3 headers (the M6 test pinned
  constants and layouts but not function names). Same check for the SDL2 path if cheap.

**M6b delivered (SDL3 symbol fix)**: commit `13e7c5e`. Uses `SDL_SetWindowRelativeMouseMode`, traces each missing
symbol by name, and tests SDL3 names against upstream headers. Host check: every SDL name in the embedded helper
exists in the installed library it is meant for (SDL3-only names in libSDL3, the rest in libSDL2).
`make test-q1` green. Awaiting the user's live re-run.

**M6b live result (user, GNOME Wayland)**: transparency works: terminal visible through the faint tint, cursor
hidden. Trace: SDL3 wayland, ARGB8888 alpha 0x20 presented, relative mode active, mouse motion 14/36/9 per
second without a click. Open: window flags right after create show no fullscreen bit (0x40000010; Wayland
fullscreen is asynchronous in SDL3, window requested at 1280x720); FOCUS_LOST + LEAVE 20 ms after start; keys 0;
exit after ~5.5 s via "Escape/quit/signal" (the reason does not say which).
User follow-up: the tint covered only an area at the top right, not the screen (so not fullscreen). The user
pressed Escape to end it; the key landed in the unprinted final partial second, so keys=0 is not conclusive.

## 10. M7 — SDL3 transparent fullscreen as the real capture path
Goal: with `LOOM_DOOM_CAPTURE_SDL3=1` (still opt-in; default path unchanged until the user validates), the SDL3
transparent window covers the whole screen and forwards input to Doom through the existing ring, without a click.
Pre-Work / Required Refinements (from M6b):
- Fullscreen for real: after create, call `SDL_SetWindowFullscreen(win, true)` and `SDL_SyncWindow`, and wait for
  `SDL_EVENT_WINDOW_ENTER_FULLSCREEN` (trace it). Fallback if it does not arrive within ~1 s: size the borderless
  window to `SDL_GetDisplayBounds` of its display (and/or `SDL_MaximizeWindow`); trace which path won and the
  final window size.
- Trace every window event by name (incl. FOCUS_GAINED, ENTER, ENTER/LEAVE_FULLSCREEN, RESIZED) and flush the
  final partial per-second bucket on exit. Exit reasons must be distinct (quit event, signal, release key).
Milestone:
- Forward keys and relative mouse motion and buttons/wheel from SDL3 events into the input ring with the same
  ABI as the SDL2 path (SDL3 layouts differ: pin keyboard/motion/button/wheel event offsets against upstream
  SDL3 headers, like M6). Keep the status header (grab/focus/relative/error bits, key and mouse counters)
  updated so the `--debug` info line works unchanged.
- Drop the canary's 15 s timeout and its Escape exit (Doom needs Escape); keep the SDL2 path's existing release
  and quit semantics.
- Raise the window and request focus after fullscreen; trace whether focus is gained.
- Live acceptance (user): `LOOM_DOOM_CAPTURE_SDL3=1 loom-doom --mode capture --debug` shows a faint tint over the
  whole screen, Doom visible through it, keys and mouse work without a click, info line counters rise.

**M7 delivered (SDL3 capture path)**: commit `c6617c9`. Opt-in SDL3 path requests fullscreen, waits up to 1 s for
ENTER_FULLSCREEN, else sizes to display bounds; traces window events by name; forwards keys, relative motion,
buttons and wheel into the SDL2-ABI ring (SDL3 layouts pinned with `_Static_assert`s); release/quit as in the
SDL2 path (Ctrl+Q, F10). Host check: all SDL names in the embedded helper exist in the installed libraries.
`make test-q1` green. Review note: SDL3 relative motion is float and is rounded per event to int; if slow mouse
movement feels dead, accumulate the fractional remainder (candidate refinement).

**M7 live result (user, GNOME Wayland, HiDPI)**: tint only in a small top-left-ish area (~20% screen width);
the pointer is captured when it reaches ~40% width; keys/mouse work and info counters rise only after hovering
into that area. Trace: ENTER_FULLSCREEN, size 3072x1728; surface presented once at .561, then HIDDEN/SHOWN/
ENTER_FULLSCREEN/RESIZED again at .562 with no re-present, so the visible buffer (and input area) is stale and
smaller than the window. Trace per-second counters stayed 0 while the info line counted input (counter bug in
the SDL3 loop). M7 event names are correct per SDL3 headers (0x20c MOUSE_ENTER, 0x20e FOCUS_GAINED); M6's
labels were off by one. User idea: use the invisible hover area as a deliberate "hidden grab area".

## 11. M8 — Invisible fullscreen grab, release hides, `m` regrabs
User chose option A: the whole screen is one invisible grab surface, so capture starts at once without a click.
Pre-Work / Required Refinements (from M7):
- Re-present the surface on every RESIZED / PIXEL_SIZE_CHANGED / EXPOSED (re-fetch `SDL_GetWindowSurface`, fill,
  update), so the buffer always matches the fullscreen window size (HiDPI: 3072x1728 here). Trace each re-present
  with its size.
- Fix the trace per-second key/motion counters in the SDL3 loop (they stayed 0 while the ring counted input).
- Accumulate the fractional remainder of SDL3 float relative motion so slow mouse movement is not lost.
Milestone (still behind `LOOM_DOOM_CAPTURE_SDL3=1`; default path unchanged):
- Fill with alpha 0 (fully invisible). Keep the faint magenta tint only when `LOOM_DOOM_CAPTURE_TINT=1` (debug aid).
- Release (Ctrl+Q / F10, same as today) hides the window (`SDL_HideWindow`) and turns relative mode off, so other
  apps get clicks again; status shows grab off. The helper keeps running.
- Regrab: pressing `m` in the loom-doom TUI (terminal focused, capture released) asks the helper to show the
  window again, go fullscreen, re-present and re-enable relative mode. Use a small request field in the existing
  SHM header (document the offset next to status/keys/mouse/error, pin it in tests). If `m` already has a meaning
  in the TUI, report it and pick a free key. Mention the key in the `--debug` info line and the help text.
- Auto-regrab on terminal focus (DECSET 1004) is out of scope here (needs loom support); note it in docs as next.
- Live acceptance (user): `LOOM_DOOM_CAPTURE_SDL3=1 loom-doom --mode capture --debug`: nothing visible over the
  screen, keys and mouse work immediately without click or hover; F10 releases (other windows clickable again);
  `m` in the terminal grabs again.

**M8 delivered (invisible fullscreen grab)**: commit `ac4702f`. Re-present on expose/resize, alpha-0 fill by
default (`LOOM_DOOM_CAPTURE_TINT=1` for the tint), trace counter deltas fixed, fractional motion accumulated.
F10/Ctrl+Q hides the SDL3 surface and stops relative mode; `m` in the TUI writes a regrab request into the new
SHM header word at offset 20 (error text moved to 24..63, still inside the 64-byte header). `m` keeps its old
TUI meaning outside the SDL3 capture path. `make test-q1` green.

**M8 live result (user, GNOME Wayland)**: the fullscreen grabber is opaque (alpha 0 presented at 3072x1728 per
trace, so GNOME does not composite transparency for fullscreen-state windows). Ctrl+Q/F10 in the grabber hides it
but leaves the app running; the user expects Ctrl+Q/F10 to quit like `q`/F10 in the terminal do. `m` in the
terminal reopens the (opaque) grabber, so the regrab request works. Note: the M8 ticket text wrongly called
Ctrl+Q/F10 the "release" keys; they are quit keys.

## 12. M9 — Windowed fullscreen, quit keys quit, release on focus loss
- Do not use the fullscreen window state. Create a borderless `SDL_WINDOW_TRANSPARENT` window sized to the
  display bounds (`SDL_GetDisplayBounds`; try `SDL_MaximizeWindow` too if bounds alone leave gaps) — "windowed
  fullscreen". Trace final position/size; keep re-present on resize/expose. Same on regrab.
- Ctrl+Q / F10 in the grabber quit the whole app, same as `q` / F10 in the terminal (clean helper exit and session
  cancel, terminal restored).
- Release: on FOCUS_LOST (Alt-Tab, Super, clicking elsewhere) hide the window and stop relative mode, so the
  invisible surface never blocks other apps; plus an explicit release key F12 in the grabber. `m` in the terminal
  regrabs (unchanged). Update the info line hint and help text (`m` grab, F12 release, Ctrl+Q/F10 quit).
- Trace startup focus events so a spurious early FOCUS_LOST is visible; if one occurs before the first
  FOCUS_GAINED, ignore it.
- Live acceptance (user): nothing visible, keys and mouse work at once; F12 or Alt-Tab releases and other windows
  take clicks; `m` regrabs; Ctrl+Q/F10 quit the app.

**M9 delivered (windowed fullscreen + controls)**: commit `7332ebe`. Borderless transparent window sized to display
bounds, no fullscreen state (also on regrab); FOCUS_LOST and F12 hide the window and stop relative mode; `m`
regrabs; Ctrl+Q/F10 in the grabber quit the session (clean helper exit). Hints, help and docs updated.
`make test-q1` green (one stale M8 assertion updated). Awaiting live check.

**M9 live result (user, GNOME Wayland)**: see-through now; keys and mouse work at once; F12 hides and releases;
`m` regrabs; Ctrl+Q/F10 quit grabber and app. One defect: a visible magenta tint although the trace says
`tint=off alpha=0x00`. Cause (host): the SDL3 fill uses RGB 255,32,160 with alpha 0
(`loomdoom_capture.c:416`); Wayland buffers are premultiplied alpha, so non-zero RGB with alpha 0 is drawn
additively as a magenta glow.

**M9b Pre-Work / Required Refinements**: fill with RGB 0,0,0 when alpha is 0; for `LOOM_DOOM_CAPTURE_TINT=1`
premultiply the color (RGB * alpha / 255). Add a test pinning that the untinted fill is all zero.

**M9b delivered (premultiplied fill)**: commit `bda9773`. Untinted fill is pixel value 0; tint uses premultiplied
RGB (alpha 0x20 gives 32,4,20). Test pins both. `make test-q1` green. Awaiting the user's live check.

**M9b live result (user)**: tint gone; keys and mouse work. User: "it looks just as I wanted it".
User decision: make the SDL3 path the default for `--mode capture` (SDL2 path as fallback when libSDL3 is missing,
drop the `LOOM_DOOM_CAPTURE_SDL3=1` switch).

## 13. M10 — SDL3 path as default
- `--mode capture` uses the SDL3 windowed-fullscreen path when `libSDL3.so.0` loads; otherwise the existing SDL2
  path (trace and `--debug` info line say which one). Remove the `LOOM_DOOM_CAPTURE_SDL3` switch (code, docs,
  help, tests). Keep `LOOM_DOOM_CAPTURE_TINT` and `LOOM_DOOM_CAPTURE_TRACE`.
- Retire the canary-only code that is no longer reachable or needed: the M5 shrink path
  (`LOOM_DOOM_CAPTURE_SHRINK`), and the M4 opacity fallback if the SDL2 path does not need it. Keep the SDL2
  path working as the fallback.
- Docs (`docs/InputCapture.md`, `docs/LoomDoom.md`): describe the final design and controls (`m` grab, F12 /
  focus loss release, Ctrl+Q / F10 quit) and the Wayland findings (fullscreen state is opaque, premultiplied alpha,
  pointer lock needs the pointer over the surface).
- Live acceptance (user): `loom-doom --mode capture --debug` without env vars behaves like the M9b run.

**M10b Pre-Work / Required Refinements (user note)**: without `--debug`, the `i` info bar must not show the
`capture: ...` line (and must not reserve a row for it). With `--debug` unchanged (line shown, info bar open at
start). Add a render test for both cases.

**M10 delivered (SDL3 default)**: commit `781d55e`. SDL3 path when `libSDL3.so.0` loads, SDL2 fallback otherwise;
`LOOM_DOOM_CAPTURE_SDL3`, the M5 shrink path and the M4 opacity fallback removed (a test checks they stay gone);
`m` checks the live backend before requesting a regrab; docs describe the final design.
**M10b delivered (capture line only with --debug)**: commit `e7dffe8`, with a render test for both cases.
`make test-q1` green (one stale help-text assertion fixed on the authorized rerun).

**M10c Pre-Work (host review)**: `infoVisible()` (`render.go:507`) still opens the info bar on a capture failure
without `--debug`, but M10b hides the capture line there, so the bar opens with no reason shown. Without
`--debug`, a failed capture should show its error line (errors are not debug output); healthy diagnostics stay
debug-only. Extend the render test.

**M10c delivered (capture errors without --debug)**: commit `f0f8c56`. The capture line shows with `--debug`, or
without it only when capture failed; render test extended. `make test-q1` green. Awaiting the final live check.

**Final live check (user)**: lgtm, both with `--debug` (SDL3 default, invisible grab, F12/Alt-Tab release, `m`
regrab, Ctrl+Q/F10 quit) and without (`i` bar has no capture line).
