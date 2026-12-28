# 074 — wad list suggests a fetch command that always fails for Freedoom

**Status**: Closed — wad fetch hint shown only for IWAD entries with a URL; others advise installing the distro's Freedoom package
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Bug
**Related**: [047](047-support-the-doom-shareware-iwad-doom1-wad-fetch-verify-select.md), [LoomDoom](../docs/LoomDoom.md) §7

---

## 1. Problem & Motivation
`loom-doom wad list` prints `not installed (loom-doom wad fetch freedoom1)`, and likewise for
freedoom2. Running that command fails: `IWAD "freedoom1" has no fetch metadata` (exit 1).

## 2. Technical Specification / Findings
`cmd/loom-doom/main.go` prints the fetch hint for every entry; only `doom1` in `spec/doom.yaml`
has a URL. `ResolveIWAD` gives the same hint for `--wad freedoom1`. Reproduced at 68ca0cd.

## 3. Implementation & Verification Plan
Print the fetch hint only for entries with a URL; otherwise say to install the distro's Freedoom
package. Cover both entry kinds in a test.
