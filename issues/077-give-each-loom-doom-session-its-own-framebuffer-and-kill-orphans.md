# 077 — Give each loom-doom session its own framebuffer and terminate orphans

**Status**: Implemented (see follow-up note on upstream `goom`)
**Priority**: P1 (High)
**Severity**: Major
**Category**: Bug
**Related**: [058](058-zero-full-shm-header-and-guard-fd.md), [075](075-building-loom-doom-rewrites-the-tracked-doom-capture-binary.md), [LoomDoom](../docs/LoomDoom.md), `internal/doom/shm.go`, `internal/doom/session.go`, `internal/doom/runner.go`, `internal/doom/capture.go`, `cmd/loom-doom/main.go`, `doom/shim/loomdoom_shim.c`, `doom/capture/loomdoom_capture.c`

---

## 1. Problem & Motivation
Every `loom-doom` session wrote frames to the same POSIX shared memory object
`/dev/shm/loom_doom_shm`. A second `loom-doom` instance, or an orphaned
`loom-doom engine` left behind after its parent was killed with `SIGKILL`, therefore
flashed its frames into the running game. In the field an orphaned `loom-doom engine`
ran for 24 minutes at 116% CPU and painted its title screen inside the owner's game.

## 2. Technical Solution
### Per-session framebuffer (`LOOM_DOOM_FRAME_SHM`)
- `internal/doom/shm.go`: `createFrameBuffer` creates a unique mode-`0600` file
  `loom_doom_frame_*` under `/dev/shm` and holds `flock(LOCK_EX|LOCK_NB)` for the
  session's lifetime. `RunSession` passes its path via `LOOM_DOOM_FRAME_SHM`, reads
  frames from that file, and closes/removes it on normal exit and start failure.
- `doom/shim/loomdoom_shim.c`: `open_frame_shm` reads `LOOM_DOOM_FRAME_SHM`, validates
  that it is an absolute path under 4096 bytes with no `/../` or trailing `/..`, opens
  with `O_CREAT|O_RDWR|O_CLOEXEC|O_NOFOLLOW` mode `0600`, guards against stdio fd `< 3`
  with `F_DUPFD_CLOEXEC`, and requires `S_ISREG`. Invalid values fail without falling
  back to `SHM_NAME`. The fixed `/loom_doom_shm` name is kept only when
  `LOOM_DOOM_FRAME_SHM` is unset or empty.
- `goom` engine (`internal/doom/shm.go`, `internal/doom/session.go`,
  `internal/doom/runner.go`, `cmd/loom-doom/main.go`): The external module
  `github.com/ubunatic/goom@v0.0.0-20261227142454-5d4da1929f3a` hardcodes
  `framePath = "/dev/shm/loom_doom_shm"` in `engine/host.go:19`. Rather than using
  user/mount namespaces (blocked in many containers and fails if the mount target is
  missing), `goom` sessions use `/dev/shm/loom_doom_shm` guarded by an exclusive
  non-blocking `flock` on a separate mode-`0600` lock file
  `/dev/shm/loom_doom_shm.lock` opened with `O_NOFOLLOW|O_CLOEXEC` (never deleted).
  - If held, `loom-doom` retries for up to 3 seconds before refusing with:
    `another loom-doom game with the built-in goom engine is running, close it first or use another engine`.
  - The same open lock file description is inherited by the `loom-doom engine`
    subprocess via `cmd.ExtraFiles` (`LOOM_DOOM_FRAME_LOCK_FD=4`) and marked
    close-on-exec inside `engine`, so an orphaned `goom` engine still blocks a new
    game until it exits.
  - Once the lock is held, `invalidateSHMSequence` clears the header on the fixed
    path (tolerating a missing file on a fresh machine).
  - **Follow-up**: Once upstream `goom` honours `LOOM_DOOM_FRAME_SHM`, `goom`
    sessions can switch to the same per-session `loom_doom_frame_*` buffer as
    Chocolate Doom and drop `loom_doom_shm.lock`.

### Orphan prevention (`LOOM_DOOM_PARENT_FD`)
- Pipe EOF via `cmd.ExtraFiles` (fd 3, `LOOM_DOOM_PARENT_FD=3`) is used instead of
  `SysProcAttr.Pdeathsig`. On Linux, `Pdeathsig` is bound to the spawning OS thread
  rather than the parent process, which can fire spuriously in Go unless a thread is
  locked. A pipe whose write end is held exclusively by the parent process delivers
  an unambiguous EOF when the parent dies for any reason, including `SIGKILL`, with
  zero polling CPU when blocked on `read`.
- `doom/shim/loomdoom_shim.c`: detached watcher pthread blocks on `read(fd, ...)`,
  sends `SIGTERM` to self on EOF, sleeps 200 ms, then calls `_exit(0)`.
- `doom/capture/loomdoom_capture.c`: polls `g_parent_fd` (`poll(..., 0)`) in both
  SDL3 and SDL2 loops and exits cleanly on `POLLHUP|POLLERR|POLLNVAL` or zero-byte read.
- `cmd/loom-doom/main.go` + `internal/doom/runner.go`: `StartParentWatcher` runs a
  goroutine blocking on `syscall.Read(fd, ...)`; on EOF it sends `SIGTERM`, sleeps
  500 ms, then calls `os.Exit(0)`.

### Stale leftover cleanup
- `cleanupStaleFrameBuffers` runs when creating a new session framebuffer and removes
  only `loom_doom_frame_*` files that are regular files, owned by the current euid,
  at least 10 seconds old, unlocked under `flock(LOCK_EX|LOCK_NB)`, and still matching
  the same inode/device after opening.
- `loom_doom_input_*` is intentionally left alone because older binaries do not flock
  it, so age alone cannot prove no running process uses it.
- `/dev/shm/loom_doom_shm` is never deleted.

### Embedded helpers & fixed-name references
- Rebuilt `internal/doom/libloomdoom.so`, `internal/doom/doom-capture`, and
  `internal/doom/helpers.sha256` via `make refresh-doom-helpers` and verified with
  `make check-doom-helpers`.
- Other fixed-name references left intact as fallback/probe/doc references:
  `doom/shim/verify_capture.sh:5`, `probes/041/probe-b/cmd/ground-truth/main.go:22`,
  `probes/041/probe-b/cmd/frame-dump/main.go:19`, `docs/InputCapture.md`,
  `docs/ContainerInstall.md`, and `docs/studies/2026-10-06-container-and-native-capture-research.md`.

## 3. Verification
Unit tests in `internal/doom/isolation_test.go`:
- `TestTwoSessionsGetDistinctFrameBuffers`
- `TestSessionRemovesFrameBufferOnEngineStartFailure`
- `TestRunnerPassesParentDeathPipe`
- `TestParentSIGKILLTerminatesChild`
- `TestShimFrameSHMAndValidation`
- `TestShimParentWatcherExitsOnPipeEOF`
- `TestCaptureParentWatcherDetectsPipeEOF`
- `TestGoomParentWatcherExitsOnPipeEOF`
- `TestGoomLockRefusesSecondSession`
- `TestGoomLockReleasedOnNormalEndAndStartError`
- `TestGoomLockHeldByOrphanAfterParentSIGKILL`
- `TestGoomMissingSharedFileWorks`
- `TestCleanupStaleFrameBuffers`
