# Security policy

## Supported versions

Before the first release, `v0.1.0`, only the latest code on the `main` branch is supported. After
it, the latest release is.

| Version                        | Supported |
| ------------------------------ | --------- |
| `main` (before `v0.1.0`)       | Yes       |
| Latest release (from `v0.1.0`) | Yes       |
| Older releases                 | No        |

After `v0.1.0`, fixes go into a new release rather than into older ones.

## Reporting a vulnerability

Please **don't** open a public issue, pull request or discussion about a security problem.

Report it privately through GitHub's private vulnerability reporting:

1. Go to the repository's **Security** tab.
2. Choose **Report a vulnerability**.
3. Describe the problem, the affected version or commit, your operating system, and the steps to
   reproduce it.

Direct link: <https://github.com/AloysiousOrbegoso/camsweep/security/advisories/new>

Please remove personal information (MAC addresses, network names, IP addresses) from anything you
attach.

## What to expect

- We aim to acknowledge your report within 7 days.
- We will keep you updated while we investigate and fix it, and agree a disclosure date with you.
- We are happy to credit you in the advisory, unless you prefer not to be named.

CamSweep is maintained by volunteers, so please allow reasonable time for a fix.

## Scope

Examples of what we want to hear about:

- CamSweep sending any data off the device
- CamSweep contacting addresses outside the local subnet
- crashes or unsafe behaviour caused by malicious replies from devices on the network
- weaknesses in how releases are built or distributed

Reports about third-party cameras or other devices belong with their makers, not here.
