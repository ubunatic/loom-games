# 078 — Add a web demo of loom-doom in a web terminal

**Status**: Open
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Feature
**Related**: [064](064-webassembly-mode-for-loom-doom-without-chocolate-doom.md), [070](070-add-a-license-and-check-the-goom-licence-before-further-binary-releases.md), [LoomDoom](../docs/LoomDoom.md), https://www.pcgameshardware.de/Linux-Software-26761/News/Dope-OS-Linux-Doom-PNG-Bilddatei-Browser-1563367/

---

## 1. Goal

A visitor opens a web page and plays `loom-doom` in a terminal shown in the browser, with nothing
to install. Stop and report when blocked on an owner decision (approach, hosting, licensing) or a
denied permission.

## 2. Motivation

Requested by the owner, inspired by Dope OS
([article](https://www.pcgameshardware.de/Linux-Software-26761/News/Dope-OS-Linux-Doom-PNG-Bilddatei-Browser-1563367/)):
a 4.1 MB PNG that also holds a bootable Linux with Doom. Renamed to `.html`, it boots in the
browser in a virtual machine built with JavaScript and WebAssembly, and the command `doom` starts
the game. The single-file picture trick is not part of this ticket; the terminal in the browser is.

## 3. Open Questions (record answers here)

- **Approach:**
  - (a) Client only: `loom-doom` and the engine compiled to WebAssembly drawing into a browser
    terminal emulator such as xterm.js, static hosting, depends on the engine work in
    [064](064-webassembly-mode-for-loom-doom-without-chocolate-doom.md).
  - (b) Client only: a small Linux in a browser VM as Dope OS does, running the normal binary;
    speed unknown.
  - (c) Server side: the real binary behind a web terminal such as `ttyd`; least porting, but
    every visitor needs an isolated and limited process on a public host.
  - Suggested start: a short probe of (a), because it shares its work with
    [064](064-webassembly-mode-for-loom-doom-without-chocolate-doom.md).
- **Terminal:** which emulator draws half-block, quadrant and sextant cells correctly and fast
  enough, and whether it reports key releases (Kitty keyboard protocol); the page can also read
  browser key events directly.
- **Mouse:** the browser Pointer Lock API could keep the pointer inside the game.
- **Game data:** which IWAD may be served publicly. Freedoom is the candidate; check its licence
  and the shareware terms before publishing either.
- **Licence:** publishing the engine is a binary release, so
  [070](070-add-a-license-and-check-the-goom-licence-before-further-binary-releases.md) comes first.
- **Hosting:** owner decision.

## 4. Verification

- The page starts the game in current Firefox and Chromium without installing anything.
- Moving, shooting, menus and key releases work.
- The frame rate is measured and recorded.
- No game data or engine is published before its licence is checked
  ([070](070-add-a-license-and-check-the-goom-licence-before-further-binary-releases.md)).
