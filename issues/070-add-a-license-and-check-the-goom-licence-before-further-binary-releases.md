# 070 — Add a LICENSE and check the goom licence before further binary releases

**Status**: Closed — REUSE.toml + LICENSES/AGPL-3.0-or-later.txt added (matching sibling repos) and included in .goreleaser.yaml; goom is MIT (Copyright (c) 2019 T.Goehlert), compatible with AGPL-3.0-or-later.
**Priority**: P2 (Medium)
**Severity**: Major
**Category**: Chore
**Related**: [Study](../docs/studies/2026-12-27-loom-doom-one-line-install-story.md)

---

## 1. Problem & Motivation
The repository is public and publishes binaries, but has no LICENSE file.

## 2. Technical Specification / Findings
loom-doom statically links `github.com/ubunatic/goom`. Its LICENSE says MIT. Whether it contains code derived from the GPL-licensed Doom sources is unverified.

## 3. Implementation & Verification Plan
First check the provenance of goom and its upstream; then the owner picks a licence. Add LICENSE, and include it in the release archive.
