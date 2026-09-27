# 010 — Explore sextant snake rendering mode

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [008 — Use connected two-dot Braille snake rendering](008-use-connected-two-dot-braille-snake-rendering.md), [009 — Add half-block snake rendering mode](009-add-half-block-snake-rendering-mode.md)

---

## 1. Problem & Motivation
Explore sextant block characters as another Snake rendering mode. Sextants encode a 2×3 pixel pattern in one terminal cell and may provide a useful balance between the Braille and half-block renderers.

## 2. Technical Specification / Findings
Determine which Unicode sextant glyphs are needed to draw a connected snake, including straight runs, turns, and a tail shrinking one pixel at a time. Verify the glyph assignments and how they render in supported terminals before choosing a final mapping. Preserve the existing Braille and half-block modes.

Include a mockup of the same S-shaped snake used by the other rendering proposals, then compare its apparent stroke thickness, continuity, and animation granularity with those modes.

## 3. Implementation & Verification Plan
### Goal
Evaluate and document a connected sextant-based Snake rendering mode with a concrete S-shaped mockup and verified glyph mapping; stop and report if blocked on missing user input or denied permission.

### Acceptance Criteria
- [ ] Identify the sextant characters needed for straight segments, turns, and one-pixel tail animation.
- [ ] Provide a connected S-shaped mockup using the proposed glyph set.
- [ ] Compare continuity, apparent thickness, and animation granularity with the Braille and half-block modes.
- [ ] Record terminal compatibility findings and recommend whether to add sextants as a selectable mode.
