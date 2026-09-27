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
Represent each terminal cell as a 2×3 pixel grid. The straight-line primitive moves along its own direction: horizontal strokes enter from the left and exit at the right; vertical strokes enter from the top and exit at the bottom. The diagrams below use `█` for an occupied pixel and `·` for an empty pixel.

Horizontal line variants (left edge → full row → right edge → empty):

```text
Top     🬀 → 🬂 → 🬁 → ⠀   U+1FB00, U+1FB02, U+1FB01
Middle  🬃 → 🬋 → 🬇 → ⠀   U+1FB03, U+1FB0B, U+1FB07
Bottom  🬏 → 🬭 → 🬞 → ⠀   U+1FB0F, U+1FB2D, U+1FB1E

Top     █· → ██ → ·█ → ··
        ··   ··   ··   ··
        ··   ··   ··   ··

Middle  ·· → ·· → ·· → ··
        █·   ██   ·█   ··
        ··   ··   ··   ··

Bottom  ·· → ·· → ·· → ··
        ··   ··   ··   ··
        █·   ██   ·█   ··
```

Vertical line variants (top edge → full column → bottom edge → empty):

```text
Left   🬀 → 🬄 → ▌ → 🬓 → 🬏 → ⠀
Right  🬁 → 🬉 → ▐ → 🬦 → 🬞 → ⠀

Left   █· → █· → █· → ·· → ·· → ··
       ··   █·   █·   █·   ··   ··
       ··   ··   █·   █·   █·   ··

Right  ·█ → ·█ → ·█ → ·· → ·· → ··
       ··   ·█   ·█   ·█   ··   ··
       ··   ··   ·█   ·█   ·█   ··
```

Verify the Unicode assignments and rendering in supported terminals before finalizing the mapping. Preserve the existing Braille and half-block modes.

## 3. Implementation & Verification Plan
### Goal
Evaluate a connected sextant-based Snake rendering mode using the five straight-line variants and one-pixel animation shown above; stop and report if blocked on missing user input or denied permission.

### Acceptance Criteria
- [ ] Verify glyphs and render the three horizontal and two vertical entry-through-exit sequences shown above.
- [ ] Extend the verified primitives to connected turns and one-pixel tail animation.
- [ ] Compare continuity, apparent thickness, and animation granularity with the Braille and half-block modes.
- [ ] Record terminal compatibility findings and recommend whether to add sextants as a selectable mode.
