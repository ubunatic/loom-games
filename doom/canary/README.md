# Loom input-capture canary

This standalone SDL3 program probes a focused desktop window. It is not the production
capture helper and does not select or implement a platform backend. SDL3 is loaded at
runtime, so a matching SDL3 runtime library is required; development headers are not.

Build from the repository root:

```sh
make doom-capture-canary
```

Run it with the platform/display selection made explicit. For example:

```sh
SDL_VIDEODRIVER=wayland make run-doom-capture-canary ARGS=--duration=15
SDL_VIDEODRIVER=x11 make run-doom-capture-canary ARGS=--duration=15
```

On Windows, ensure `SDL3.dll` is beside the canary or on `PATH`; on macOS, provide
`libSDL3.dylib` or `SDL3.framework`. A normal run requests a borderless desktop-fullscreen
window, fills it with opaque blue/cyan (`48,128,255`), and requests whole-window opacity of
0.5, plus SDL relative mouse mode and a window mouse grab after focus is gained. It creates the
window hidden, requests fullscreen with `SDL_SetWindowFullscreen(window, true)`, renders the
fill, then explicitly shows it unless `--hidden` was passed. It redraws after showing because
the hidden-window backbuffer may not survive mapping. If that redraw fails, it hides the window
before teardown. It leaves the
fullscreen display mode unset, requesting SDL's desktop-resolution fullscreen mode rather
than an exclusive resolution change. SDL or the window manager may reject or alter the request.
Fullscreen, renderer, opacity, and show setup failures exit while the window is hidden.
Fullscreen and opacity support varies by backend and compositor; API success does not prove
that fullscreen, tint, or translucency was visibly applied. The operator must visually verify
all three. The `not_hidden` state field only reports that SDL's hidden flag is clear; it does
not establish that the compositor displayed the window.
Relative mode hides the cursor and requests relative pointer input;
the grab confines the pointer to the window. Both are released on focus loss and requested
again on focus gain. Pointer confinement does not prevent OS focus changes or trap Alt+Tab;
the OS may remove focus at any time. A successful API request is not proof that input is
delivered.

`--duration=seconds` (1 through 3600) ends the probe cleanly after a bounded run, useful for
startup/teardown checks but not a substitute for interactive input. `--transparent` requests
per-pixel transparent composition; it is separate from global whole-window opacity and is not
required for the default 0.5 opacity request. `--hidden` requests a hidden window and does not
request relative mode. Flags and API results are diagnostic; the operator must observe and
report actual visibility and opacity. Transparency does not grant focus or global input access.

When the SDL window is focused, input is received there and event/quit/teardown logs appear
in the launching terminal (or its redirected log), not as text in the window. To test the
focused-window Ctrl+C or F10 shortcut, keep focus on the SDL window. To test terminal Ctrl+C,
focus the launching terminal and send Ctrl+C so the process receives SIGINT. Both routes log
a `QUIT reason=...` and end with `TEARDOWN complete`. Ctrl+C and F10 SDL key events are
consumed as quit shortcuts, not logged as ordinary keys.

## Procedure

1. Record the environment fields below before testing. Run Wayland and X11 as separate
   processes and save their output separately. Do not substitute Xvfb, a container, a frame
   capture, or a synthetic SDL event for a live desktop input test.
2. Observe whether a surface is visible and whether it receives focus. Note any OS or
   desktop permission prompt and the exact permission granted or denied. The canary does
   not request global keyboard hooks or bypass OS permission controls.
3. With the shown window focused, physically press and release an ordinary key, then move
   the physical mouse while relative mode is enabled. Confirm the `KEY down` and `KEY up`
   lines and nonzero `MOTION xrel`/`yrel` output. Label these results **physical**.
4. Move focus to another application, verify `FOCUS lost` and mouse-grab/relative-mode
   disable requests, and note whether input stops. Refocus the canary; verify `FOCUS gained`
   and mouse-grab/relative-mode enable requests, then repeat physical key and motion checks.
   Focus can be removed by the OS/compositor; the canary does not block Alt+Tab or guarantee
   persistent focus.
5. With the SDL window focused, press Ctrl+C and separately F10. Verify the expected
   `QUIT reason=focused ... shortcut`, that the shortcut is not printed as an ordinary key,
   and `TEARDOWN complete`. Then focus the terminal and press Ctrl+C; verify
   `QUIT reason=terminal SIGINT` and completed teardown. Close-window and
   `--duration=seconds` exits should also log their quit reason and teardown.
6. Repeat with `--hidden` and, separately, `--transparent`. Record the actual visibility
   and focus behavior; do not infer them from the requested flags.
7. Do not use automated or synthetic input for this procedure. If an independently obtained
   synthetic-input result is recorded, label it **synthetic** and report it separately;
   synthetic input does not establish physical input behavior.

A report must not mark a check passed merely because SDL initialized or the relative-mode
request returned success. Include both the observed event and whether the stimulus was
physical or synthetic. Record failed/unavailable checks explicitly. macOS and Windows
results require native execution on those systems; cross-compilation or Linux containers
are not native evidence.

## Evidence record

Copy and fill this record once per OS/display-backend/surface combination:

```text
Date/time:
Host and OS/version:
SDL runtime/version:
SDL video backend:
Display server/compositor and version (Linux):
Permissions/prompts and decisions:
Surface requested (desktop-fullscreen, opacity, shown/hidden, per-pixel transparent):
Surface observed visible (yes/no; how observed):
Focus obtained (yes/no; how obtained):
Key down/up (physical result; key used):
Key down/up (synthetic result, if tested):
Relative mouse motion (physical result; observed deltas):
Relative mouse motion (synthetic result, if tested):
Focus loss observed and input behavior:
Regrab observed and follow-up input result:
Teardown result (window close or Ctrl+C; process exit):
Failures, errors, limitations, and attached log path:
```

## Linux notes

The environment must have the selected SDL3 video backend and an authorized connection to
the target display. `SDL_VIDEODRIVER=wayland` and `SDL_VIDEODRIVER=x11` make selection
explicit. An X11/XWayland run is not a Wayland run. If initialization fails because the
backend, socket, authorization, or session is unavailable, report the exact error as an
unavailable check, not a pass.

## Current environment evidence

No native Windows or macOS host is available in the current work environment. Their
permissions, focus policy, input, and teardown remain unverified and require owner-run
native canaries. Linux results are recorded in `docs/InputCapture.md` only after actual
runs; this README is the procedure and blank evidence template, not a claim of verified
behavior.
