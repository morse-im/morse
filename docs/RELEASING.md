# Releasing

MORSE uses [GoReleaser](https://goreleaser.com/) and GitHub Actions. A release is a Git tag
plus a workflow run; no local build is required.

## Versioning

Tags follow Semantic Versioning: `vMAJOR.MINOR.PATCH`. Pre-release tags such as
`v0.1.0-rc.1` are marked as pre-releases by GoReleaser.

## Cutting a release

1. Make sure `main` is green in CI and CodeQL.
2. Create and push an annotated tag:

   ```sh
   git tag -a v0.1.0 -m "MORSE v0.1.0"
   git push origin v0.1.0
   ```

3. The **Release** workflow verifies generated files, licenses and assets, generates a
   third-party notice bundle, builds the binaries with `-trimpath` and `-buildvcs=false`, and
   publishes a GitHub Release with:

   - Windows amd64 zip archive (Windows arm64 is excluded until Prism ships arm64 DLLs);
   - Linux amd64 and arm64 tar.gz archives;
   - macOS amd64 and arm64 tar.gz archives;
   - `THIRD_PARTY_LICENSES.txt`;
   - `checksums.txt`;
   - a source archive;
   - release notes generated from commits.

4. Verify the release page and the checksums.

## Manual snapshot

Run the **Release** workflow with `workflow_dispatch` to build a snapshot without publishing a
release. The archives are uploaded as the `morse-snapshot` workflow artifact.

## Local dry run

Install GoReleaser v2 and run:

```sh
go tool templ generate
goreleaser release --snapshot --clean
```

The output is written to `dist/`, which is ignored by git.

## Signing and notarization

The current release pipeline does not sign Windows executables or notarize macOS builds. This is
planned before 1.0. Until then, verify `checksums.txt` and build from source if in doubt.

## Source and license

Every release is built from a tagged commit in this repository. MORSE is GPL-3.0; the complete
corresponding source is the tagged repository plus the generated templ files committed to it.
