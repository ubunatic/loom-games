# 047 — Support the Doom shareware IWAD (doom1.wad): fetch, verify, select

**Status**: Closed — doom1 shareware IWAD: --wad doom1, wad fetch (size+SHA-1 verified), wad list, spec-driven; user verified live
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: 041-046 (game hooks: the original Doom status bar is their reference), Roadmap "Automated IWAD / Asset Downloader"

---

/goal loom-doom plays the original Doom shareware episode: `loom-doom --wad doom1` starts it, `loom-doom wad fetch
doom1` downloads and checks the file, and the known IWADs live in the spec; with tests; or stop and report when
blocked on a user decision.

## 1. Problem & Motivation
Only Freedoom is installed (`/usr/share/doom/freedoom*.wad`, Fedora package). The user wants the original Doom 1
shareware IWAD (episode 1, freely redistributable), also as the reference for the game-hook work (041-046).
`--wad <file>` exists (`internal/doom/runner.go`, passes `-iwad`) but takes only a path; there is no download,
no checksum check and no short name.

## 2. Technical Specification / Findings
- Source (user link): https://www.wad-archive.com/wad/5b2e249b9c5133ec987b3ea77596381dc0d6bc1d is an HTML page
  with ads. The direct file is
  `https://archive.org/download/wadarchive/DATA/5b.zip/5b%2F2e249b9c5133ec987b3ea77596381dc0d6bc1d%2F5b2e249b9c5133ec987b3ea77596381dc0d6bc1d.wad.gz`
  (gzip). Host check 2026-10-01: unpacked 4196020 bytes, magic `IWAD`, SHA-1
  `5b2e249b9c5133ec987b3ea77596381dc0d6bc1d` (Doom shareware v1.9).
- Host installed it once by hand to `~/.local/share/games/doom/doom1.wad` (XDG data dir that Chocolate Doom
  searches for IWADs). Verify whether Chocolate Doom now picks it over Freedoom without `-iwad`; loom-doom must
  not depend on that order and passes `-iwad` explicitly.
- Spec-driven (`docs/Spec.md`): known IWADs in `spec/doom.yaml` (name, file name, SHA-1, size, URL, gzip flag),
  schema-validated; no copy of these values in Go.

## 3. Implementation & Verification Plan
- `--wad` accepts a path or a known name (`doom1`, `freedoom1`, `freedoom2`); a name resolves to the first existing
  file in `$DOOMWADDIR`, `~/.local/share/games/doom`, `/usr/share/games/doom`, `/usr/share/doom`. Unknown name or
  missing file: clear error naming the fetch command. Shell completion offers the names.
- `loom-doom wad fetch <name>`: download (gunzip if flagged) to a temp file, check size and SHA-1, then move to
  `~/.local/share/games/doom/<file>`; wrong hash leaves nothing behind. `loom-doom wad list` shows known IWADs and
  where each is installed.
- Tests without network: `httptest` server for fetch (good file, wrong hash, gzip), resolver on temp dirs, spec
  validation. Docs: `docs/LoomDoom.md`, help text.
- Live check (user): `loom-doom --wad doom1` shows the original title screen and E1M1.

## 4. Progress
- M1 delivered (`8dea7c9`, IWAD names, fetch and list): spec `iwads` list (doom1 with URL/SHA-1/size/gzip,
  freedoom1/2 local only), `--wad` resolves names (values with `/` or `.wad` stay paths), `wad fetch` verifies
  size and SHA-1 in a temp file before rename, `wad list`, completion, docs, httptest tests. Host quota run passed.
  Host live checks of the installed binary: `wad list` finds doom1 and both Freedooms; a real `wad fetch doom1`
  into a scratch HOME produced SHA-1 `5b2e249b...`; unknown name and Freedoom fetch give clear errors.
  Awaiting user live check: `loom-doom --wad doom1`.
