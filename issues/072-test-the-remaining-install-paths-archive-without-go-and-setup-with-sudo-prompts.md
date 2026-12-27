# 072 — Test the remaining install paths: archive without Go and setup with sudo prompts

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Test
**Related**: [Study](../docs/studies/2026-12-27-loom-doom-one-line-install-story.md)

---

## 1. Problem & Motivation
Two install paths that the README offers have not been run as written.

## 2. Technical Specification / Findings
- The "Without Go" archive steps were never executed.
- `make test-install` runs as root with `--yes`, so sudo and package confirmation prompts are not covered.

## 3. Implementation & Verification Plan
Add both cases to the container install test: a non-root user with sudo, and the archive steps from the README.
