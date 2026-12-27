# 071 — Make the release attach the archive and verify the published install

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Major
**Category**: Bug
**Related**: [Study](../docs/studies/2026-12-27-loom-doom-one-line-install-story.md)

---

## 1. Problem & Motivation
v0.2.0 and v0.2.1 were released without the archive asset, which was uploaded by hand. The v0.2.0 one-line install then failed for a clean user.

## 2. Technical Specification / Findings
- `harnez release` left out the tarball both times.
- Codeberg answered Google's Go servers with 429, so go-import now reads the GitHub mirror.
- `make release` pushes the mirror, but nothing checks that the archive is attached or that the published version installs.

## 3. Implementation & Verification Plan
Extend `make release`: check the release assets, upload a missing archive, then run `make test-install VERSION=<tag>`, allowing for checksum server delay. Verify with the next release.
