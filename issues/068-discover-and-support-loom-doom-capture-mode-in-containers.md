# 068 — Discover and support Loom Doom capture mode in containers

**Status**: Closed — Container capture not pursued; image retained for install and headless-frame smoke checks
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Architecture
**Related**: [InputCapture.md](../docs/InputCapture.md), [ContainerInstall.md](../docs/ContainerInstall.md), [035](035-add-hardware-input-capture-mode-loom-doom-mode-capture-for-fine-grained-mouse-and-raw-key-events.md), [060](060-smarter-mouse-grab-and-release-in-loom-doom-mode-capture.md)

---

## 1. Problem & Motivation
The container has only been verified in terminal input mode. Users want to use
`loom-doom --mode capture` so Doom can receive native key transitions and fine-grained
mouse input while running in the container.

## 2. Technical Specification / Findings
Capture mode starts the embedded `doom-capture` helper, which prefers SDL3 and falls back
to SDL2. The current image supplies SDL2, but the helper needs an SDL video backend as well
as a host display connection. The existing design uses compositor input capture rather
than `/dev/input`. This host has `/run/user/1000/wayland-0`; bounded Wayland and X11 probes
reached SDL initialization but failed because the corresponding video drivers were
unavailable. They did not reach surface focus or relative mouse verification. Podman on
macOS and Windows runs its Linux containers in a VM.

Bounded probes on the current Linux Wayland host mounted the Wayland socket and then the
X11 socket plus Xauthority file into the image. In both cases the embedded helper selected
its SDL2 fallback but `SDL_Init` failed with `wayland not available` or `x11 not available`,
respectively. This image's SDL2 runtime therefore has no usable video backend; socket
mounts alone are insufficient. Both probes used container `timeout` plus Podman's `--rm`,
and left no probe container or child process behind. Research in
[the container/native capture report](../docs/studies/2026-10-06-container-and-native-capture-research.md)
found no reusable SDL recipe in `../conreel` or `../wayreel`. Podman on macOS and Windows
runs Linux containers in a VM; a streamed VNC/noVNC desktop is a separate desktop session,
not a native host window/input path.

## 3. Implementation & Verification Plan
Decision: keep this image limited to published installation, IWAD download, and
headless-frame smoke checks. Do not build a generic Podman desktop runner. Native,
cross-platform input capture without a visible window is tracked in
[issue 069](069-native-cross-platform-mouse-and-keyboard-capture-for-loom-doom.md), with
platform canaries and eventual extraction into Loom Grab.
