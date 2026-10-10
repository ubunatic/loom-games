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
report the exact remaining owner-run checks and leave the issue open.

**M1 progress (partial, commit `1cfde0a`)**: Added a standalone SDL3 canary and runbook.
It built and completed bounded startup/teardown checks on Fedora 44 with SDL 3.4.16 on
Wayland and X11/XWayland. The Wayland surface did not report focus at creation; the X11
surface did. These runs did not exercise physical or synthetic key/mouse input, focus loss,
permissions, or independently observe actual transparency/visibility. Native macOS and
Windows runs are unavailable here. M1 remains open pending live input checks on Linux and
native evidence for Windows and macOS. A successful relative-mode API request is not proof
that input capture is active; record delivered motion/key events separately.

M2: Implement the native capture backends and integrate them with Loom Doom without a
visible capture window. Document any OS permission flow or platform limitation.

M3: Extract the stable reusable capture API and platform backends into Loom Grab and
verify Loom Doom against the package on supported platforms.
