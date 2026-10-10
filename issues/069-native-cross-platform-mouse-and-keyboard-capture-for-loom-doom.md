# 069 — Native cross-platform mouse and keyboard capture for Loom Doom

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Architecture
**Related**: [Container and native capture research](../docs/studies/2026-10-06-container-and-native-capture-research.md), [InputCapture.md](../docs/InputCapture.md), [035](035-add-hardware-input-capture-mode-loom-doom-mode-capture-for-fine-grained-mouse-and-raw-key-events.md), [060](060-smarter-mouse-grab-and-release-in-loom-doom-mode-capture.md), [068](068-discover-and-support-loom-doom-capture-mode-in-containers.md)

---

## 1. Problem & Motivation
Loom Doom is intended to run as a native application on supported desktop platforms and
needs reliable mouse and keyboard capture without displaying a capture window. The current
SDL capture path is Linux-oriented and does not establish clean, windowless behavior on
macOS or Windows. Container display forwarding is not the portable solution; containers
remain for install and headless frame smoke checks.

## 2. Technical Specification / Findings
Capture and permission rules differ across Linux Wayland/X11, macOS, and Windows. Probe
each platform before choosing APIs. Some platforms may require a visible focused surface
or explicit OS permission; record these constraints rather than assuming global capture.
Use small canary programs or scripts where live OS behavior needs verification. The
reusable platform implementation is intended to move into the Loom Grab package after
the platform contracts are established.

SDL3 looks like a strong candidate for the focused-window path, not a universal hidden
window/global hook. `SDL_SetWindowRelativeMouseMode` hides the cursor and provides
continuous relative motion **while that window has focus**. `SDL_SetWindowMouseGrab`
confines the pointer to the window. `SDL_SetWindowKeyboardGrab` is documented mainly for
system shortcuts and VNC/VM frontends; SDL explicitly says normal games should not use it,
and some shortcuts (such as Ctrl+Alt+Del on Windows) cannot be captured. SDL window flags
include transparent, hidden, and borderless, but transparency only affects presentation;
it does not grant focus or global input access. Therefore a transparent borderless
windowed-fullscreen surface may support focused capture where the compositor allows it,
while a hidden/non-focused surface cannot be assumed to receive ordinary keyboard or
mouse events. This is documentation-based feasibility, not verified behavior on macOS or
Windows; platform canaries remain required.

References: [SDL_SetWindowRelativeMouseMode](https://wiki.libsdl.org/SDL3/SDL_SetWindowRelativeMouseMode),
[SDL_SetWindowMouseGrab](https://wiki.libsdl.org/SDL3/SDL_SetWindowMouseGrab),
[SDL_SetWindowKeyboardGrab](https://wiki.libsdl.org/SDL3/SDL_SetWindowKeyboardGrab), and
[SDL_CreateWindow](https://wiki.libsdl.org/SDL3/SDL_CreateWindow).

## 3. Implementation & Verification Plan
/goal Implement and verify native, windowless mouse and keyboard capture for supported
Loom Doom desktop platforms, using canaries to establish each OS contract and moving the
reusable backends into Loom Grab; stop and report when an OS policy or unavailable
permission prevents the requested behavior.

M1: Add focused canaries for Linux Wayland/X11, macOS, and Windows to verify permissions,
focus requirements, key down/up, relative mouse motion, and teardown.

**M1 Pre-Work / Required Refinements**: Keep the canary separate from the production
capture helper. Record OS/version, SDL version, display backend, permissions/prompts,
surface visibility/focus, key down/up, relative motion, focus-loss/regrab, and teardown.
Distinguish physical-input observations from synthetic-event tests. Existing Xvfb/frame
capture checks are not input-capture evidence. Run Linux Wayland and X11 separately;
Windows and macOS require native host runs. Do not claim M1 complete or proceed as though
cross-platform behavior is verified without those results. If native hosts are unavailable,
report the exact remaining owner-run checks and leave the issue open. The canary must provide
clear exit paths: terminal Ctrl+C/SIGINT and focused-window Ctrl+C plus F10; test each path.
Relative mouse mode can confine the pointer while focused, but it cannot guarantee the OS
will never remove window focus. Preserve normal OS focus switching (including Alt+Tab).

**M1 progress (partial, commit `1cfde0a`)**: Added a standalone SDL3 canary and runbook.
It built and completed bounded startup/teardown checks on Fedora 44 with SDL 3.4.16 on
Wayland and X11/XWayland. The Wayland surface did not report focus at creation; the X11
surface did. These runs did not exercise physical or synthetic key/mouse input, focus loss,
permissions, or independently observe actual transparency/visibility. Native macOS and
Windows runs are unavailable here. M1 remains open pending live input checks on Linux and
native evidence for Windows and macOS. A successful relative-mode API request is not proof
that input capture is active; record delivered motion/key events separately.

**M1 owner-run Linux input result**: On the SDL X11 backend, the owner captured key-down
and key-up events for ordinary keys after the canary gained focus. The canary then reported
focus loss and tore down after Ctrl+C. The supplied log contained no `MOTION` events, so
relative mouse delivery remains unverified. This confirms focused-window keyboard delivery
and that focus can subsequently leave; it does not establish a persistent focus lock or
mouse capture.

**M1 canary refinement (commit `ca28e66`)**: The owner requested pointer confinement while
focused and Ctrl+C/F10 quit paths. The canary now requests SDL window mouse grab alongside
relative mode, releases both on focus loss/teardown, re-requests them on focus gain, and
handles focused-window Ctrl+C/F10 as well as terminal SIGINT/SIGTERM. This does not lock OS
window focus or prevent Alt+Tab. Warning-clean compile, `git diff --check`, and `make install`
passed without launching the canary. No physical mouse, focused-window shortcut, or GUI tests
were run after the change to avoid further desktop automation/dialogs. Owner-run mouse
motion, focus transition, and exit-key checks remain outstanding.

**M1 owner-run X11 follow-up**: The owner reports that no window was visibly apparent and
that F10 exits the canary. The supplied redirected log reports the X11 driver, `shown=yes`,
subsequent `focused=yes`, ordinary key events, focus loss/regain, and orderly terminal
SIGINT teardown. However, it contains only `MOTION xrel=0.000 yrel=0.000`; there is no
nonzero mouse-motion evidence. SDL flags do not override the owner's visual observation,
and the discrepancy between reported visibility and focus flags remains unresolved. Do not
count mouse delivery or visibility as verified. The supplied log is the terminal-SIGINT run;
the F10 result was reported separately.

**M1 presentation refinement (commits `1a17639`, `1372eec`)**: In response to the
owner's observation that no window was visible, the canary now creates a borderless window,
requests SDL3 desktop fullscreen with `SDL_SetWindowFullscreen(window, true)` and no explicit
fullscreen mode, and requests whole-window opacity `0.5`. SDL API success does not establish
that the window manager/compositor visibly applied fullscreen or opacity. The change received
display-free compile checks and `make install`; it has not been launched or visually checked.
The next owner-run check should report actual surface size/visibility/translucency and any
nonzero mouse motion. M1 remains open.

**M1 visible tint follow-up (commits `4259a74`, `a08500d`, `1a41dc8`)**: The owner
reported the fullscreen app initially appeared only as a hidden Alt+Tab entry and lost focus
on click. The canary now configures while hidden, draws a blue/cyan fill, explicitly shows
and redraws, and waits for `FOCUS_GAINED` before requesting mouse grab/relative mode. The owner
then reported a blue rectangle at the original 640x360 size in the top-left, black over the
rest, and white rectangles on restart. This shows that the fullscreen API request did not
produce a correct full-surface image. The supplied log contains nonzero `MOTION` events, but
the stimulus source in that earlier log was not confirmed. The latest refinement uses the
SDL3 fullscreen flag at window creation, checks/logs window and renderer-output dimensions,
draws a full-target premultiplied blue/cyan fill at per-pixel alpha 128/255 (without global
window opacity), and redraws on expose/size/display/renderer events. Display-free compile,
`git diff --check`, and `make install` passed; no GUI test was run.

**M1 owner visual/input retest**: On the updated X11 canary, the owner reports seeing the
blue tint and confirms pointer confinement: while the app remains active, the pointer cannot
move to the second screen. Tapping outside frees the pointer, consistent with the canary
releasing capture on focus loss; SDL does not prevent OS focus switching. This is owner-run
Linux X11 evidence for the visible tint, pointer confinement, and focus-loss release. Focused
Ctrl+C, the exact tint transparency/size, and required Linux Wayland/native Windows/macOS
evidence remain to be recorded. M1 remains open.

**M1 owner Wayland retest**: The owner reports pointer capture also works without forcing
X11, but the tint appears opaque. The supplied default-backend log identifies SDL's Wayland
driver, reports fullscreen/transparent flags, and reports window and renderer output at
3072x1728. Later diagnostics show renderer `opengl`, window format `SDL_PIXELFORMAT_XRGB8888`
with zero alpha bits, but renderer backbuffer `SDL_PIXELFORMAT_ABGR8888` with 8 alpha bits and
pixel alpha 128. This explains the opaque presentation: the renderer backbuffer contains alpha,
but the reported window format does not. The code at `5e33089` only retries `opengles2` when
the backbuffer-alpha check fails, so this observed case does not trigger the fallback. Follow-up:
require both window-format and backbuffer alpha, re-query both after trying `opengles2`, and
show only if both are alpha-capable; otherwise fail closed. Wayland translucency remains
unresolved; M1 stays open.

M2: Implement the native capture backends and integrate them with Loom Doom without a
visible capture window. Document any OS permission flow or platform limitation.

M3: Extract the stable reusable capture API and platform backends into Loom Grab and
verify Loom Doom against the package on supported platforms.
