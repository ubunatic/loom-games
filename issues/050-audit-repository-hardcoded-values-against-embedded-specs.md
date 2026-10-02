# 050 — Audit repository hardcoded values against embedded specs

**Status**: In Progress
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Architecture
**Related**: `docs/Spec.md`

---

## 1. Problem & Motivation
The repository's embedded YAML specs are intended to be the source of truth for application behavior. Audit the full repository for behavioral constants and parameters that belong in those specs, along with code that duplicates or shadows existing spec values.

## 2. Technical Specification / Findings
- Scope: all application packages in this repository.
- Include behavioral constants, limits, durations, labels, messages, IDs, keys, action names, and fallback tables.
- Keep implementation mechanics and values used only for local arithmetic or fixtures in code.
- Record uncertainties rather than assuming ownership or creating a new spec structure without review.

## 3. Implementation & Verification Plan
- **M1 — Inventory:** Map spec YAML, schemas, embed/load/validation paths; trace each candidate to its spec field and runtime consumer. Classify duplicates, source-of-truth gaps, and values that should stay in code.
- **M2 — Review:** Present a bounded move/stay table before editing. Resolve only ownership or schema questions that affect the proposed changes; get user direction if a new spec file or unclear ownership is involved.
- **M3 — Align:** Move accepted values into YAML and schemas, replace code copies with embedded-spec reads, preserve behavior, and add integrity coverage without copying spec values into tests.
- **M4 — Verify:** Validate specs and run the repository test/build targets and `make install`; report moved and retained values with results.

/goal Complete the repository-wide spec alignment audit, move accepted behavioral values into validated embedded specs with integrity tests, and report the retained code values and verification results; stop and report when blocked on user input or denied permission.
