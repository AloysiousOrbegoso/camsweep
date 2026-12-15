# Releasing

Pushing a `v*` tag publishes a release. [`release.yml`](../.github/workflows/release.yml) does the
work.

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
   - attaches the apps and publishes the release, only if every build succeeded

If a job fails, the release stays a draft. Fix the cause, then re-run the failed jobs, or delete the
draft and the tag and start again.

Releases are marked as **pre-releases** while the scoring has only been checked against modeled devices. Change
`prerelease` in [`.goreleaser.yaml`](../.goreleaser.yaml) when that changes.

## Dry run

A pull request that touches the release setup, or a manual run of the workflow, builds everything
without publishing. The files are attached to the workflow run. It does not exercise the
publishing steps.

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

The command-line binaries are not signed by this workflow.
