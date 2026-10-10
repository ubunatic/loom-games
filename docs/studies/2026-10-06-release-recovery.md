# Loom Games v0.1.5 Release Recovery

## Summary

The `v0.1.5` tag and version-bump commit were created and pushed, but the initial
`harnez release` stopped because the repository had no release artifact setup. A plain
`harnez release --continue` did not fix that: with neither `.goreleaser.yaml` nor
`--build-cmd`, Harnez skipped building, then failed because it had no `dist/` directory
to publish.

The durable fix was a committed GoReleaser configuration, not a command-line build
workaround. With the configuration in place, `harnez release --continue` built, signed,
and published the release successfully.

## Root Cause

The repository already had the `version.yaml` and Makefile `release` target, but lacked
`.goreleaser.yaml` and a `make dist` target. The release lifecycle therefore advanced
through version/tag/push steps without producing publishable artifacts. `--continue`
resumes the existing version/tag; it does not infer how to build the project.

This is an important distinction in recovery: retrying the same continuation command
without adding a supported build setup repeats the artifact failure. A release command
must have a committed, repeatable build definition before invoking the publishing flow.

## Release Setup Added

`.goreleaser.yaml` configures GoReleaser v2 to build both `snake` and `loom-doom` for
Linux amd64, package the executables and Doom support files into a tarball, and create
`dist/SHA256SUMS`. GoReleaser validation and a snapshot build verified that the
configuration produces both binaries, the archive, and checksums. `/dist/` is ignored
by Git.

Harnez remains responsible for minisign signing, pushing, and Forgejo/Codeberg release
publication. No `--build-cmd` override is needed for normal or resumed releases.

## Recovery and Outcome

After the release configuration was present, the owner ran:

```bash
harnez release --continue
```

It built the archive, signed `dist/SHA256SUMS`, and published three assets to the
existing `v0.1.5` release: the tarball, checksum file, and minisign signature. The
command reported `Release v0.1.5 completed successfully!`.

For future versions, use the project's standard `make release` target. If a release has
already created its version/tag but failed later in the pipeline, add/fix the committed
release setup first, then resume with `harnez release --continue` rather than starting a
new version bump.

## Process Learnings

- Check the repository's release setup before treating `--continue` as a repair; it
  resumes state but does not supply a build recipe.
- `harnez release --help` describes the lifecycle, but the decisive diagnostic was the
  run output explicitly saying that GoReleaser and a custom build command were both
  absent, so building was skipped.
- The first proposed recovery path was a one-off build command. That would have gotten
  artifacts into `dist/`, but would not have made the project's regular release command
  dependable. The correct durable change was repository-level GoReleaser configuration.
- Validate release configuration and run a snapshot build before allowing a real release
  to publish. A snapshot check here caught a deprecated GoReleaser config property, which
  was removed before the successful continuation.
- The published release succeeded while the newly added release setup was still
  uncommitted locally. That made this recovery effective, but not reproducible from the
  pushed commit at the time of publication. Commit the setup so subsequent releases use
  the same tested configuration from version control.
