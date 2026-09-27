# 008 — Use connected two-dot Braille snake rendering

**Status**: Closed — Implemented Braille grid rendering; S-shape, tail states, and geometry tests pass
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

Implementation findings: the engine retains logical grid coordinates while `RenderSnake` expands each point to two-by-two dots and packs those dots into Braille cells. Canvas geometry is computed independently as half-width and quarter-height. Tests cover a connected S path, tail shrink states, and the 70x18 logical-to-terminal geometry mapping.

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
- [x] Use the specified horizontal and vertical glyph sets to render connected strokes that remain two dots thick.
- [x] Allow turns every two dot positions while animating movement one dot at a time.
- [x] Keep body segments within cells except when crossing between cells; do not split horizontal segments at terminal row separation.
- [x] Animate a vertical tail shrinking from four dots to three, two, one, then none.
- [x] Verify the S-shaped example and tail animation render correctly.
