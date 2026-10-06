# 068 — Discover and support Loom Doom capture mode in containers

**Status**: Open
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
to SDL2. The current image supplies SDL2. The helper needs a host display connection; on
this Wayland host, `/run/user/1000/wayland-0` exists. The existing design uses compositor
input capture rather than `/dev/input`, but container access to the display socket,
surface focus, and relative mouse behavior have not been tested. Docker Desktop's Linux
VM adds a separate host-display forwarding question.

Bounded probes on the current Linux Wayland host mounted the Wayland socket and then the
X11 socket plus Xauthority file into the image. In both cases the embedded helper selected
its SDL2 fallback but `SDL_Init` failed with `wayland not available` or `x11 not available`,
respectively. This image's SDL2 runtime therefore has no usable video backend; socket
mounts alone are insufficient. Both probes used container `timeout` plus Podman's `--rm`,
and left no probe container or child process behind. The next discovery step is to identify
the SDL2 runtime/build configuration needed for Wayland and X11, then repeat the bounded
probe before documenting host-specific run commands.

## 3. Implementation & Verification Plan
/goal Discover the supported display-socket and runtime setup for container capture mode,
then enable and verify capture on supported hosts or stop and report when host display
access or safe live verification is unavailable.

Probe Linux Wayland and X11 access first, record required mounts and environment, and
assess Docker Desktop on macOS/Windows separately. Verify the host-visible surface,
focus/grab state, key transitions, relative mouse events, and reliable process cleanup.
Document supported configurations and limitations.
