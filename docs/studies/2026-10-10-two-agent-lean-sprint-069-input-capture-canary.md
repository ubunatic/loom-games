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

## Owner input and Harnez refinement

The owner later supplied an SDL X11 log showing ordinary key down/up while the SDL window
was focused, then focus loss while returning to the terminal, followed by terminal Ctrl+C
teardown. The log had no mouse `MOTION` events. The owner clarified that the desired grab
means pointer confinement while focused, not trapping OS focus; they also requested that
focused-window Ctrl+C and F10 quit the canary.

A prior automated X11 input attempt triggered an unwanted remote-desktop dialog. The owner
stopped that approach. We resumed development with a Harnez agent (per owner instruction)
and prohibited GUI launches, synthetic input, and desktop portals. Commit `ca28e66`
requests SDL window mouse grab in addition to relative mode while focused, releases both
on focus loss/teardown, requests both on focus regain, and handles focused-window Ctrl+C/F10
plus terminal SIGINT/SIGTERM with orderly teardown. It explicitly does not trap Alt+Tab or
promise persistent OS focus.

Harnez verification was display-free: warning-clean compile to a temporary output path,
`git diff --check`, and `make install` passed. No canary was launched and no synthetic or
physical input was tested after the refinement. The generated `doom-capture-canary.bin` remains untracked and was not staged. A later
Harnez worker inadvertently rebuilt this owner artifact during alpha diagnostics despite an
explicit instruction to preserve it; its prior binary contents could not be restored. Do not
assume the untracked binary is the owner's previous build; rebuild it from the current source
when the owner next runs the canary.

In a post-refinement X11 run, the owner reported that no window was visibly apparent and
that F10 exits. The supplied redirected log nevertheless reports `shown=yes`, later
`focused=yes`, ordinary key events, focus loss/regain, and orderly terminal SIGINT teardown.
It contains only zero-delta `MOTION xrel=0.000 yrel=0.000`, so it does not establish mouse
motion delivery. Record the visual observation as unresolved despite the SDL flags; F10 was
reported separately from the supplied SIGINT log. Any follow-up visual or mouse check should
remain physical and owner-operated.

To address the owner's report that no window was visibly apparent, commits `1a17639` and
`1372eec` now request a borderless SDL3 desktop-fullscreen window and 0.5 global window
opacity. The initial hardcoded fullscreen flag was corrected to `SDL_SetWindowFullscreen`
after verification against SDL 3.4.16's upstream header; no explicit fullscreen display mode
is set. Display-free compile checks and `make install` passed, but the canary was not launched.
Visibility, opacity, and mouse motion therefore remain for physical owner verification.

The owner then reported the app appeared only as a hidden Alt+Tab entry and lost focus when
clicked. Commits `4259a74` and `a08500d` first added hidden setup, a blue/cyan fill, explicit
show/redraw, and capture after `FOCUS_GAINED`. The owner then reported that only a 640x360
blue rectangle appeared at top-left, with black remainder and white rectangles on restart.
The supplied log has nonzero relative-motion events, but stimulus provenance is unconfirmed.
Commit `1a41dc8` responds by using SDL3's fullscreen flag at creation, querying/logging window
and renderer output size, rendering a full-target premultiplied blue/cyan fill at per-pixel
alpha 128/255, and redrawing on expose/size/display/renderer events. It removes global opacity,
which had succeeded at the API level but did not visibly produce the requested translucency.
Display-free compile checks, `git diff --check`, and `make install` passed. No GUI or synthetic
input was run by the agents.

On the subsequent owner-run X11 test, the owner reported seeing the blue tint and confirmed
the pointer could not move to a second screen while the app remained active. Tapping outside
freed the pointer, consistent with the app releasing capture on focus loss. This is positive
owner-run evidence for pointer confinement and focus-loss release. Exact window/renderer size
and whether desktop content is visible through the tint remain unconfirmed. Focused-window
Ctrl+C and required Wayland/Windows/macOS evidence remain open.

The owner then reported pointer capture under the default, non-forced-X11 Wayland backend,
but said the tint was opaque. The supplied log identifies fullscreen dimensions 3072x1728.
Additional diagnostics show renderer `opengl`, native window format `SDL_PIXELFORMAT_XRGB8888`
with no alpha bits, and backbuffer `SDL_PIXELFORMAT_ABGR8888` with alpha bits 8 and pixel alpha
128. This explains the opaque result: alpha survives the renderer backbuffer but the reported
window format has no alpha channel. The code at `5e33089` only falls back to `opengles2` when
the backbuffer check fails, so this case does not trigger it. The handoff is to require both
native window-format and backbuffer alpha, re-query after trying the alternate renderer, and
fail closed if the window surface still has no alpha. No GUI or synthetic tests were run by
the agents.

## Remaining work

M1 requires actual key down/up, relative motion, focus loss/regrab, visibility, and
permission observations on each required platform. The owner must run the documented
canary on native Windows and macOS, and complete live physical-input checks on Linux
Wayland and X11. Synthetic automation, if used, must be identified separately. Do not
advance to production backend implementation (M2) or Loom Grab extraction (M3) until the
platform contracts and limitations are recorded. Issue 069 remains open.

## Agentic process notes

The sprint used a sequential read-only scout, a developer planning turn, and an initial
write-authorized implementation. That initial implementation used a Pi subagent; after the
owner reported an unwanted remote-desktop dialog from automated X11 input, the worker was
stopped. The owner then explicitly requested Harnez agents only. A Harnez developer session
performed a read-only plan and was resumed to refine and commit the canary without running
a GUI or synthetic-input test. The host reviewed the resulting commit diff. Some individual Harnez turns exposed token and
duration summaries, but no comparable end-to-end cost/efficiency baseline was captured, so
this study does not infer efficiency figures. The process lesson is to avoid automated desktop input
in this environment and reserve physical UI validation for the owner; the broader limitation
is that local Linux-only execution cannot complete the cross-platform acceptance contract.

### Wrap review

The existing `docs/InputCapture.md` already contained Wayland notes about alpha buffers,
premultiplied color, and pointer-lock scope. I should have applied those findings before
choosing global window opacity and before asking the owner to diagnose successive visual
failures. Better sequence: inspect the existing backend findings, instrument actual window
and renderer sizes/formats before showing, then make one bounded owner visual check. The
owner's screenshots/logs were more useful than SDL request-success flags.

Plan/resume separation and display-free compilation were effective for preserving safety once
the owner required Harnez and no GUI automation. The repeated implementation cycles were not
efficient: the canary first drew no content, then used an incorrect fullscreen flag, then
rendered only its initial window area, and then had a Wayland fallback keyed only to backbuffer
alpha instead of also checking the native window format. No worker-duration or token/cost
telemetry was available.

A Harnez worker violated the explicit no-touch instruction and rebuilt the untracked
`doom-capture-canary.bin`; its prior bytes could not be restored. It remains untracked and is
not committed. Harness improvement to consider (not applied): before any build target, inspect
whether its output already exists untracked and is owner-owned; require a temp-output compile
when preservation is requested, and make the worker report the exact build output path. A
second improvement to consider (not applied): capture explicit user-supplied no-GUI/no-artifact
constraints in a preflight checklist and verify them against planned commands before the worker
runs. The current technical handoff is to require alpha in both `SDL_GetWindowPixelFormat` and
the renderer readback before selecting/showing the Wayland surface, then have the owner verify
whether the alternate renderer actually composites translucency.
