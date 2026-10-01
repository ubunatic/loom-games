# 035 — Add hardware input capture mode (loom-doom --mode capture) for fine-grained mouse and raw key events

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature
**Related**: 018, 019, 020, 022, 030

---

## 1. Problem & Motivation
In terminal mode (`--mode terminal`), keyboard and mouse tracking currently rely on ANSI/SGR terminal escape sequences. While SGR 1006 mouse tracking reports cell-level coordinates, terminal cell resolution is coarse compared to raw hardware mouse movement, and keyup detection requires Kitty protocol support or timer-based key release emulation.

Adding `--mode capture` will provide a dedicated Linux hardware input capture routine/daemon that reads raw device events directly (kernel `evdev` / `/dev/input/event*` or Wayland EIS/libei portal), extracting sub-pixel mouse deltas (`REL_X`/`REL_Y`) and hardware `EV_KEY` press/release transitions, and streaming them into `loom-doom`'s existing shared memory input ring buffer (`LOOM_DOOM_INPUT_SHM`).

## 2. Technical Specification / Findings
From kernel, Wayland, and Chocolate Doom research:
- **Kernel Evdev Layer (`/dev/input/event*`)**:
  - Distro-independent Linux interface exposing `struct input_event` (`EV_KEY` for press/release/repeat with `KEY_*` scancodes, `EV_REL` for `REL_X`/`REL_Y` relative movement, and `EV_SYN` packets).
  - Can read passively without disturbing the desktop, or use non-blocking `poll()`/`epoll()` loop over discovered pointer and keyboard devices.
  - Requires user access (group `input`, udev `uaccess` rule, or root/daemon helper).
- **Wayland / Desktop Layer (`libei` & `org.freedesktop.portal.InputCapture`)**:
  - Unprivileged alternative under modern GNOME / Wayland (Ubuntu 24.04+, Fedora 40+) using XDG Desktop Portals to receive EIS capture events without direct `/dev/input` access.
- **Doom Event Pipeline & IPC**:
  - `loomdoom_shim.c` already provides a 256-event POSIX shared memory ring buffer (`LOOM_DOOM_INPUT_SHM`) intercepting `SDL_PollEvent` / `SDL_PeepEvents` and `SDL_GetRelativeMouseState`.
  - Capture routine translates `EV_KEY` / `KEY_*` to SDL2 scancodes (`SDL_KEYDOWN`/`SDL_KEYUP` events, type `0x300`/`0x301`) and relative motion (`REL_X`/`REL_Y`) into `SDL_MouseMotionEvent` (`0x400`) and button events (`0x401`/`0x402`).

## 3. Implementation & Verification Plan
/goal Implement and verify the `loom-doom --mode capture` hardware input capture routine and SDL2 SHM event forwarding, or stop and report when blocked on user permissions or device access.

- **Milestone 1 (Evdev Capture Engine & Device Discovery)**:
  - Implement a Go/C Linux input reader in `internal/doom/capture_linux.go` that enumerates `/dev/input/event*` nodes (or `/dev/input/by-id/`) matching pointer and keyboard capabilities.
  - Read `input_event` packets via `unix.Poll` in a background goroutine.
  - Fallback/error handling when `/dev/input` permissions are restricted (with clear diagnostic guidance for group `input` or udev rules).
- **Milestone 2 (Scancode & Delta Translation to SDL SHM Ring)**:
  - Map Linux `KEY_*` codes to SDL scancodes and emit discrete `SDL_KEYDOWN` and `SDL_KEYUP` `sdlEvent` records.
  - Translate `REL_X` and `REL_Y` deltas and `BTN_LEFT`/`BTN_RIGHT`/`BTN_MIDDLE` button states into `sdlEvent` mouse motion and button records.
  - Forward events into the existing `input_ring` SHM buffer.
- **Milestone 3 (CLI Integration & Live Verification)**:
  - Expose `--mode capture` in `cmd/loom-doom/main.go` and CLI help.
  - Add unit tests for evdev packet parsing, scancode mapping, and ring buffer writes.
  - Verify game responsiveness, mouse steering sensitivity, and smooth continuous movement during live gameplay.
