---
title: "Container Installation and Native Input Capture Research"
---

# Container Installation and Native Input Capture Research

**Last checked:** 2026-10-06

## Decisions

- Keep the container as a small installation and runtime smoke test. The image uses
  `go install` for the published `snake` and `loom-doom` commands, lets Loom Doom fetch
  its IWAD, and checks that the installed programs run. Do not turn this into a generic
  Podman application runner.
- Keep testing Doom's headless rendering path in the container. The engine uses SDL's
  dummy video driver and publishes frames for Loom Doom's terminal renderer.
- Build Loom Doom as a native application on each supported desktop platform. Its input
  capture must use that platform's native facilities and avoid showing a capture window.
  Prototype and verify platform behavior with canaries; move the reusable implementation
  into the Loom Grab package once its API and platform boundaries are clear.

## Container smoke check

The installation image is built from [`Containerfile`](../Containerfile). Its build stage
installs the published Go commands from `ubunatic.com/loom-games`; its runtime stage
installs Chocolate Doom and fetches the `doom1` shareware IWAD through Loom Doom. The
existing run instructions and runtime details are in
[`ContainerInstall.md`](ContainerInstall.md).

On 2026-10-06, the existing `loom-games-install-test` image started the installed
`loom-doom --mode terminal --wad doom1` command without a host display. The probe supplied
a pseudo-terminal for Loom Doom's terminal renderer, let the game run for three seconds,
and read the shared framebuffer sequence counter from `/dev/shm/loom_doom_shm` while it
was running. The measured counter was **200**, confirming that Chocolate Doom published
frames. The engine's SDL display remains headless; the pseudo-terminal is needed for the
terminal output path. A run without a pseudo-terminal produced terminal control bytes but
did not establish that the game rendered frames. In retrospect, the probe should have
started with a dedicated pseudo-terminal and checked the shared frame counter; terminal
escape output alone is not evidence that frames are being published.

The probe used a named Podman container with `--rm`, a six-second in-container timeout as
a guard, and a cleanup trap for the Doom process. The container was removed afterward.
These checks verify installation, IWAD availability, headless engine startup, and frame
publication. They do not verify desktop input capture.

## Why a generic cross-platform desktop container is not the target

On a Linux host, a container can connect to the existing Wayland compositor by receiving
the session's Wayland socket and matching runtime-directory permissions. X11 requires its
own socket and authorization setup. These are Linux host integrations; passing a socket
does not add an SDL video backend to the image. In the current image, bounded Wayland and
X11 probes selected the SDL2 fallback and failed SDL initialization with `wayland not
available` and `x11 not available`.

Podman on macOS and Windows runs Linux containers inside a Linux virtual machine. A Linux
Wayland socket inside that VM is not a native macOS or Windows desktop connection. A
complete Linux desktop streamed over VNC/noVNC could offer a portable browser-accessible
container session, but that is a separate remote desktop with its own input and latency;
it does not give a native host window or windowless host input capture. We do not plan to
add that general runner to this project.

Related workspace exploration found:

- `../conreel` forwards a host Wayland socket for its `watch` mirror and documents
  runtime-directory ownership and Podman SELinux handling. It does not capture arbitrary
  host input or provide an SDL container recipe.
- `../wayreel` has a web-streamed desktop canary and a nested Sway/Xvfb pattern. These are
  useful for isolated display experiments, not native host input capture.

## Native capture direction

Loom Doom already has an SDL-based capture helper and shared-memory input ring; see
[`InputCapture.md`](InputCapture.md). The current desktop path is Linux-oriented and has
visible-surface behavior on its SDL2 fallback. SDL3 supplies platform video backends, but
using SDL3 inside a Linux container does not make its Linux window a Cocoa, Win32, or
native Wayland application window on another host OS.

The native application should investigate and canary input capture separately on each
supported OS. Each canary should establish the platform's permission and focus rules,
whether mouse and keyboard input can be captured without a visible window, key down/up
delivery, relative mouse motion, loss-of-focus behavior, and reliable teardown. Keep the
implementation in Loom Doom while those platform contracts are being learned, then extract
the reusable platform backends into Loom Grab.

If an OS requires a visible focused surface or explicit user permission, document that
constraint rather than claiming silent, global capture. The eventual package should expose
the supported behavior and permission requirements to applications.

## References

- [Loom Doom container installation and live-frame verification](ContainerInstall.md)
- [Loom Doom input capture architecture](InputCapture.md)
- [Issue 068: container capture discovery](../issues/068-discover-and-support-loom-doom-capture-mode-in-containers.md)
- [Issue 069: native cross-platform input capture](../issues/069-native-cross-platform-mouse-and-keyboard-capture-for-loom-doom.md)
- [Podman Desktop: creating a Podman machine](https://podman-desktop.io/docs/podman/creating-a-podman-machine)
- [Podman: `podman machine`](https://docs.podman.io/en/stable/markdown/podman-machine.1.html)
- [SDL3 Wayland notes](https://wiki.libsdl.org/SDL3/README-wayland)
- [SDL3 Windows backend notes](https://wiki.libsdl.org/SDL3/README-windows)
- [noVNC browser VNC client](https://github.com/novnc/noVNC)
