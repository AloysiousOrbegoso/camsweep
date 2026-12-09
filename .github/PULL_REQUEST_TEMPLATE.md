## What this changes

<!-- A short description of the change and why it is needed. Link the issue it fixes, e.g. "Fixes #12". -->

## How it was tested

<!-- Which OS you ran it on, and how. Say if any OS-specific code was not tested on that OS. -->

## Checklist

- [ ] `gofmt -l .` prints nothing
- [ ] `go vet ./...` passes
- [ ] `staticcheck ./...` passes
- [ ] `go test ./...` passes
- [ ] Tests are added or updated for changed behaviour
- [ ] OS-specific code I could not run on that OS is marked `// TODO(verify on <os>)`
- [ ] New fixtures in `testdata/` have MAC addresses, SSIDs, IPs, serials and locations removed
- [ ] User-facing text is plain, calm and never claims certainty
- [ ] The change stays within the hard limits: no logins, no default passwords, no video streams, no attacks, no data sent off the device
- [ ] README or docs are updated if behaviour changed
