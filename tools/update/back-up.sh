#!/bin/sh
# Copies the records to backups/ if the owner wants that, with AETHERRF_COPY_RECORDS=true in .env or for one
# command, and if the image that was just built is another version than the station: a newer version can change
# how they are stored. The station stays stopped afterwards, until the new one starts. If the copy fails, the
# old one goes on. `task station:renew` runs it.
set -eu

DOCKER=${DOCKER:-docker}
label='{{index .Config.Labels "org.opencontainers.image.version"}}'
copy='' stopped=''

finish() {
	code=$?
	[ -z "$copy" ] || rm -rf "$copy"
	if [ -n "$stopped" ]; then
		echo "The records were not copied, so nothing is updated. The station that was there is started again." >&2
		$DOCKER compose start station
	fi
	exit "$code"
}
trap finish EXIT
trap 'exit 130' INT TERM HUP

wanted=${AETHERRF_COPY_RECORDS:-}
if [ -z "$wanted" ] && [ -e .env ]; then
	wanted=$(sed -n 's/^AETHERRF_COPY_RECORDS=//p' .env | tr -d '\r' | tail -n 1)
fi

container=$($DOCKER compose ps --all --quiet station)
if [ -n "$container" ]; then
	was=$($DOCKER inspect --format "$label" "$container")
	new=$($DOCKER image inspect --format "$label" aetherrf:local)
	case "$new" in
	dev | *-dirty) ;; # Built from changed files, so the same name can be another program.
	"$was")
		echo "The station already is version $new, so its records are not copied."
		exit 0
		;;
	esac
elif ! $DOCKER volume inspect aetherrf_journal >/dev/null 2>&1; then
	exit 0
fi
if [ "$wanted" != true ]; then
	echo "The records stay in place and are not copied. If this version stores them in another way, there is no way back"
	echo "to the one before. To get a copy with each update, put AETHERRF_COPY_RECORDS=true into .env."
	exit 0
fi
[ -n "$container" ] || $DOCKER compose create --no-build station # Records can be copied only from a container.

name=backups/$(date +%Y%m%d-%H%M%S)
mkdir -p backups
mkdir -m 700 "$name"
copy=$name
if [ -n "$($DOCKER compose ps --quiet --status running station)" ]; then
	stopped=1
	$DOCKER compose stop station
fi
$DOCKER compose cp station:/var/lib/aetherrf/. "$copy"
chmod 700 "$copy" # Again, because the copy brings the mode of the original.
copy='' stopped=''
echo "The records are copied to $name. It holds the logins too, so keep it private."
