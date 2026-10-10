# Issue 069 Lean Sprint: SDL Input-Capture Canary

## Goal and boundary

The sprint advanced [issue 069](../../issues/069-native-cross-platform-mouse-and-keyboard-capture-for-loom-doom.md)
through M1 canary tooling only. It did not implement production cross-platform capture or
extract Loom Grab. M1 is **partial and remains open**: native Windows/macOS evidence and
live key/mouse input observations are still required.

## Searcher findings

A read-only scout confirmed the current production helper is Linux-specific:
`doom/capture/loomdoom_capture.c` loads `libSDL3.so.0`, creates a transparent
bounds-sized SDL3 surface, and falls back to Linux SDL2 library names. The SDL2 fallback
uses a visible 32x32 window. The Go lifecycle, POSIX shared memory, signals/process groups,
`dlopen`, and preload shim are also platform-specific. Existing tests cover source/ABI
invariants and synthetic helper paths; `doom/shim/verify_capture.sh` checks frame capture,
not native input events. No Windows or macOS canaries existed, and no native hosts were
available in the work environment.

The conclusion was to treat SDL3 as a candidate for **focused-window** capture, not as a
cross-platform hidden/global input hook. Documentation/API requests are not evidence of
focus policy, physical events, compositor visibility, or permissions on a native OS.

## Developer plan and M1 delivery

The developer proposed an isolated SDL3 C canary, runbook, Makefile target, and bounded
architecture documentation update. After host review, the developer committed:

- `1cfde0a` — `feat(capture): add SDL3 canary tooling for #069`
- Added `doom/canary/input_capture.c` and `doom/canary/README.md`.
- Added `doom-capture-canary`, `run-doom-capture-canary`, and cleanup integration to
  `Makefile`.
- Added the canary procedure and limited Linux environment results to `docs/InputCapture.md`.

The canary dynamically loads SDL3, reports SDL version/backend/window flags and focus
transitions, requests relative mouse mode, reports key and relative-motion events, and has
shown/hidden/transparent surface options plus bounded teardown. It is separate from the
production helper. A successful relative-mode request is only an API result, not proof
that input events are actually being captured.

## Verification and host review

The developer reported on Fedora 44 x86_64 with SDL 3.4.16:

- Wayland: SDL initialized; the shown surface did not report focus at creation; bounded
  startup/teardown completed.
- X11/XWayland: SDL initialized; focus-gained and a relative-mode re-request were observed;
  bounded startup/teardown completed.
- Hidden and transparent X11 modes reported SDL window flags, but actual compositor
  visibility was not independently assessed.
- No physical or synthetic key/mouse input, focus-loss behavior, or permission prompt was
  tested. No native Windows/macOS run was possible.
- `make test-q1` passed once and `make install` passed.

The host reviewed the commit diff, rebuilt the canary, and independently ran a bounded
one-second session with `SDL_VIDEODRIVER=wayland` and with `SDL_VIDEODRIVER=x11`. Both
reported the expected SDL backend and completed teardown. The Wayland run again reported
no focus at creation; X11 reported focus and focus-gained. These are initialization and
teardown checks only, not evidence of delivered physical or synthetic key/mouse input.
The host removed the generated canary binary afterward. The working tree is clean apart
from committed work; the branch is ahead of origin.

## Remaining work

M1 requires actual key down/up, relative motion, focus loss/regrab, visibility, and
permission observations on each required platform. The owner must run the documented
canary on native Windows and macOS, and complete live physical-input checks on Linux
Wayland and X11. Synthetic automation, if used, must be identified separately. Do not
advance to production backend implementation (M2) or Loom Grab extraction (M3) until the
platform contracts and limitations are recorded. Issue 069 remains open.

## Agentic process notes

The sprint used one sequential read-only scout, one read-only developer plan, then one
write-authorized developer run. The host reviewed the committed diff and independently
ran the canary on both Linux display backends. No numeric token/cost or worker-duration
telemetry was exposed in the completion report, so this study does not infer efficiency
figures. The main efficiency gain was keeping discovery, plan approval, and implementation
separate; the main limitation is that local Linux-only execution cannot complete the
cross-platform acceptance contract.
