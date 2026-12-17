#!/bin/bash
# Cron job workspace-journal (no agent): version Hermes's own state (skills/, SOUL.md,
# config.yaml) in the private repo Barben360/hermes-workspace, as hermes.
#
# Prints one line when it committed, one ⚠️ line when it refused or failed, nothing when
# nothing changed (an empty output posts nothing). Always exits 0: the line is the report.
# Secrets: nothing is committed when a staged line holds a credential Hermes can read, or
# looks like one; only file names are printed, never a value.
set -uo pipefail

DATA=${JOURNAL_DATA:-/opt/data}
REPO=${JOURNAL_REPO:-/opt/data/home/hermes-workspace}
REMOTE=${JOURNAL_REMOTE:-https://github.com/Barben360/hermes-workspace.git}
SECRETS=${JOURNAL_SECRETS:-/run/secrets}
MANAGED_ENV=${JOURNAL_MANAGED_ENV:-/etc/hermes/.env}
export GH_CONFIG_DIR=${GH_CONFIG_DIR:-/opt/data/home/.config/gh}
export GIT_CONFIG_GLOBAL=${GIT_CONFIG_GLOBAL:-/opt/data/home/.gitconfig}
export GIT_TERMINAL_PROMPT=0

LOG=$(mktemp) || exit 0
VALUES=$(mktemp) || exit 0
chmod 0600 "$VALUES"
trap 'rm -f "$LOG" "$VALUES"' EXIT
refuse() { echo "⚠️ Journal non versionné : $1"; exit 0; }
run() { "$@" >>"$LOG" 2>&1 || refuse "échec de « $1 ${2:-} ${3:-} » ($(tail -n1 "$LOG" | cut -c1-200))"; }

exec 9>"$DATA/workspace-journal.lock" || refuse "verrou impossible"
flock -n 9 || exit 0

[ -d "$REPO/.git" ] || run git clone -q "$REMOTE" "$REPO"
cd "$REPO" || refuse "dépôt introuvable"
run git reset -q --hard HEAD
run git checkout -q main
run git pull -q --rebase origin main

# Runtime state under skills/ is in the repo's .gitignore.
run rsync -a --checksum --delete --exclude=__pycache__ "$DATA/skills/" skills/
run cp "$DATA/SOUL.md" SOUL.md
run cp "$DATA/config.yaml" config.yaml
run git add -A skills SOUL.md config.yaml

if ! git diff --cached --quiet; then
    # The credentials Hermes can read, one value per line (short ones would match by chance).
    for f in "$SECRETS"/*; do
        case ${f##*/} in github_login | github_token_expires) continue ;; esac
        [ -r "$f" ] && [ -f "$f" ] && cat "$f" && echo
    done 2>/dev/null | grep -E '^.{8,}$' >"$VALUES"
    [ -r "$MANAGED_ENV" ] && sed -nE "s/^[A-Z0-9_]*(TOKEN|PASSWORD|KEY|SECRET)[A-Z0-9_]*=[\"']?([^\"']{8,})[\"']?\$/\2/p" "$MANAGED_ENV" >>"$VALUES"
    # A shape starts a word: "delegate-task-concurrency-…" holds no sk- key.
    SHAPES='(^|[^A-Za-z0-9])(gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|sk-[A-Za-z0-9_-]{20,}|AKIA[0-9A-Z]{16})|-----BEGIN [A-Z ]*PRIVATE KEY'
    hits=
    while IFS= read -r -d '' f; do
        added=$(git diff --cached --no-color --text -U0 -- "$f" | grep '^+' | tr -d '\0')
        if { [ -s "$VALUES" ] && grep -qFf "$VALUES" <<<"$added"; } || grep -qE -e "$SHAPES" <<<"$added"; then
            hits="$hits $f"
        fi
    done < <(git diff --cached --name-only -z --diff-filter=d)
    if [ -n "$hits" ]; then
        git reset -q --hard HEAD
        refuse "secret possible dans$hits"
    fi
    what=$(git diff --cached --name-only -z | tr '\0' '\n' |
        sed -E 's#^skills/(.*/)?([^/]+)/SKILL\.md$#\2#; s#^skills/[^/]+/([^/]+)/.*#\1#' | sort -u | head -n 12 | paste -sd, | sed 's/,/, /g')
    run git commit -q -m "📝 Journal $(TZ=Europe/Paris date +%F) : $what"
    run git push -q origin main
    echo "📝 Journal $(git rev-parse --short HEAD) : $what"
elif [ -n "$(git rev-list origin/main..HEAD)" ]; then
    run git push -q origin main # a commit of an earlier run whose push failed
    echo "📝 Journal $(git rev-parse --short HEAD) : commit précédent poussé"
fi
exit 0
