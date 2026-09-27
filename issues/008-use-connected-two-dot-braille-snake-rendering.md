# 008 — Use connected two-dot Braille snake rendering

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**:

---

## 1. Problem & Motivation
Explore a connected Braille rendering for the Snake v0 body with a uniform thickness of two dots. The center glyph is `⠶`. Use these complete glyph sets:

- Horizontal movement and growth: `⠰ ⠆ ⠶`
- Vertical movement and growth: `⠉ ⣀ ⠛ ⠶ ⣉ ⣤ ⠿ ⣭ ⣶ ⣿`

## 2. Technical Specification / Findings
The body stays within a Braille cell except while crossing into another cell. Terminal row separation may fall between body segments, but must not slice through a horizontal segment. Turns are allowed every two dot positions; animation advances one dot at a time. A vertical tail exiting a four-dot cell shrinks through four, three, two, and one dot, then disappears.

Example S-shaped body, with a two-dot stroke in both directions:

```text
⠀⣤⣤⣤⣤⣤⣤⣤⣤⠀
⠀⠀⠀⠀⠀⠀⠀⠀⣿⠀
⠀⣿⠛⠛⠛⠛⠛⠛⠛⠀
⠀⣿⣤⣤⣤⣤⣤⣤⣤⠀
```

Tail animation example; the upper cell remains body and the lower cell shrinks:

```text
4 dots     3 dots     2 dots     1 dot      gone
⣿          ⣿          ⣿          ⣿          ⣿
⣿          ⠿          ⠛          ⠉          ⠀
```

## 3. Implementation & Verification Plan
### Goal
Render the Snake body as a connected, uniform two-dot-thick Braille path with cell-aligned turns and one-dot animation, using the specified glyph sets; stop and report if blocked on missing user input or denied permission.

### Acceptance Criteria
- [ ] Use the specified horizontal and vertical glyph sets to render connected strokes that remain two dots thick.
- [ ] Allow turns every two dot positions while animating movement one dot at a time.
- [ ] Keep body segments within cells except when crossing between cells; do not split horizontal segments at terminal row separation.
- [ ] Animate a vertical tail shrinking from four dots to three, two, one, then none.
- [ ] Verify the S-shaped example and tail animation render correctly.
