#!/bin/sh
# Tests aetherrf-rx against made-up samples. Needs the program in $1, gcc and libhackrf's
# headers. `task image:rx` runs it in a container that has them. No radio.
set -eu
rx=${1:?usage: rx.sh PROGRAM}
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
gcc -Wall -Wextra -shared -fPIC "$here/fake.c" -o "$work/fake.so" -lm -lpthread
serial=00000000000000000123456789abcdef
wrong=0

# FAKE, seconds until SIGTERM, wanted exit code, wanted text on standard error, arguments
try() {
	fake=$1 seconds=$2 code=$3 text=$4 got=0
	shift 4
	FAKE=$fake LD_PRELOAD=$work/fake.so timeout -s TERM --preserve-status "$seconds" "$rx" "$@" >"$work/out" 2>"$work/err" || got=$?
	if [ "$got" != "$code" ] || ! grep -q "$text" "$work/err"; then
		echo "FAIL $fake $*: exit $got, want $code and \"$text\"; it said: $(cat "$work/err")"
		wrong=1
	else
		echo "ok   $fake: exit $got, $(wc -c <"$work/out") bytes, $(tail -n 1 "$work/err")"
	fi
}
args="-d $serial -s 8000000 -b 6000000 -l 16 -g 20 -a 0 -p 0"

try ok 2 0 "Lost samples: 3 times" $args -f 98200000
# 16 MB for each second, less what it takes to start.
[ "$(wc -c <"$work/out")" -gt 24000000 ] || { echo "FAIL: too few samples"; wrong=1; }
try old 1 0 "Lost samples: unknown" $args -f 162250000
try silent 5 1 "Couldn't transfer any data" $args -f 98200000
try unplug 5 1 "is_streaming() result: " $args -f 98200000
try busy 5 1 "hackrf_open() failed: " $args -f 98200000
# Only public broadcasts, whoever asks, and nothing is assumed.
for hz in 86000000 118300000 156800000 162700000 462562500 1090000000; do
	try ok 5 2 "not in a public broadcast band" $args -f $hz
done
# Aircraft messages are another use, which has to be named, and opens nothing else.
try ok 1 0 "Lost samples: 3 times" $args -u adsb -f 1089700000
for hz in 98200000 162250000 1080000000 1100000000 460000000; do
	try ok 5 2 "not where aircraft send their messages" $args -u adsb -f $hz
done
# So are ship messages.
try ok 1 0 "Lost samples: 3 times" $args -u ais -f 161700000
for hz in 98200000 162250000 156800000 161400000 1089700000; do
	try ok 5 2 "not where ships send their messages" $args -u ais -f $hz
done
try ok 5 2 "not in a public broadcast band" $args -f 161700000
# Sensors and remotes send on a few frequencies, and nothing between them is open.
for hz in 314700000 319200000 344700000 389700000 433620000 914700000; do
	try ok 1 0 "Lost samples: 3 times" $args -u ism -f $hz
done
for hz in 98200000 316000000 360000000 446000000 462562500 851000000 902300000 1089700000; do
	try ok 5 2 "not where sensors and remotes send their messages" $args -u ism -f $hz
done
try ok 5 2 "not in a public broadcast band" $args -f 433620000
# Television is one position for each channel, and nothing between channels or beside them.
for hz in 56700000 68700000 78700000 84700000 176700000 212700000 472700000 538700000 604700000; do
	try ok 1 0 "Lost samples: 3 times" $args -s 12000000 -b 7000000 -u tv -f $hz
done
for hz in 53700000 57000000 73700000 74700000 90700000 162250000 218700000 466700000 539000000 541700000 610700000 851000000; do
	try ok 5 2 "not where a television channel is received" $args -u tv -f $hz
done
try ok 5 2 "not in a public broadcast band" $args -f 538700000
# At 20 MS/s it is the border between two channels, and nothing else: not one channel, not the edge of a block, and not 4 and 5.
for hz in 60000000 82000000 180000000 476000000 542000000 602000000; do
	try ok 1 0 "Lost samples: 3 times" $args -s 20000000 -b 14000000 -u tv -f $hz
	try ok 5 2 "not where a television channel is received" $args -s 12000000 -b 7000000 -u tv -f $hz
done
for hz in 538700000 539000000 541700000 54000000 72000000 76000000 88000000 174000000 216000000 470000000 608000000 614000000; do
	try ok 5 2 "not where two television channels are received" $args -s 20000000 -b 14000000 -u tv -f $hz
done
# The space station's pictures are two positions, and the rest of amateur radio stays closed.
for hz in 145500000 437250000; do
	try ok 1 0 "Lost samples: 3 times" $args -u iss -f $hz
	try ok 5 2 "not in a public broadcast band" $args -f $hz
done
for hz in 98200000 144390000 145400000 145800000 146520000 433620000 437550000 446000000 1089700000; do
	try ok 5 2 "not where the space station sends its pictures" $args -u iss -f $hz
done
try ok 5 2 "argument error" $args -u anything -f 1089700000
try ok 5 2 "argument error" $args
try ok 5 2 "argument error" -d $serial -f 98200000 -s 8000000 -b 6000000 -l 16 -g 20
try ok 5 2 "argument error" $args -f 98200000x

# Nobody reads: it counts what does not fit, and still ends when it is told to.
mkfifo "$work/pipe"
sleep 4 <"$work/pipe" &
FAKE=fast LD_PRELOAD=$work/fake.so timeout -s TERM --preserve-status -k 2 2 "$rx" $args -f 98200000 >"$work/pipe" 2>"$work/err" || wrong=1
lost=$(sed -n 's/^Lost samples: \([0-9]*\) times$/\1/p' "$work/err")
if [ "${lost:-0}" -gt 3 ]; then echo "ok   full: lost $lost times"; else echo "FAIL full: $(cat "$work/err")"; wrong=1; fi

# Before a scan, it only switches the amplifier and the supply of the antenna off.
try ok 5 0 "The amplifier and the antenna's supply are off" -d $serial -o
[ -s "$work/out" ] && { echo "FAIL: it sent samples"; wrong=1; }
try busy 5 1 "hackrf_open() failed: " -d $serial -o
try ok 5 2 "argument error" -o
try ok 5 2 "argument error" $args -o
try ok 5 2 "argument error" -d $serial -o -f 98200000

# It can restart one board, and does nothing else then.
try ok 5 0 "The HackRF restarts" -d $serial -r
[ -s "$work/out" ] && { echo "FAIL: it sent samples"; wrong=1; }
try busy 5 1 "hackrf_open() failed: " -d $serial -r
try ok 5 2 "argument error" -r
try ok 5 2 "argument error" -d $serial -o -r

# It cannot transmit, because it does not know how to.
if nm -D --undefined-only "$rx" | grep -E 'start_tx|spiflash|hackrf_set_txvga|cpld|fopen|creat|exec|system'; then
	echo "FAIL: it can do what it must not"
	wrong=1
fi
exit $wrong
