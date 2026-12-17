"""Build-time patch of Hermes's tool selection (run by the Dockerfile).

Since v1.0.0 the provider of a tool (`stt.provider`, `tts.provider`, …) counts
as chosen only when it is written in Hermes's own config.yaml. One pinned in the
managed scope (/etc/hermes/config.yaml) is ignored, and Hermes removes pinned
keys from its own file when it saves it: with `stt.provider: openai` pinned to
a local server, every voice note failed ("Speech-to-text is not set to OpenAI
and no Nous Portal sign-in serves it"). This lays the managed section over the
file's, as everywhere else in Hermes.

It fails the build when the code it changes is no longer there exactly once:
read the new code then, and drop the patch if upstream fixed it (ci/smoke.sh,
"the managed speech-to-text server is used", tells).
"""

import pathlib
import sys

FILE = pathlib.Path("/opt/hermes/tools/tool_backend_helpers.py")
OLD = """\
        cfg = read_raw_config_readonly() or {}
        raw = cfg.get(section) if isinstance(cfg, dict) else None
        return raw if isinstance(raw, dict) else None
"""
NEW = """\
        cfg = read_raw_config_readonly() or {}
        raw = cfg.get(section) if isinstance(cfg, dict) else None
        # hermes-image: a provider pinned in the managed scope is a selection too
        from hermes_cli.managed_scope import load_managed_config
        pinned = (load_managed_config() or {}).get(section)
        if isinstance(pinned, dict):
            raw = {**(raw if isinstance(raw, dict) else {}), **pinned}
        return raw if isinstance(raw, dict) else None
"""

source = FILE.read_text(encoding="utf-8")
if source.count(OLD) != 1:
    sys.exit(f"{FILE}: the code to patch is there {source.count(OLD)} times, want 1 (patches/managed_selection.py)")
source = source.replace(OLD, NEW)
compile(source, str(FILE), "exec")
FILE.write_text(source, encoding="utf-8")
print(f"patched {FILE}")
