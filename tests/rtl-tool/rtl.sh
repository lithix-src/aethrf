#!/bin/sh
# Tests aetherrf-rtl against made-up samples. Needs the program in $1, gcc and librtlsdr's headers.
# `task image:rtl` runs it in a container that has them. No radio.
set -eu
rtl=${1:?usage: rtl.sh PROGRAM}
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
gcc -Wall -Wextra -shared -fPIC "$here/fake.c" -o "$work/fake.so" -lm
wrong=0

# FAKE, seconds until SIGTERM, wanted exit code, wanted text on standard error, arguments
try() {
	fake=$1 seconds=$2 code=$3 text=$4 got=0
	shift 4
	FAKE=$fake FAKE_LOG=1 LD_PRELOAD=$work/fake.so timeout -s TERM --preserve-status "$seconds" "$rtl" "$@" >"$work/out" 2>"$work/err" || got=$?
	if [ "$got" != "$code" ] || ! grep -q "$text" "$work/err"; then
		echo "FAIL $fake $*: exit $got, want $code and \"$text\"; it said: $(cat "$work/err")"
		wrong=1
	else
		echo "ok   $fake $*: exit $got, $(wc -c <"$work/out") bytes"
	fi
}
must() { if ! eval "$2"; then echo "FAIL: $1"; wrong=1; fi; }
one="-d 00000001 -g 360 -p 0"

# Scanning prints only power, in rows like those of hackrf_sweep.
try ok 5 0 "Total sweeps: 3 in " $one -r 88:108 -n 24 -N 3
must "30 rows" '[ "$(wc -l <"$work/out")" = 30 ]'
must "20 values of 100 kHz in each" 'awk -F", " "NF != 26 || \$5 != 100000 || \$6 != 24 { exit 1 }" "$work/out"'
# The tone at 98.5 MHz is in the bin from 98.5 to 98.6, or in the one below, and nowhere else.
must "the tone is at its place" 'awk -F", " "{ for (i = 7; i <= NF; i++) { hz = \$3 + (i - 7) * \$5; near = hz >= 98400000 && hz <= 98500000; if (\$i > -40 && !near) bad = 1; if (near && \$i > -24 && \$i < -18) heard++ } } END { exit bad || heard < 3 }" "$work/out"'
must "the closest step of the gain" 'grep -q "^Tuner gain: 364 tenths" "$work/err" && grep -q "^gain(364)" "$work/err" && grep -q "^manual(1)" "$work/err" && grep -q "^agc(0)" "$work/err"'
must "no power on the antenna" '! grep -q "^bias(1)" "$work/err"'
try ok 1 0 "Total sweeps: " $one -r 88:108 -n 24
try ok 5 0 "Total sweeps: 1 in " $one -r 1765:1766 -n 240 -N 1
try ok 5 0 "^bias(1)" -d 00000001 -g 0 -p 1 -r 100:102 -n 24 -N 1
must "power is off afterwards" '[ "$(grep "^bias" "$work/err" | tail -n 1)" = "bias(0)" ]'
try unplug 5 1 "rtlsdr_read_sync() failed: " $one -r 88:108 -n 24 -N 3
try silent 5 1 "Couldn't transfer any data" $one -r 88:108 -n 24 -N 3
try deaf 5 0 "PLL not locked" $one -r 88:108 -n 24 -N 1

# Samples, only where the station may listen or read.
try ok 2 0 "Lost samples: unknown" $one -f 98200000
must "4.8 MB for each second" '[ "$(wc -c <"$work/out")" -gt 7000000 ]'
try ok 1 0 "Lost samples: " $one -f 1090000000 -u adsb
try ok 1 0 "Lost samples: " $one -f 161700000 -u ais
for hz in 314700000 319200000 344700000 389700000 433620000 914700000; do
	try ok 1 0 "Lost samples: " $one -f $hz -u ism
done
for hz in 145500000 437250000; do
	try ok 1 0 "Lost samples: " $one -f $hz -u iss
done
for hz in 118300000 156800000 433620000 462562500 1090000000; do
	try ok 5 2 "not open for this use" $one -f $hz
done
for use in adsb ais ism iss; do
	try ok 5 2 "not open for this use" $one -u $use -f 98200000
	try ok 5 2 "not open for this use" $one -u $use -f 460000000
done
try ok 5 2 "not open for this use" $one -u anything -f 98200000
try unplug 5 1 "rtlsdr_read_async() failed: " $one -f 98200000
try silent 5 1 "Couldn't transfer any data" $one -f 98200000

# The right radio, or none. "1" is not 00000001, and is not a position in a list.
try ok 5 1 "no radio has this serial" -d 1 -g 0 -p 0 -f 98200000
try ok 5 1 "no radio has this serial" -d 0 -g 0 -p 0 -f 98200000
try none 5 1 "no radio has this serial" $one -f 98200000
try twins 5 1 "2 radios have this serial" $one -f 98200000
try denied 5 1 "not allowed" $one -f 98200000
try claimed 5 1 "usb_claim_interface error -6" $one -f 98200000

try ok 5 2 "argument error" $one
try ok 5 2 "argument error" $one -f 98200000 -r 88:108 -n 24
try ok 5 2 "argument error" $one -r 88:108 -n 25
try ok 5 2 "argument error" $one -r 88:2000 -n 24
try ok 5 2 "argument error" $one -r 108:88 -n 24
try ok 5 2 "argument error" $one -r 88:108x -n 24
try ok 5 2 "argument error" -d 00000001 -f 98200000
try ok 5 2 "argument error" -d "" -g 0 -p 0 -f 98200000

# Nobody reads: it counts what does not fit, and still ends when it is told to.
mkfifo "$work/pipe"
sleep 4 <"$work/pipe" &
FAKE=fast LD_PRELOAD=$work/fake.so timeout -s TERM --preserve-status -k 2 2 "$rtl" $one -f 98200000 >"$work/pipe" 2>"$work/err" || wrong=1
must "lost samples are counted" 'grep -q "^Lost samples: [1-9][0-9]* times" "$work/err"'

# It neither writes the radio's memory nor files, and starts nothing.
if nm -D --undefined-only "$rtl" | grep -E 'eeprom|direct_sampling|fopen|freopen| creat|execv|execl|popen|fork|spawn|system|hackrf'; then
	echo "FAIL: it can do what it must not"
	wrong=1
fi
exit $wrong
