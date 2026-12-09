# Contributing to CamSweep

Thanks for helping. CamSweep is used by people who may be anxious about their privacy, so we care
about two things above all: being honest about what the tool can see, and staying passive and
lawful. Please read the [hard limits](#hard-limits) before you start.

By taking part you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Ways to help

- **Report a bug** with the bug report form.
- **Report a device** that CamSweep missed or wrongly flagged, with the device report form. These
  reports are how the detection rules improve.
- **Suggest a feature** with the feature request form.
- **Send a pull request.** For anything bigger than a small fix, please open an issue first so we
  can agree on the approach.

Security problems go through private reporting instead. See [SECURITY.md](SECURITY.md).

## Development setup

1. Install Go. The required version is the `go` line in [`go.mod`](go.mod).
2. Clone the repository and build:

   ```
   git clone https://github.com/AloysiousOrbegoso/camsweep.git
   cd camsweep
   go build ./cmd/camsweep
   ```

3. Install staticcheck (CI uses the latest release):

   ```
   go install honnef.co/go/tools/cmd/staticcheck@latest
   ```

## Before you open a pull request

Run these from the repository root. CI runs the same checks on Linux, macOS and Windows.

```
gofmt -l .
go vet ./...
staticcheck ./...
go test ./...
```

`gofmt -l .` must print nothing. If it lists files, run `gofmt -w .` and commit the result.

CI also runs `govulncheck ./...`. You can run it locally with
`go install golang.org/x/vuln/cmd/govulncheck@latest`.

## Code conventions

### Platform-specific code

Code that differs between operating systems lives in files with an OS suffix, so Go picks the right
one at build time:

- `_linux.go`, `_darwin.go` (macOS) and `_windows.go` for each supported OS
- `_other.go` for everything else, with a build constraint such as
  `//go:build !linux && !darwin && !windows`. It should return a clear "not supported on this OS"
  error rather than guess.

Keep parsing separate from running commands. For example, `internal/arp/parse.go` parses text and
is tested on every OS with fixtures, while `arp_linux.go` and friends only collect the text.

### Code you could not test on a real machine

If you write or change OS-specific code that you could not run on that OS, mark it with a comment
using the Go OS name:

```go
// TODO(verify on darwin)
```

Use `linux`, `darwin` or `windows`. Mention it in your pull request so someone with that OS can
check it.

### Test fixtures

Captured command output and device responses go in [`testdata/`](testdata/), in a folder named
after the package that uses them (for example `testdata/arp/`).

**Remove personal information before you commit a capture.** Replace real MAC addresses, network
names (SSIDs), serial numbers, IP addresses that could identify a place, hostnames and locations
with made-up values. Keep the format exactly as the tool printed it.

### Wording

Messages shown to users should be plain, calm and short. Never claim certainty: say "nothing found
on the parts of the network we could see", not "no cameras here". Use British spelling to match the
rest of the project.

## Hard limits

CamSweep is passive. Pull requests that cross these lines will not be merged, however they are
framed:

- **No logins.** Never log in to a device or service, with any credentials.
- **No default or guessed passwords.** Not even to "check" whether a device is a camera.
- **No video or audio streams.** Never open, record or display a stream. Reading a protocol banner
  or an `OPTIONS` reply is fine; requesting media is not.
- **No attacks.** No exploits, deauthentication, jamming, flooding or anything that could disrupt
  a device or network.
- **No data off the device.** No telemetry, analytics, crash reporting, cloud lookups or update
  checks. Everything CamSweep needs is bundled with it.
- **Local subnet only.** Never scan beyond the network the user is connected to, and never join
  networks the user hasn't joined.

## Commits and pull requests

- Keep each pull request focused on one change.
- Write commit messages that say what changed and why, in the present tense.
- Fill in the pull request checklist.
- Add or update tests for behaviour you change.

## Licence

By contributing, you agree that your contributions are licensed under the [MIT Licence](LICENSE).
