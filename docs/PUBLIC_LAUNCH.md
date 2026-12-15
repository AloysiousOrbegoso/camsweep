# Public launch runbook

An ordered checklist for the day CamSweep goes from private to public. Every step has a command, a
way to check it worked, and a way to undo it. The visibility flip is the last step on purpose.

Nothing in this file has been run. It was written against the repository's real state on
2026-12-16 (see [State when this was written](#state-when-this-was-written)). Re-run the checks in
that section on flip day, because the repository may have changed.

All commands are PowerShell. They need `gh` signed in as the repository owner.

```powershell
$repo = 'AloysiousOrbegoso/camsweep'
$api  = "repos/$repo"
```

Paste that into the PowerShell window first; every later block uses `$repo` and `$api`.

## Things that need the owner's say-so

These change what the public sees, or can't be cleanly undone. Don't run them on someone else's
word, including this file's:

- Step 12, going public.
- Deleting or publishing any release or tag.
- Rewriting history or force-pushing, in case the history scan finds something.

## State when this was written

Read-only `gh api` calls on 2026-12-16:

| Item | Found |
| --- | --- |
| Visibility | `private` |
| Default branch | `main` |
| Rulesets | 0 |
| Classic protection on `main` | Required checks `test (ubuntu-latest)`, `test (macos-latest)`, `test (windows-latest)`, `govulncheck` (all from app 15368, GitHub Actions); `strict` off; no required reviews; admins not enforced; force-push and deletion off |
| Delete branch on merge | off |
| Wiki | on |
| Discussions | off |
| Homepage | empty |
| Dependabot alerts | off (`vulnerability-alerts` returns 404) |
| Dependabot security updates | off (`enabled: false`) |
| Secret scanning, push protection | not reported (`security_and_analysis` is null on a private repo) |
| Private vulnerability reporting | not available (`private-vulnerability-reporting` returns 404) |
| Dependabot version updates | configured in `.github/dependabot.yml` (gomod, github-actions, weekly) |
| Workflows | `ci.yml`, `release.yml` |
| Releases | `v0.1.0-rc.1` exists twice: one published pre-release and one draft, both on `main` with 11 assets. There is no rc.2 yet. |
| Collaborators | only the owner |

Two things in that table matter on the day:

- The published `v0.1.0-rc.1` pre-release becomes visible to everyone the moment the repository is
  public. Decide before the flip whether that is what you want (pre-flight item 5).
- On a private repository, secret scanning and push protection are usually not available without
  GitHub Advanced Security, and private vulnerability reporting returned 404. So Steps 2 and 3
  may only work after the flip. They are written so you try them in order and, if GitHub refuses,
  run them again in Step 13 straight after the flip.

## Pre-flight checklist

Don't start until every box is ticked.

- [ ] **1. History scan is clean.** The secret scan of the full git history has been run and any
      finding dealt with. If it found something, that needs the owner's decision (rotate the
      credential; only then consider rewriting history).
- [ ] **2. Author-name decision made.** Commits carry author names and emails forever once public.
      Check what is in there and decide whether it is acceptable:
      ```powershell
      git log --all --format='%an <%ae>' | Sort-Object -Unique
      ```
      Changing it means rewriting history, which is the owner's call and has to happen before the
      flip, not after.
- [ ] **3. README updated** for a public audience (what it is, install, limitations, security
      contact), with no private links or local paths.
- [ ] **4. `main` is green** and the working tree you are launching from is clean:
      ```powershell
      gh run list --repo $repo --branch main --limit 3
      ```
- [ ] **5. Release state verified.** The release that will go with the launch (the rc.2 or later)
      exists as a **draft**, and its assets and notes are right. Also decide what happens to the
      already-published `v0.1.0-rc.1` pre-release:
      ```powershell
      gh release list --repo $repo --limit 10
      gh api "$api/releases" --jq '.[] | [.tag_name,.draft,.prerelease,(.assets|length)] | @tsv'
      ```
      Publishing the draft is a separate decision from flipping visibility. Don't publish it as
      part of this runbook.
- [ ] **6. `SECURITY.md` link is right.** It points at
      `https://github.com/AloysiousOrbegoso/camsweep/security/advisories/new`, which only works
      once Step 3 is done and the repository is public.
- [ ] **7. Social preview image is ready** (1280x640 PNG or JPG, under 1 MB). See Step 10.
- [ ] **8. You know how to undo the flip.** Read Step 12's rollback note.

## Part 1: settings that work while private

### Step 1. Dependabot alerts and security updates

Version updates are already configured in `.github/dependabot.yml`. This turns on the alerts and
the automatic security pull requests.

```powershell
gh api -X PUT "$api/vulnerability-alerts"
gh api -X PUT "$api/automated-security-fixes"
```

Verify:

```powershell
gh api -i "$api/vulnerability-alerts" | Select-Object -First 1   # HTTP/2.0 204 No Content
gh api "$api/automated-security-fixes"                           # {"enabled":true,"paused":false}
```

Rollback:

```powershell
gh api -X DELETE "$api/automated-security-fixes"
gh api -X DELETE "$api/vulnerability-alerts"
```

### Step 2. Secret scanning and push protection

Try it now. On a private repository without Advanced Security GitHub is expected to refuse
(HTTP 422); if so, skip to Step 13 and run it after the flip.

```powershell
@'
{
  "security_and_analysis": {
    "secret_scanning": { "status": "enabled" },
    "secret_scanning_push_protection": { "status": "enabled" }
  }
}
'@ | gh api -X PATCH $api --input -
```

Verify:

```powershell
gh api $api --jq '.security_and_analysis | {ss: .secret_scanning.status, pp: .secret_scanning_push_protection.status}'
```

Rollback: the same call with `"disabled"` in both places.

### Step 3. Private vulnerability reporting

Needed for the `SECURITY.md` link to work. Like Step 2, it may only be settable once the
repository is public (the endpoint returned 404 while private). Try it; if it fails, do it in
Step 13.

```powershell
gh api -X PUT "$api/private-vulnerability-reporting"
```

Verify:

```powershell
gh api "$api/private-vulnerability-reporting"    # {"enabled":true}
```

Rollback: `gh api -X DELETE "$api/private-vulnerability-reporting"`.

### Step 4. Repository ruleset for `main`

This replaces the classic branch protection. OpenSSF Scorecard reads rulesets well and reads
bypass actors strictly, so the ruleset has **no bypass actors**.

What it enforces on the default branch:

- Changes only through a pull request (0 required approvals, because there is one maintainer and
  GitHub doesn't let you approve your own pull request; raise it when there are more).
- Required checks `test (ubuntu-latest)`, `test (macos-latest)`, `test (windows-latest)` and
  `govulncheck`, pinned to GitHub Actions (integration id 15368, the same app the classic
  protection uses).
- Force-pushes blocked, deletion blocked.
- No bypass, so the owner can't push straight to `main` either. Everything goes through a pull
  request.

Don't add a gitleaks or Scorecard check here until that workflow has merged and run once on
`main`, or every pull request will wait forever for a check that never reports. If a job in
`ci.yml` has been renamed, the names below must change to match.

Save the JSON, then create the ruleset:

```powershell
$ruleset = Join-Path $env:TEMP 'camsweep-main-ruleset.json'
@'
{
  "name": "main",
  "target": "branch",
  "enforcement": "active",
  "bypass_actors": [],
  "conditions": {
    "ref_name": {
      "include": ["~DEFAULT_BRANCH"],
      "exclude": []
    }
  },
  "rules": [
    { "type": "deletion" },
    { "type": "non_fast_forward" },
    {
      "type": "pull_request",
      "parameters": {
        "required_approving_review_count": 0,
        "dismiss_stale_reviews_on_push": false,
        "require_code_owner_review": false,
        "require_last_push_approval": false,
        "required_review_thread_resolution": false,
        "allowed_merge_methods": ["merge", "squash", "rebase"]
      }
    },
    {
      "type": "required_status_checks",
      "parameters": {
        "strict_required_status_checks_policy": false,
        "do_not_enforce_on_create": false,
        "required_status_checks": [
          { "context": "test (ubuntu-latest)",  "integration_id": 15368 },
          { "context": "test (macos-latest)",   "integration_id": 15368 },
          { "context": "test (windows-latest)", "integration_id": 15368 },
          { "context": "govulncheck",           "integration_id": 15368 }
        ]
      }
    }
  ]
}
'@ | Set-Content -Path $ruleset -Encoding ascii

gh api -X POST "$api/rulesets" --input $ruleset
```

Verify:

```powershell
gh api "$api/rulesets" --jq '.[] | [.id,.name,.enforcement] | @tsv'
$rid = gh api "$api/rulesets" --jq '.[] | select(.name=="main") | .id'
gh api "$api/rulesets/$rid" --jq '{bypass: .bypass_actors, rules: [.rules[].type]}'
gh api "$api/rules/branches/main" --jq '[.[].type]'
```

You should see `enforcement` `active`, `bypass` `[]`, and the rule types `deletion`,
`non_fast_forward`, `pull_request`, `required_status_checks`.

Then open a throwaway pull request and confirm the four checks are listed as required and that
`git push origin main` from a clone is refused.

Rollback: `gh api -X DELETE "$api/rulesets/$rid"`. Classic protection is still in place until
Step 5, so there is never a moment with no protection.

### Step 5. Remove the classic branch protection

Only after Step 4 is verified. First keep a copy, so it can be put back:

```powershell
gh api "$api/branches/main/protection" > (Join-Path $env:TEMP 'camsweep-classic-protection.json')
gh api -X DELETE "$api/branches/main/protection"
```

Verify:

```powershell
gh api "$api/branches/main/protection"     # HTTP 404 "Branch not protected" is the expected answer
gh api "$api/rules/branches/main" --jq '[.[].type]'   # the ruleset still applies
```

Rollback (puts back the same required checks, no reviews, no admin enforcement):

```powershell
@'
{
  "required_status_checks": {
    "strict": false,
    "checks": [
      { "context": "test (ubuntu-latest)",  "app_id": 15368 },
      { "context": "test (macos-latest)",   "app_id": 15368 },
      { "context": "test (windows-latest)", "app_id": 15368 },
      { "context": "govulncheck",           "app_id": 15368 }
    ]
  },
  "enforce_admins": false,
  "required_pull_request_reviews": null,
  "restrictions": null,
  "allow_force_pushes": false,
  "allow_deletions": false
}
'@ | gh api -X PUT "$api/branches/main/protection" --input -
```

### Step 6. Delete head branches after merge

```powershell
gh repo edit $repo --delete-branch-on-merge
```

Verify: `gh api $api --jq .delete_branch_on_merge` prints `true`.

Rollback: `gh repo edit $repo --delete-branch-on-merge=false`.

### Step 7. Turn the Wiki off

Documentation lives in `docs/`; an enabled but empty public wiki is an open edit surface for
nobody's benefit.

```powershell
gh repo edit $repo --enable-wiki=false
```

Verify: `gh api $api --jq .has_wiki` prints `false`.

Rollback: `gh repo edit $repo --enable-wiki=true`. Turning the wiki off doesn't delete its pages.

### Step 8. Homepage URL

Use the project's real landing page. If there isn't one, the repository URL or the releases page
is fine. Replace the placeholder first:

```powershell
$home_url = 'https://github.com/AloysiousOrbegoso/camsweep/releases'   # change me if there is a site
gh repo edit $repo --homepage $home_url
```

Verify: `gh api $api --jq .homepage`.

Rollback: `gh repo edit $repo --homepage ''`.

### Step 9. Discussions: decide

Currently off. This is a choice, not a default:

- **Leave off** (recommended for launch day): questions and bug reports go to Issues, which have
  templates in `.github/ISSUE_TEMPLATE`. Less to moderate. You can turn it on later.
- **Turn on**: gives users somewhere to ask "is this a camera?" that isn't a bug report, but it is
  one more inbox, and `SECURITY.md` already tells people not to post security problems there.

```powershell
gh repo edit $repo --enable-discussions          # only if you decided to
```

Verify: `gh api $api --jq .has_discussions`.

Rollback: `gh repo edit $repo --enable-discussions=false` (existing discussions are kept, hidden).

### Step 10. Social preview image

There is no API for this; it is done in the browser. Go to
<https://github.com/AloysiousOrbegoso/camsweep/settings> and, under **Social preview**, choose
**Edit** then **Upload an image**.

- Size: 1280 x 640 px (2:1). PNG or JPG, under 1 MB. Keep important content about 40 px in from
  the edges.
- Leave the default if you have no image; the repository name and description are used.

Verify: paste the repository URL into a chat or social post and look at the card, or open it in
a private window after the flip. Rollback: **Remove** in the same panel.

### Step 11. Final pre-flip re-check

Run everything in one go and read it. All of these should match the expected values.

```powershell
gh api $api --jq '{private, has_wiki, has_discussions, homepage, delete_branch_on_merge, default_branch}'
gh api "$api/rules/branches/main" --jq '[.[].type]'
gh api "$api/rulesets" --jq 'length'                       # 1
gh api -i "$api/vulnerability-alerts" | Select-Object -First 1
gh release list --repo $repo --limit 10
git log --all --format='%an <%ae>' | Sort-Object -Unique
```

Then go back to the pre-flight checklist and confirm every box is still ticked.

## Part 2: the flip

### Step 12. Make the repository public (LAST)

**Owner only.** This is the step that can't be fully taken back: once public, anyone can clone,
fork, and cache the code, and the pre-release assets, stars and forks can outlive a switch back to
private.

```powershell
gh repo edit $repo --visibility public --accept-visibility-change-consequences
```

Verify:

```powershell
gh api $api --jq '{visibility, private}'          # public / false
curl.exe -s -o NUL -w "%{http_code}`n" "https://github.com/$repo"   # 200 without signing in
```

Rollback (damage limitation, not an undo): switch straight back and treat anything that was
visible as seen.

```powershell
gh repo edit $repo --visibility private --accept-visibility-change-consequences
```

Going private again detaches public forks and deletes the stars and watchers, but doesn't
retract what was cloned in the meantime. If a secret turned out to be in the history, rotate it
rather than relying on this.

## Part 3: straight after the flip

### Step 13. Anything that was refused while private

Run again, in the same order as before, whichever of Steps 2 and 3 failed (secret scanning and
push protection, private vulnerability reporting). Public repositories get these for free.

```powershell
@'
{
  "security_and_analysis": {
    "secret_scanning": { "status": "enabled" },
    "secret_scanning_push_protection": { "status": "enabled" }
  }
}
'@ | gh api -X PATCH $api --input -
gh api -X PUT "$api/private-vulnerability-reporting"
```

Verify:

```powershell
gh api $api --jq '.security_and_analysis | {ss: .secret_scanning.status, pp: .secret_scanning_push_protection.status}'
gh api "$api/private-vulnerability-reporting"     # {"enabled":true}
```

Then open <https://github.com/AloysiousOrbegoso/camsweep/security/advisories/new> signed out or
from another account and confirm the report form loads. That is the link `SECURITY.md` gives
people.

Rollback: the same calls with `"disabled"` and `-X DELETE`.

### Step 14. Smoke test as a stranger

- Open the repository in a private window: the README renders, images load, links resolve.
- Check the Security tab shows **Report a vulnerability**.
- Check the OpenSSF Scorecard result once its workflow has run (Branch-Protection should now
  read the ruleset).
- Publish the release draft only when the owner decides to; it is not part of this runbook.
