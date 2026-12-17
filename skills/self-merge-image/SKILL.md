---
name: self-merge-image
description: "Add a tool to your image or fix it: PR, CI, self-merge."
---

# Self-merge an image change

Use when you need a binary or package that is not in your image, when a pinned release
needs a bump, or when a bundled skill or cron script needs a fix.

Your image is built from https://github.com/Barben360/hermes-image. A merged PR on
`main` is pushed to `ghcr.io/barben360/hermes-agent:latest`, and morpheus redeploys
you within a few minutes: you will be restarted.

1. Read `AGENTS.md` in the repo: what you may and may not change.
2. Clone or update `~/hermes-image` (`gh repo clone Barben360/hermes-image` once,
   then `git pull`), create a branch `hermes/<short-topic>`.
   Use the same conventions as everywhere: branch `hermes/<topic>`, PR title
   `🤖 Hermes: …`; your commits are signed as Hermes automatically.
3. Make the change (Dockerfile layer + a check in `ci/smoke.sh` that fails without it; for
   the Go program built in the image see `references/go-program-changes.md`, for a Python
   script bundled in it see `references/python-script-changes.md`). A skill's `description`
   holds in 60 characters (longer is cut in your skill index; smoke checks it): triggers first.
4. Commit (emoji + imperative subject), push, `gh pr create` with what and why.
5. `gh pr checks <n> --watch`. Red: comment the failure on the PR, tell the owner on
   Matrix, stop. Never weaken a check to get green.
6. Green: before merging, write to memory "pending self-update: PR <n>, commit <sha>".
   Then `gh pr merge <n> --squash` and tell the owner on Matrix what is deploying.
7. **Always schedule a post-restart verification cron.** Right after merging,
   create a one-shot cron ~10 min out (`in 10m`), delivered to `origin`, with a
   SELF-CONTAINED prompt (cron sessions run without memory): verify that
   `$HERMES_IMAGE_REVISION` equals the merge commit oid and that the change works
   (e.g. `rsync --version`); report success, or the failure plus the alert
   (`deploy:hermes`). Put the oid and the exact check in the prompt — never rely on
   memory inside a cron run.
8. After your restart: if `$HERMES_IMAGE_REVISION` equals the merge commit
   (`gh pr view <n> --json mergeCommit -q .mergeCommit.oid`), report success on
   Matrix and clear the memory note; if you have not restarted 30 minutes after the
   merge, or the revision differs, report it to the owner (deploy may have failed:
   alert `deploy:hermes`).
