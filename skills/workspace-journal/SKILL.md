---
name: workspace-journal
description: "Version your own skills, SOUL.md and config after a change."
---

# Workspace journal

Keeps a reviewable history of how you change yourself, in the private repo
Barben360/hermes-workspace (clone: `/opt/data/home/hermes-workspace`).

- **After every change you make to yourself**, run:
  `/opt/data/scripts/workspace-journal/journal.sh`. It mirrors `skills/`, `SOUL.md` and
  `config.yaml`, checks the diff for secrets, commits as you and pushes to `main`. It prints
  one line with the commit, nothing when nothing changed.
- **Every day at 05:00 Europe/Paris** cron job `workspace-journal` runs the same script with
  `no_agent: true`: no model turn, its line goes to `⚙️ Setup`. Keep it no-agent: an
  unattended agent turn may not push to `main`.
- **`⚠️ Journal non versionné : secret possible dans <files>`**: nothing was committed. Move
  the value out of the named file (a skill never holds a secret), tell the owner, rerun. Never
  go around the check.
- Never add `.env`, `auth.json`, `memories/`, `sessions/`, `state.db*`, `platforms/` (Matrix
  E2EE keys), `home/.config/gh/` or a `recovery-key*` to that repo.
- The script comes from your image (`skills/workspace-journal/scripts/`, hermes-image) and is
  reinstalled at every start: change it there, through a PR.
