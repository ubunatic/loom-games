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

## 3. Implementation & Verification Plan
/goal Implement and verify native, windowless mouse and keyboard capture for supported
Loom Doom desktop platforms, using canaries to establish each OS contract and moving the
reusable backends into Loom Grab; stop and report when an OS policy or unavailable
permission prevents the requested behavior.

M1: Add focused canaries for Linux Wayland/X11, macOS, and Windows to verify permissions,
focus requirements, key down/up, relative mouse motion, and teardown.

M2: Implement the native capture backends and integrate them with Loom Doom without a
visible capture window. Document any OS permission flow or platform limitation.

M3: Extract the stable reusable capture API and platform backends into Loom Grab and
verify Loom Doom against the package on supported platforms.
