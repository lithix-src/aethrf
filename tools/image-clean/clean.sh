#!/bin/sh
# Removes what earlier builds of AetherRF left in Docker: their images without a name, and their build
# cache. Everything else stays: volumes, images with a name, downloaded images, and other projects.
# `task image:clean` runs it, and `task up` once the station answers. See docs/DEPLOYMENT.md.
#
#   sh tools/image-clean/clean.sh [Dockerfile...]
#
# DOCKER is the command to use, for example DOCKER="sudo docker". It always ends with 0: what could not
# be removed is reported, and is no reason to stop.
DOCKER=${DOCKER:-docker}
here=$(dirname "$0")
[ $# -gt 0 ] || set -- "$here/../../Dockerfile" "$here/../aetherrf-speech/Dockerfile"

# A new build takes the name aetherrf:local away from the one before it. The label tells ours from others.
if ! $DOCKER image prune --force --filter label=org.opencontainers.image.title=aetherrf; then
	echo "Old AetherRF images could not be removed. Nothing else is affected."
fi

if ! cache=$($DOCKER buildx du --verbose); then
	echo "Docker did not list its build cache, so none was removed. Nothing else is affected."
	exit 0
fi

# Docker removes one record at a time, and none that another one still builds on. So the order matters.
printf '%s\n' "$cache" | awk -f "$here/superseded.awk" "$@" - | {
	records=0 megabytes=0 failed=0
	while read -r id size; do
		if $DOCKER buildx prune --all --force --filter "id=$id" </dev/null >/dev/null; then
			records=$((records + 1)) megabytes=$((megabytes + size))
		else
			failed=$((failed + 1))
		fi
	done
	echo "Build cache of earlier AetherRF versions: removed $records records, about $megabytes MB."
	if [ "$failed" -gt 0 ]; then
		echo "$failed records could not be removed. The next run tries again."
	fi
}
exit 0
