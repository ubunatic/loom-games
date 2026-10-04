---
title: Google Jules performance work across Cati and Loom Games
---

# Google Jules performance work across Cati and Loom Games

Git history records performance contributions from Google Jules
(`google-labs-jules[bot]`) across Cati and Loom Games. In the six-week window
reviewed on 2026-10-05, the author has 31 commits in Cati, 4 in Loom Games, 6
in Loom, and 5 in Harnez. These counts are from `git log` author records; they
describe commits, not independently verified pull-request counts.

In Cati, commit `4f60bf2` optimizes 2×3 and sextant rendering paths. In
Loom Games, `904ce69` adds incremental row rendering, `2abc2bd` adds full
incremental handling for offscreen cells, `f4cbe2c` improves `scaleFrame`
downsampling, and `0ab8d37` adds a sextant fast path. Cati commits `7639210`
and `31ab67c` add tests around the work.

This work contributes to making Doom playable in terminal emulators: the
rendering pipeline has to process frames quickly enough to keep gameplay
responsive. The repository history shows how a cloud coding agent contributed
patches that were reviewed and integrated into the projects. It complements
the local agent workflows described in the Cati and Loom Games studies.
