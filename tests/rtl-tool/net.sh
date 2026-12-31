#!/bin/sh
# Tests aetherrf-rtl with a radio on another computer, against a made-up rtl_tcp on this one. Needs
# the program in $1 and gcc. `task image:rtl` runs it. No radio, and no network but the loopback.
set -eu
rtl=${1:?usage: net.sh PROGRAM}
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
gcc -O2 -Wall -Wextra "$here/server.c" -o "$work/server" -lm
gcc -O2 -Wall -Wextra "$here/inherit.c" -o "$work/inherit"
wrong=0 port=17300

# HOW and LATE_MS of the server, seconds until SIGTERM, wanted exit code, wanted text, arguments
try() {
	how=$1 late=$2 seconds=$3 code=$4 text=$5 got=0
	shift 5
	port=$((port + 1))
	"$work/server" $port "$how" "$late" 2>"$work/heard" &
	server=$!
	sleep 0.2
	timeout -s TERM --preserve-status "$seconds" "$rtl" -t 127.0.0.1:$port "$@" >"$work/out" 2>"$work/err" || got=$?
	kill $server 2>/dev/null || true
	wait $server 2>/dev/null || true
	if [ "$got" != "$code" ] || ! grep -q "$text" "$work/err"; then
		echo "FAIL $how $late $*: exit $got, want $code and \"$text\"; it said: $(cat "$work/err")"
		wrong=1
	else
		echo "ok   $how $late $*: exit $got, $(wc -c <"$work/out") bytes"
	fi
}
must() { if ! eval "$2"; then echo "FAIL: $1"; wrong=1; fi; }
set_up="-g 360 -p 0"

# The tone is at its place and nowhere else, however late the samples come. So none is taken for
# another frequency than the one it was received on.
for late in 0 60 400; do
	try ok $late 15 0 "Total sweeps: 3 in " $set_up -r 94:102 -n 24 -N 3
	must "12 rows" '[ "$(wc -l <"$work/out")" = 12 ]'
	must "the tone, $late ms late" 'awk -F", " "{ for (i = 7; i <= NF; i++) { hz = \$3 + (i - 7) * \$5; near = hz >= 98400000 && hz <= 98500000; if (\$i > -40 && !near) bad = 1; if (near && \$i > -24 && \$i < -18) heard++ } } END { exit bad || heard < 3 }" "$work/out"'
done
must "what it asks for" 'grep -q "^command(14, 0)" "$work/heard" && grep -q "^command(2, 2400000)" "$work/heard" && grep -q "^command(8, 0)" "$work/heard" && grep -q "^command(3, 1)" "$work/heard" && grep -q "^command(4, 364)" "$work/heard"'
must "nothing else" '! grep -v -E "^command\((1|2|3|4|7|8|14), " "$work/heard"'
try odd 0 15 0 "Total sweeps: 2 in " $set_up -r 96:100 -n 24 -N 2
must "the tone, in odd pieces" 'awk -F", " "{ for (i = 7; i <= NF; i++) { hz = \$3 + (i - 7) * \$5; near = hz >= 98400000 && hz <= 98500000; if (\$i > -40 && !near) bad = 1 } } END { exit bad }" "$work/out"'

try ok 0 3 0 "Lost samples: unknown" $set_up -f 98200000
must "4.8 MB for each second" '[ "$(wc -c <"$work/out")" -gt 8000000 ]'
try ok 0 2 0 "Lost samples: " $set_up -f 1090000000 -u adsb
for hz in 118300000 462562500 1090000000; do
	try ok 0 5 2 "not open for this use" $set_up -f $hz
	must "it did not even connect" '[ ! -s "$work/heard" ]'
done

# The station connects a protected link, and the program gets it as its file 3.
"$work/server" 17399 ok 0 2>"$work/heard" &
sleep 0.2
"$work/inherit" 17399 "$rtl" -t fd:3 $set_up -r 94:102 -n 24 -N 2 >"$work/out" 2>"$work/err" || true
must "a link that was opened before" 'grep -q "Total sweeps: 2 in " "$work/err" && [ "$(wc -l <"$work/out")" = 8 ]'

try busy 0 6 1 "network failed: no greeting" $set_up -f 98200000
try other 0 6 1 "network failed: not rtl_tcp" $set_up -f 98200000
try tuner 0 6 1 "network failed: unknown tuner" $set_up -f 98200000
try untested 0 6 1 "network failed: no answer to a test" $set_up -f 98200000
try silent 0 6 1 "network failed: silent" $set_up -f 98200000
try ends 0 6 1 "network failed: ended" $set_up -f 98200000
try slow 0 20 1 "network failed: too slow" $set_up -f 98200000
try slow 0 20 1 "network failed: too slow" $set_up -r 88:108 -n 24
try ok 0 5 1 "no supply for an antenna amplifier" -g 0 -p 1 -f 98200000

refuse() {
	if "$rtl" "$@" >"$work/out" 2>"$work/err"; then echo "FAIL $*: it worked"; wrong=1; else echo "ok   $*: $(tail -n 1 "$work/err" | cut -c 1-60)"; fi
}
refuse -t 127.0.0.1:1 $set_up -f 98200000
refuse -t fd:3 $set_up -f 98200000
refuse -t fd:4 $set_up -f 98200000
refuse -t localhost:17300 $set_up -f 98200000
refuse -t 127.0.0.1 $set_up -f 98200000
refuse -t 127.0.0.1:1 -d 00000001 $set_up -f 98200000
if nm -D --undefined-only "$rtl" | grep -E 'getaddrinfo|gethostby| listen| accept| bind'; then
	echo "FAIL: it can do what it must not"
	wrong=1
fi
exit $wrong
