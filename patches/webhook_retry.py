"""Build-time patch of Hermes's webhook platform (run by the Dockerfile).

Since v1.0.0 a `deliver_only` route remembers a delivery for an hour before it
sends it, under an id that is the hash of the body when the sender gives none
(Alertmanager). When the send fails, Hermes answers 502 but keeps the id: the
sender's retry, same body, is answered 200 "duplicate" and the alert is lost
without a trace. This forgets the id when the send failed.

It fails the build when the code it changes is no longer there exactly once:
read the new code then, and drop the patch if upstream fixed it (ci/smoke.sh,
"a failed webhook delivery can be retried", tells).
"""

import pathlib
import sys

FILE = pathlib.Path("/opt/hermes/gateway/platforms/webhook.py")
OLD = """\
            return await self._handle_deliver_only(prompt, payload, route_config, route_name, event_type, delivery_id,
                                                   profile)
"""
NEW = """\
            response = await self._handle_deliver_only(prompt, payload, route_config, route_name, event_type,
                                                       delivery_id, profile)
            if response.status >= 500:  # hermes-image: let the sender retry a failed delivery
                self._seen_deliveries.pop(delivery_identity, None)
            return response
"""

source = FILE.read_text(encoding="utf-8")
if source.count(OLD) != 1:
    sys.exit(f"{FILE}: the code to patch is there {source.count(OLD)} times, want 1 (patches/webhook_retry.py)")
source = source.replace(OLD, NEW)
compile(source, str(FILE), "exec")
FILE.write_text(source, encoding="utf-8")
print(f"patched {FILE}")
