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
`libSDL3.dylib` or `SDL3.framework`. A normal run requests a borderless shown window and
relative mouse mode. `--duration=seconds` (1 through 3600) ends the probe cleanly after a
bounded run, which is useful for build and teardown checks; it is not a substitute for the
interactive input procedure. `--transparent` tests a transparent shown window; `--hidden` tests a hidden window and
intentionally does not request relative mode. Surface flags and focus
state are printed, but compositor/OS visibility must also be observed and recorded by the
operator. Transparency is not proof that a window is invisible, focused, or allowed to
receive global input.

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
4. Move focus to another application, verify `FOCUS lost`, and note whether input stops.
   Refocus the canary; verify `FOCUS gained` and `RELATIVE_MODE regrab-requested`, then
   repeat physical key and motion checks.
5. Close the window, press Ctrl+C, or use `--duration=seconds`. Verify `TEARDOWN complete`
   and that the process exits.
6. Repeat with `--hidden` and, separately, `--transparent`. Record the actual visibility
   and focus behavior; do not infer them from the requested flags.
7. If synthetic input is used (for example, an OS automation tool), report it separately
   from physical input. Synthetic input alone does not establish physical input behavior.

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
Surface requested (shown/hidden/transparent):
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
