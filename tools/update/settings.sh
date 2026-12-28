#!/bin/sh
# Stops an update if a station exists and its settings are not in this folder, for example in a second clone.
# The examples would take their place then, and they also say how long records are kept.
# `task station:renew` runs it.
set -eu

DOCKER=${DOCKER:-docker}

stop() {
	echo "Not updated: there already is a station, and $1, which belongs to its settings, is not in this folder." >&2
	echo "Run this in the folder that the station was started from, or copy .env and config/ from there." >&2
	echo "To begin with the example settings instead, run \"task config:init\" first." >&2
	exit 1
}

if [ -e .env ]; then
	file=$(sed -n 's/^AETHERRF_CONFIG_FILE=//p' .env | tr -d '\r' | tail -n 1)
	[ -n "$file" ] && [ ! -e "$file" ] || exit 0
else
	file=.env
fi
# Without .env Compose looks only at compose.yaml, which is enough to find it.
if [ -n "$($DOCKER compose ps --all --quiet station)" ] || $DOCKER volume inspect aetherrf_journal >/dev/null 2>&1; then
	stop "$file"
fi
