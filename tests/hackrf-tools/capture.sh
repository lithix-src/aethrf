#!/bin/sh
# Runs the real hackrf_info and hackrf_sweep from the AetherRF image against made-up
# samples and writes what they print to internal/receiver/hackrf/testdata. Needs Docker, gcc
# and the libhackrf headers in $1 (host/libhackrf/src of the hackrf source). No radio.
set -eu
cd "$(dirname "$0")/../.."
headers=${1:?usage: capture.sh HACKRF_SOURCE/host/libhackrf/src}
image=${2:-aetherrf:local}
out=internal/receiver/hackrf/testdata
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/include" "$out"
ln -s "$(cd "$headers" && pwd)" "$work/include/libhackrf"
gcc -Wall -Wextra -shared -fPIC -I"$work/include" tests/hackrf-tools/fake.c -o "$work/fake.so" -lm -lpthread
rm "$work/include/libhackrf"

tool() { # FAKE, output name, program and arguments
	fake=$1 name=$2
	shift 2
	code=0
	docker run --rm --network none -e TZ=UTC -e FAKE="$fake" -e LD_PRELOAD=/fake.so -v "$work/fake.so:/fake.so:ro" \
		--entrypoint "$1" "$image" $(shift && echo "$@") >"$out/$name.out" 2>"$out/$name.err" || code=$?
	echo "$name: exit $code"
}
for f in ok none denied busy old two; do tool $f "info-$f" hackrf_info; done
sweep="-d 00000000000000000123456789abcdef -a 0 -p 0 -l 16 -g 20 -w 100000"
tool ok sweep-ok hackrf_sweep $sweep -f 88:108 -N 2
tool ok sweep-wide hackrf_sweep $sweep -f 88:111 -N 1
tool busy sweep-busy hackrf_sweep $sweep -f 88:108 -N 1
tool denied sweep-denied hackrf_sweep $sweep -f 88:108 -N 1
tool unplug sweep-unplug hackrf_sweep $sweep -f 88:108 -N 500
tool silent sweep-silent hackrf_sweep $sweep -f 88:108 -N 1
