# Releasing

Pushing a `v*` tag builds a **draft** release with attestations and signatures.
[`release.yml`](../.github/workflows/release.yml) does the work. It never publishes. You review
the draft and publish it by hand.

## Steps

1. Set `info.productVersion` in [`app/wails.json`](../app/wails.json), and merge that to `main`.
2. Tag the merged commit and push the tag. The tag must be `v` plus that version, optionally with a
   suffix such as `-rc.1`, or the workflow stops.

   ```sh
   git tag v0.1.0
   git push origin v0.1.0
   ```

3. The workflow then:
   - builds the command-line archives with GoReleaser and creates a **draft** release
   - builds the desktop app on Windows, macOS and Linux
   - `attest`: after every build succeeded, writes `checksums-app.txt`, creates a build provenance
     attestation for the checksum files, the CLI archives and the desktop archives, and signs both
     checksum files with keyless cosign (`checksums.txt.sigstore.json`,
     `checksums-app.txt.sigstore.json`)
   - attaches the apps, `checksums-app.txt` and the signature bundles to the draft

   Only the `attest` job has `id-token: write` and `attestations: write`. The build jobs do not.
4. Review the draft on GitHub: the file list, the checksums and the release notes. Run the
   verification below on a download or two.
5. Publish the draft in the GitHub UI, or with `gh release edit <tag> --draft=false`.

If a job fails, the release stays a draft. Fix the cause, then re-run the failed jobs, or delete the
draft and the tag and start again.

Releases are marked as **pre-releases** (including `-rc.N` tags) while the scoring has only been
checked against modeled devices. Change `prerelease` in [`.goreleaser.yaml`](../.goreleaser.yaml)
when that changes.

All third-party actions are pinned to a full commit SHA with the version in a comment. To update
one, look up the new tag's commit with `gh api repos/<owner>/<repo>/commits/<tag> --jq .sha`.

## Verifying a release

Needs the [GitHub CLI](https://cli.github.com). Check the attestation of any downloaded file:

```sh
gh attestation verify camsweep_0.1.0_linux_amd64.tar.gz --repo AloysiousOrbegoso/camsweep
```

To check a download against the checksums, verify `checksums.txt` (and `checksums-app.txt` for the
desktop apps) the same way, then compare:

```sh
gh attestation verify checksums.txt --repo AloysiousOrbegoso/camsweep
sha256sum --ignore-missing -c checksums.txt
```

The cosign bundle is an independent check. It needs [cosign](https://github.com/sigstore/cosign):

```sh
cosign verify-blob checksums.txt --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github.com/AloysiousOrbegoso/camsweep/\.github/workflows/release\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## Dry run

A pull request that touches the release setup, or a manual run of the workflow, builds everything
without attesting or publishing. The files are attached to the workflow run. It does not exercise
the `attest` or attach steps.

## Signing

Builds are unsigned on Windows. On macOS the app is ad-hoc signed, which does not satisfy
Gatekeeper.

To sign and notarize the macOS app, add these repository secrets. This path has never been run.

| Secret | Value |
|---|---|
| `MACOS_CERTIFICATE` | Developer ID Application certificate, `.p12`, base64-encoded |
| `MACOS_CERTIFICATE_PASSWORD` | Password of the `.p12` |
| `MACOS_SIGN_IDENTITY` | For example `Developer ID Application: Name (TEAMID)` |
| `APPLE_ID` | Apple account used for notarization |
| `APPLE_TEAM_ID` | Developer team ID |
| `APPLE_APP_PASSWORD` | App-specific password for that account |

The command-line binaries are not code-signed. They are covered by the attestations and the
cosign signature of `checksums.txt`, which prove where they were built, not who wrote them.
