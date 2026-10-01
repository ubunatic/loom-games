# 035 — Add hardware input capture mode (loom-doom --mode capture) for fine-grained mouse and raw key events

**Status**: Closed — Implemented hidden SDL grab capture surface with desktop cursor hiding, sub-pixel mouse deltas, and key transitions in --mode capture
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature
**Related**: 018, 019, 020, 022, 030

---

## 1. Problem & Motivation
In terminal mode (`--mode terminal`), keyboard and mouse tracking rely on ANSI/SGR terminal escape sequences. Terminal cell resolution is coarse for mouse steering, keyup detection requires Kitty protocol or timer emulation, and the OS desktop mouse pointer remains visible over terminal emulators (Tilix, Foot) because the terminal only controls its text caret (`\x1b[?25l`), not the compositor's pointer.

Adding `--mode capture` with an auxiliary hidden/transparent SDL grab surface provides two crucial benefits:
1. **Desktop-Level Cursor Hiding**: Activates SDL's relative mouse mode (`SDL_ShowCursor(0)` + `SDL_SetRelativeMouseMode(1)`), locking the pointer and completely hiding the desktop mouse cursor across Wayland (`zwp_pointer_constraints`) and X11.
2. **Sub-Pixel Hardware Input**: Captures raw sub-pixel mouse deltas (`dx`, `dy`) and native `SDL_KEYDOWN`/`SDL_KEYUP` events, forwarding them into `loom-doom`'s shared memory ring buffer (`LOOM_DOOM_INPUT_SHM`) for smooth steering.

## 2. Technical Specification / Findings
- **Hidden Grab Surface Architecture**:
  - Spawn an auxiliary transparent / 1x1 borderless SDL window associated with the input capture routine.
  - When active/focused, enable `SDL_SetRelativeMouseMode(SDL_TRUE)` and `SDL_ShowCursor(SDL_DISABLE)`.
  - Wayland compositor / X11 hides the desktop cursor and delivers continuous relative motion events without boundary clamping.
  - Toggling grab (`m`, `Esc`, `q` or focus change) disables relative mode and unhides the cursor cleanly.
- **Event Forwarding & IPC**:
  - The capture surface pumps SDL events and writes `sdlEvent` structs (56-byte union) directly into the `LOOM_DOOM_INPUT_SHM` POSIX shared memory ring buffer already intercepted by `loomdoom_shim.c`.
  - Mouse motion (`0x400`), mouse buttons (`0x401`/`0x402`), and scancode-based keyboard events (`0x300`/`0x301`) flow directly into Chocolate Doom without terminal latency.
- **Direct Kernel evdev Fallback (`/dev/input/event*`)**:
  - Optional fallback for headless / kiosk environments without a desktop compositor, reading `input_event` packets via `unix.Poll`.

## 3. Implementation & Verification Plan
/goal Implement and verify the hidden grab surface capture mode in loom-doom with desktop cursor hiding and fine-grained mouse steering, or stop and report when blocked on display access or permissions.

- **Milestone 1 (Hidden Grab Surface & SDL Event Capture)**:
  - Implement the grab surface routine in `internal/doom/capture.go` (or C helper) that initializes an SDL2 transparent/hidden grab window.
  - Configure `SDL_SetRelativeMouseMode(SDL_TRUE)` and `SDL_ShowCursor(SDL_DISABLE)` upon activation.
  - Connect grab toggling to hotkeys (`m`, `Esc`, `q`) and window focus events.
- **Milestone 2 (SHM Ring Forwarding & Input Translation)**:
  - Serialize captured SDL key events and relative mouse deltas into the `LOOM_DOOM_INPUT_SHM` ring buffer.
  - Ensure zero stickiness: release all held keys on grab release or focus loss.
- **Milestone 3 (CLI Integration & Live Verification)**:
  - Expose `--mode capture` in `cmd/loom-doom/main.go`.
  - Add unit tests for event serialization and grab state transitions.
  - Verify desktop cursor disappearance and smooth mouse look in Tilix and Foot.
