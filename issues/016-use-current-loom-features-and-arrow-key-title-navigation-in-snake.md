# 016 — Use current Loom features and arrow key title navigation in Snake

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: Snake UI; current Loom widget catalog

---

## 1. Problem & Motivation
Snake should make use of relevant capabilities in the current Loom module and
provide keyboard navigation in its title screen. The current title choices are
number-oriented; players should be able to move through choices with the arrow
keys and confirm a selection.

## 2. Technical Specification / Findings
The project workspace includes `../loom`. Its current widget catalog includes
input widgets such as `Choice`, layout widgets such as `Frame` and `Tabs`, and
display widgets such as `StyledRows`. Review the live Loom API when implementing
this issue and use the widgets that fit Snake's existing screens. Which widgets
are a good fit beyond title-screen navigation remains to be determined from the
current game UI and Loom APIs.

## 3. Implementation & Verification Plan
/goal Update Snake to use suitable capabilities from the current Loom module
and make title-screen choices navigable with arrow keys and confirmable without
requiring numeric selection; verify keyboard behavior and existing game flows,
or stop and report if a Loom API limitation or user decision blocks completion.

- Review the current Snake UI and Loom widget APIs, then adopt relevant widgets
  where they improve the existing interface.
- Let players move between title-screen choices with up/down arrows and confirm
  the highlighted choice; keep numeric shortcuts if they remain useful.
- Verify title-screen navigation, selection, and existing gameplay entry flows.
