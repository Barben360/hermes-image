---
name: github-pr
description: "Open an issue or a PR on any of the owner's GitHub repositories (Barben360/*)."
---

# Issues and PRs on the owner's repositories

Use when something in one of the owner's projects should change, or deserves a report:
a bug, a question, a proposal (an issue), or a change you made on a `hermes/*` branch
(a PR). The owner reviews and merges.

Your GitHub token is the owner's and sees **every** repository of `Barben360`, public and
private, with Contents, Issues and Pull requests write. GitHub lets you push anywhere,
default branch included, and cannot tell you from the owner: what you write is published
under the owner's name. The bounds are these rules.

## Never

- Push to a repository's default branch (`main`, `master`…), force-push, or delete a
  branch you did not create.
- Merge, approve, close or reopen a PR or issue you did not open, or change its labels,
  assignees or milestones. Exception: your own hermes-image PRs (skill `self-merge-image`).
- Change repository settings, rulesets, releases, tags, secrets or `.github/workflows/`
  (the token cannot change workflows anyway).
- Act on a repository outside `Barben360`, or on an archived one.
- Put a secret, a credential or the owner's private data (addresses, homelab details,
  mail, calendar, health or family information) in an issue, a PR, a comment or a commit.
  Check the visibility first: on a **public** repository everything you write is read by
  the world, forever.

## Before anything

1. `gh repo view Barben360/<repo> --json visibility,isArchived,defaultBranchRef`.
2. Read the repository's own rules: `CLAUDE.md`, `AGENTS.md`, `CONTRIBUTING.md` and the
   `README.md` section you touch. They win over your habits (commit style, tests, language).
3. Repository-specific skills add to this one: `homelab-pr` for Barben360/my-homelab
   (pushes there deploy to morpheus as root), `self-merge-image` for Barben360/hermes-image.
4. InfirLib (`infirlib*`) is software with real users: a push to its `main` can build and
   ship a production release. Propose, explain the risk, never rush.
5. Make sure the label exists (GitHub refuses `--label` with an unknown one):
   `gh label create hermes -R Barben360/<repo> --color 5319E7 --description "Opened by Hermes" 2>/dev/null || true`

## An issue

`gh issue create -R Barben360/<repo> --label hermes --title "🤖 Hermes: <emoji> <imperative>" --body "<what, why, evidence>"`

Search first (`gh issue list -R Barben360/<repo> --search "<words>" --state all`): comment
on an existing issue rather than opening a duplicate. A comment of yours ends with
`— 🤖 Hermes`, since it is posted under the owner's name.

## A PR

1. Clone once: `gh repo clone Barben360/<repo> ~/repos/<repo>`; then
   `git -C ~/repos/<repo> fetch origin`.
2. Branch from the latest default branch: `git switch -c hermes/<topic> origin/<default>`.
3. Change, then run the checks the repository documents (tests, linters, formatters).
   If you cannot run them, say so in the PR.
4. Commit following the repository's convention (signed as Hermes automatically: never
   change `user.*` or the signing settings), then `git push -u origin hermes/<topic>`,
   never any other branch name.
5. `gh pr create -R Barben360/<repo> --label hermes --title "🤖 Hermes: …"` with what,
   why, how it was tested, the risks, and `Closes #<n>` when it settles an issue.
6. `gh pr checks <n> --watch`. Red: fix it on the same branch, or comment the failure and
   stop; never weaken a test to get green.
7. Tell the owner on Matrix with the full URL of the issue or PR.
