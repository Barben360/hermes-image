#!/bin/sh
# Cron job morning-brief-watch (no agent): one line when today's brief was not delivered, else nothing.
# The brief runs at 06:00: a run before 05:30 is not the morning's.
exec /usr/local/bin/morning-brief watch --job morning-brief --after 05:30
