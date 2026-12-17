# Changing a Python script bundled in the image

`tech-radar` (`skills/tech-radar/scripts/tech_radar.py`) is the Python script the
tech-radar cron job runs with `no_agent: true`. Edit the repo source, never the
copy under `$HERMES_HOME/scripts/` (the image overwrites it at every start).

## Test before you push

The runtime venv has no `pytest`; the tests are plain `unittest` and import the
script from `scripts/`:

```bash
cd skills/tech-radar/tests
PYTHONPATH=../scripts /opt/hermes/.venv/bin/python -m unittest discover -s . -p 'test_*.py'
```

The LSP may still report `Import "tech_radar" could not be resolved` because it
does not see `PYTHONPATH`; ignore it once the command passes.

## `no_agent` stdout is the whole message

A `no_agent` job posts stdout verbatim as one message; empty stdout sends
nothing. To deliver a status line plus content, print both from the script — do
not return a value. When the content is a file the script just wrote, read it
back and strip its YAML frontmatter (Obsidian renders it as properties, not
body) before printing.

## Changing the delivery room

Resolve the real room id through the Matrix client-server API (skill `matrix`:
`GET /_matrix/client/v3/joined_rooms`, then `state/m.room.name` — never trust
`channel_directory.json`). Then update the job:

```
cronjob_manage update job_id=<id> deliver="matrix:<roomId>"
```

Re-read the job record afterwards and confirm `deliver` — and the schedule — are
what you intend. A `no_agent` job created by `hermes cron create` keeps its
`script`, `no_agent` and `interpreter`; never turn it into an agent job or change
its model (zero agent tokens is the point).

## Verify the deployed copy after restart

The post-restart check greps the volume copy for the new symbol, not just the
image revision:

```bash
grep -q <new_symbol> /opt/data/scripts/tech-radar/tech_radar.py
```
